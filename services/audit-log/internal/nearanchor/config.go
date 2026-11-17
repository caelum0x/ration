package nearanchor

import (
	"fmt"
	"os"
	"strconv"
)

// defaultFunctionCallGas is 100 Tgas — nearcore's own convention for a
// single, simple contract call (the protocol-wide max per function
// call is 300 Tgas); commit_anchor/new are both small, O(1) methods, so
// this is comfortably more than either ever needs.
const defaultFunctionCallGas = 100_000_000_000_000

// Config holds everything the near-anchor CLI needs, read from the
// environment (RATION_NEAR_ANCHOR_* — matches every other Go service in
// this repo's env-var-based config convention, see
// services/audit-log/internal/config). None of these have safe
// defaults for SignerAccountID/SignerSecretKey/ContractID — Load
// returns an error rather than silently anchoring to nothing or signing
// with an empty key.
type Config struct {
	RPCURL          string
	FaucetURL       string
	DataDir         string
	AuditLogPath    string
	ContractID      string
	SignerAccountID string
	SignerSecretKey string
	Gas             uint64

	// BillingLedgerPath and BillingPricePerAnchorEventUSDCents drive
	// the real usage-metering primitive in internal/billing — see
	// that package's doc comment for why this exists and what it does
	// (and does not) prove. Both have safe defaults so metering is
	// on by default for every commit/demo run, same as the rest of
	// this tool's env-var convention.
	BillingLedgerPath                  string
	BillingPricePerAnchorEventUSDCents int64
}

// LoadForCommit reads the subset of config needed to read the local
// chain tip and submit it on-chain (near-anchor commit/verify) —
// ContractID, SignerAccountID and SignerSecretKey are required; the
// rest have the same sane defaults the rest of this repo already uses.
func LoadForCommit() (Config, error) {
	cfg := Config{
		RPCURL:          getenvDefault("RATION_NEAR_ANCHOR_RPC_URL", DefaultRPCURL),
		FaucetURL:       getenvDefault("RATION_NEAR_ANCHOR_FAUCET_URL", DefaultFaucetURL),
		DataDir:         getenvDefault("RATION_AUDIT_LOG_DATA_DIR", "./data"),
		ContractID:      os.Getenv("RATION_NEAR_ANCHOR_CONTRACT_ID"),
		SignerAccountID: os.Getenv("RATION_NEAR_ANCHOR_SIGNER_ACCOUNT_ID"),
		SignerSecretKey: os.Getenv("RATION_NEAR_ANCHOR_SIGNER_SECRET_KEY"),
		Gas:             defaultFunctionCallGas,
	}
	cfg.AuditLogPath = os.Getenv("RATION_NEAR_ANCHOR_AUDIT_LOG_PATH")
	cfg.BillingLedgerPath = getenvDefault("RATION_BILLING_LEDGER_PATH", cfg.DataDir+"/billing.jsonl")
	cfg.BillingPricePerAnchorEventUSDCents = getenvDefaultInt64("RATION_BILLING_PRICE_PER_ANCHOR_EVENT_USD_CENTS", 5)

	var missing []string
	if cfg.ContractID == "" {
		missing = append(missing, "RATION_NEAR_ANCHOR_CONTRACT_ID")
	}
	if cfg.SignerAccountID == "" {
		missing = append(missing, "RATION_NEAR_ANCHOR_SIGNER_ACCOUNT_ID")
	}
	if cfg.SignerSecretKey == "" {
		missing = append(missing, "RATION_NEAR_ANCHOR_SIGNER_SECRET_KEY")
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("nearanchor: missing required env var(s): %v", missing)
	}
	return cfg, nil
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// getenvDefaultInt64 parses key as a base-10 integer, falling back to
// def on an unset or malformed value — billing price is a soft
// knob (see internal/billing.DefaultPricePerAnchorEventUSDCents), not
// something a bad env var should ever make this tool crash over.
func getenvDefaultInt64(key string, def int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}
