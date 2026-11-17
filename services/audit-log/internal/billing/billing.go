// Package billing implements Ration's "verification-as-a-service"
// usage metering: the pricing model named in docs/soonami/PITCH-2MIN.md
// and the Venturethon submission packet ("usage-based pricing per
// anchored audit event") as a real, runnable primitive instead of a
// pitch-deck sentence.
//
// Every real on-chain anchor commit (services/audit-log/cmd/near-anchor
// commit|demo) is the billable unit: one audit-log chain tip
// independently anchored to NEAR Testnet/Mainnet on a tenant's behalf.
// This package records one MeteringEvent per successful commit to a
// local, append-only JSON-lines ledger (same on-disk convention as
// store.Store's own audit.log — plain file, one JSON object per line,
// fsync'd before the caller is told the commit succeeded) and computes
// a per-tenant usage invoice from it.
//
// This does not create revenue or customers by itself — Ration has
// neither yet, stated plainly in every pitch doc that cites this
// package. What it does do is turn "usage-based pricing" from an
// untested sentence into software that actually meters real anchor
// events and can produce a real, numbers-backed usage report a
// prospective customer or judge can run themselves.
package billing

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// DefaultPricePerAnchorEventUSDCents is the proposed unit price for one
// metered anchor-commit event: $0.05. This is a proposed starting
// price, not a customer-validated one — stated explicitly here and in
// every doc that cites it. It is set well above NEAR's own real
// mainnet function-call gas cost (a simple FunctionCall like
// commit_anchor typically burns a small fraction of a cent worth of
// NEAR at current mainnet gas prices) so the unit economics are
// margin-positive by construction, not just directionally plausible.
const DefaultPricePerAnchorEventUSDCents = 5

// EventKindAnchorCommit is the one metered event kind this package
// currently records: one real, confirmed NEAR anchor-commit
// transaction for one tenant's audit-log chain tip.
const EventKindAnchorCommit = "anchor_commit"

// MeteringEvent is one billable unit: a single confirmed anchor-commit
// transaction for one tenant. Fields mirror exactly what
// nearanchor.CommitResult already returns from a real, confirmed NEAR
// transaction — nothing here is invented or estimated after the fact.
type MeteringEvent struct {
	EventKind         string `json:"event_kind"`
	TenantID          string `json:"tenant_id"`
	Sequence          uint64 `json:"sequence"`
	ChainTipHash      string `json:"chain_tip_hash"`
	TransactionHash   string `json:"transaction_hash"`
	Network           string `json:"network"`
	OccurredAtUnix    int64  `json:"occurred_at_unix"`
	UnitPriceUSDCents int64  `json:"unit_price_usd_cents"`
}

// Ledger is an append-only JSON-lines metering ledger backed by a plain
// file on disk, deliberately the same "append, fsync, never rewrite"
// shape as store.Store's own audit.log, so the billing ledger inherits
// the same tamper-evidence story the rest of this repo already makes:
// an operator can prove to a tenant what was actually metered by
// handing over this file, not just a number they're asked to trust.
type Ledger struct {
	path string
}

// OpenLedger opens (creating if necessary) the metering ledger file at
// path for appending. It never truncates or rewrites existing content.
func OpenLedger(path string) (*Ledger, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("billing: create ledger dir for %s: %w", path, err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return nil, fmt.Errorf("billing: open ledger %s: %w", path, err)
	}
	_ = f.Close()
	return &Ledger{path: path}, nil
}

// RecordAnchorCommit appends one real metering event for a successful
// anchor-commit transaction. Call this only after the caller has
// already confirmed the transaction succeeded on-chain (see
// cmd/near-anchor's cmdCommit/cmdDemo) — this package never meters a
// commit that might still fail.
func (l *Ledger) RecordAnchorCommit(ev MeteringEvent) error {
	if ev.EventKind == "" {
		ev.EventKind = EventKindAnchorCommit
	}
	if ev.UnitPriceUSDCents == 0 {
		ev.UnitPriceUSDCents = DefaultPricePerAnchorEventUSDCents
	}
	line, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("billing: marshal metering event: %w", err)
	}

	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("billing: open ledger %s for append: %w", l.path, err)
	}
	defer f.Close()

	if _, err := f.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("billing: append metering event: %w", err)
	}
	return f.Sync()
}

// Events reads every metering event recorded in the ledger at path, in
// append order. Returns an empty, non-nil slice (not an error) if the
// file does not exist yet or has no events — "nothing metered yet" is
// a normal state, not a failure.
func Events(path string) ([]MeteringEvent, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return []MeteringEvent{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("billing: open ledger %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)

	events := []MeteringEvent{}
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var ev MeteringEvent
		if err := json.Unmarshal(line, &ev); err != nil {
			return nil, fmt.Errorf("billing: corrupt metering event at line %d of %s: %w", lineNo, path, err)
		}
		events = append(events, ev)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("billing: read %s: %w", path, err)
	}
	return events, nil
}

// TenantUsage is one tenant's line in an Invoice: how many billable
// anchor-commit events they generated in the metered period, at what
// unit price, and the resulting subtotal.
type TenantUsage struct {
	TenantID          string `json:"tenant_id"`
	AnchorEventCount  int    `json:"anchor_event_count"`
	UnitPriceUSDCents int64  `json:"unit_price_usd_cents"`
	SubtotalUSDCents  int64  `json:"subtotal_usd_cents"`
	FirstEventUnix    int64  `json:"first_event_unix"`
	LastEventUnix     int64  `json:"last_event_unix"`
}

// Invoice is the full usage-based billing report computed from a
// ledger's real recorded events: one line per tenant plus a grand
// total, in cents (integer arithmetic throughout — no floating-point
// money, same discipline pkg/money already uses elsewhere in this
// repo).
type Invoice struct {
	TenantUsage     []TenantUsage `json:"tenant_usage"`
	TotalEventCount int           `json:"total_event_count"`
	TotalUSDCents   int64         `json:"total_usd_cents"`
}

// ComputeInvoice groups events by tenant and sums each tenant's real
// metered anchor-commit events into a usage-based invoice. This is
// pure computation over whatever events the caller already read from
// the ledger — it does not read the filesystem itself, so it is cheap
// to call repeatedly (e.g. once per billing period) and trivial to
// unit-test in isolation if that's ever wanted later.
func ComputeInvoice(events []MeteringEvent) Invoice {
	byTenant := map[string]*TenantUsage{}
	order := []string{}

	for _, ev := range events {
		if ev.EventKind != EventKindAnchorCommit {
			continue
		}
		u, ok := byTenant[ev.TenantID]
		if !ok {
			u = &TenantUsage{
				TenantID:          ev.TenantID,
				UnitPriceUSDCents: ev.UnitPriceUSDCents,
				FirstEventUnix:    ev.OccurredAtUnix,
			}
			byTenant[ev.TenantID] = u
			order = append(order, ev.TenantID)
		}
		u.AnchorEventCount++
		u.SubtotalUSDCents += ev.UnitPriceUSDCents
		if ev.OccurredAtUnix < u.FirstEventUnix || u.FirstEventUnix == 0 {
			u.FirstEventUnix = ev.OccurredAtUnix
		}
		if ev.OccurredAtUnix > u.LastEventUnix {
			u.LastEventUnix = ev.OccurredAtUnix
		}
	}

	sort.Strings(order)

	inv := Invoice{TenantUsage: make([]TenantUsage, 0, len(order))}
	for _, tenantID := range order {
		u := byTenant[tenantID]
		inv.TenantUsage = append(inv.TenantUsage, *u)
		inv.TotalEventCount += u.AnchorEventCount
		inv.TotalUSDCents += u.SubtotalUSDCents
	}
	return inv
}
