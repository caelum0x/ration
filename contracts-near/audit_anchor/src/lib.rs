//! AuditAnchor — NEAR Hackathon 2026 (Open Innovation / Autonomous
//! Business / Real-World Money).
//!
//! Ration's `audit-log` service (services/audit-log/internal/store)
//! already keeps a genuine append-only, hash-chained audit trail of every
//! ledger entry and every LLM-driven bridge-funding decision —
//! `sha256(prev_hash || record)` per entry, deliberately a *separate*
//! durability mechanism from `ledger-core`'s own write-ahead log so a bug
//! or compromise in ledger-core cannot also quietly rewrite the audit
//! trail. Today that chain is only verifiable by trusting Ration's own
//! database and whichever operator can read it.
//!
//! This contract is the fix: a minimal, intentionally non-financial NEAR
//! contract that stores the chain's current tip — `{tenant_id,
//! chain_tip_hash, sequence, occurred_at_unix}` — so anyone (a judge, an
//! auditor, a counterparty) can independently confirm what Ration's audit
//! trail looked like at a given point in time without ever touching
//! Ration's own infrastructure. It does not move money, hold funds, or
//! enforce any policy — see contracts-near/spend_guard (cred402, a
//! separate repo/submission) for that kind of contract. This one has
//! exactly one state-changing method and three read-only views, on
//! purpose.
//!
//! `tenant_id` here is the most recent record's tenant, not a
//! per-tenant chain id: services/audit-log/internal/store.go's chain is
//! a single, global, strictly-sequential append-only log (every tenant's
//! records interleaved into one chain), not N independent per-tenant
//! chains — anchoring the global tip is therefore the honest thing to
//! anchor, and `tenant_id`/`sequence` are carried through for the
//! same reason audit-log's own `Record` carries them: so a verifier can
//! tell which tenant's activity most recently advanced the chain.

use near_sdk::borsh::BorshSerialize;
use near_sdk::store::Vector;
use near_sdk::{env, near, require, BorshStorageKey, PanicOnDefault};

#[derive(BorshSerialize, BorshStorageKey)]
enum StorageKey {
    History,
}

/// One anchored chain-tip, exactly as submitted by the off-chain anchoring
/// tool (services/audit-log/cmd/near-anchor) plus the NEAR block timestamp
/// this contract recorded it at.
#[near(serializers=[borsh, json])]
#[derive(Clone, Debug, PartialEq)]
pub struct AnchorRecord {
    pub tenant_id: String,
    pub chain_tip_hash: String,
    pub sequence: u64,
    pub occurred_at_unix: i64,
    pub anchored_at_block_timestamp: u64,
}

#[near(contract_state)]
#[derive(PanicOnDefault)]
pub struct AuditAnchor {
    latest: Option<AnchorRecord>,
    history: Vector<AnchorRecord>,
}

#[near]
impl AuditAnchor {
    #[init]
    pub fn new() -> Self {
        Self {
            latest: None,
            history: Vector::new(StorageKey::History),
        }
    }

    /// Commits a new chain-tip anchor. `sequence` must strictly exceed the
    /// previously anchored sequence — mirrors audit-log's own replay()
    /// contiguity check (services/audit-log/internal/store.go) so this
    /// contract can never be used to anchor a stale or replayed tip over
    /// a newer one, even by accident. Anyone can call this (there is no
    /// financial stake to gate), but doing so dishonestly is pointless:
    /// a verifier always re-derives the real local chain tip themselves
    /// (see `near-anchor verify`) and compares it against what is
    /// anchored here, so a false anchor is simply detected as a mismatch,
    /// not trusted.
    pub fn commit_anchor(
        &mut self,
        tenant_id: String,
        chain_tip_hash: String,
        sequence: u64,
        occurred_at_unix: i64,
    ) -> AnchorRecord {
        require!(
            !chain_tip_hash.is_empty(),
            "audit_anchor: chain_tip_hash must not be empty"
        );
        if let Some(prev) = &self.latest {
            require!(
                sequence > prev.sequence,
                "audit_anchor: sequence must strictly advance past the last anchored sequence (stale or replayed anchor rejected)"
            );
        }

        let record = AnchorRecord {
            tenant_id,
            chain_tip_hash,
            sequence,
            occurred_at_unix,
            anchored_at_block_timestamp: env::block_timestamp(),
        };
        self.history.push(record.clone());
        self.latest = Some(record.clone());
        record
    }

    /// The most recently anchored chain-tip, or None if nothing has been
    /// anchored yet.
    pub fn get_latest_anchor(&self) -> Option<AnchorRecord> {
        self.latest.clone()
    }

    /// Total number of anchors ever committed (the full history, not
    /// just the latest) — lets a verifier sanity-check how many times
    /// this contract has been anchored to before trusting "latest".
    pub fn get_anchor_count(&self) -> u32 {
        self.history.len()
    }

    /// Read one historical anchor by its index into `history` (0-based,
    /// oldest first) — not by `sequence`, since sequence numbers come
    /// from the off-chain chain and are not necessarily contiguous from
    /// this contract's point of view (an operator could anchor every
    /// Nth tip rather than every single one).
    pub fn get_anchor_at(&self, index: u32) -> Option<AnchorRecord> {
        self.history.get(index).cloned()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use near_sdk::test_utils::VMContextBuilder;
    use near_sdk::testing_env;

    fn ctx() -> VMContextBuilder {
        VMContextBuilder::new()
    }

    #[test]
    fn commit_then_read_latest() {
        testing_env!(ctx().block_timestamp(1_000_000_000).build());
        let mut contract = AuditAnchor::new();

        let rec = contract.commit_anchor("tenant-a".to_string(), "deadbeef".to_string(), 42, 1_700_000_000);

        assert_eq!(rec.sequence, 42);
        assert_eq!(rec.anchored_at_block_timestamp, 1_000_000_000);
        assert_eq!(contract.get_anchor_count(), 1);
        assert_eq!(contract.get_latest_anchor(), Some(rec.clone()));
        assert_eq!(contract.get_anchor_at(0), Some(rec));
        assert_eq!(contract.get_anchor_at(1), None);
    }

    #[test]
    fn history_accumulates_in_order() {
        testing_env!(ctx().block_timestamp(1).build());
        let mut contract = AuditAnchor::new();

        contract.commit_anchor("tenant-a".to_string(), "hash1".to_string(), 1, 10);
        contract.commit_anchor("tenant-a".to_string(), "hash2".to_string(), 5, 20);
        contract.commit_anchor("tenant-b".to_string(), "hash3".to_string(), 9, 30);

        assert_eq!(contract.get_anchor_count(), 3);
        assert_eq!(contract.get_anchor_at(0).unwrap().chain_tip_hash, "hash1");
        assert_eq!(contract.get_anchor_at(2).unwrap().chain_tip_hash, "hash3");
        assert_eq!(contract.get_latest_anchor().unwrap().sequence, 9);
    }

    #[test]
    #[should_panic(expected = "sequence must strictly advance")]
    fn rejects_non_advancing_sequence() {
        testing_env!(ctx().block_timestamp(1).build());
        let mut contract = AuditAnchor::new();

        contract.commit_anchor("tenant-a".to_string(), "hash1".to_string(), 10, 10);
        // Same sequence again — a replayed or stale anchor — must panic,
        // not silently overwrite the real latest.
        contract.commit_anchor("tenant-a".to_string(), "hash2".to_string(), 10, 20);
    }

    #[test]
    #[should_panic(expected = "sequence must strictly advance")]
    fn rejects_regressing_sequence() {
        testing_env!(ctx().block_timestamp(1).build());
        let mut contract = AuditAnchor::new();

        contract.commit_anchor("tenant-a".to_string(), "hash1".to_string(), 10, 10);
        contract.commit_anchor("tenant-a".to_string(), "hash2".to_string(), 9, 20);
    }

    #[test]
    #[should_panic(expected = "chain_tip_hash must not be empty")]
    fn rejects_empty_hash() {
        testing_env!(ctx().block_timestamp(1).build());
        let mut contract = AuditAnchor::new();
        contract.commit_anchor("tenant-a".to_string(), "".to_string(), 1, 1);
    }
}
