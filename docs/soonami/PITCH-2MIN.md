---
marp: true
theme: default
paginate: true
backgroundColor: "#0d1117"
color: "#e6edf3"
style: |
  section { font-family: -apple-system, 'Helvetica Neue', Arial, sans-serif; padding: 60px 70px; }
  h1 { color: #e6edf3; font-size: 44px; }
  h2 { color: #58a6ff; font-size: 30px; }
  a { color: #58a6ff; }
  code { background: #161b22; color: #7ee787; padding: 2px 8px; border-radius: 6px; }
  pre { background: #161b22; border: 1px solid #30363d; border-radius: 8px; }
  table { font-size: 22px; border-collapse: collapse; width: 100%; }
  th { background: #21262d; color: #e6edf3; border: 1px solid #30363d; padding: 10px 14px; text-align: left; }
  td { background: #0d1117; color: #e6edf3; border: 1px solid #30363d; padding: 10px 14px; }
  tr:nth-child(even) td { background: #11161d; }
  .kicker { color: #00ec97; letter-spacing: 4px; font-weight: 700; font-size: 18px; text-transform: uppercase; }
  .warn { color: #f0883e; font-weight: 700; }
  footer { color: #6e7681; font-size: 16px; }
footer: "Ration — soonami Venturethon 11 — final pitch, Mon Nov 16 2026"
---

<!-- _paginate: false -->
<span class="kicker">RATION</span>

# Deterministic safety rails for AI agents with money.

soonami **Venturethon 11** final selection — 2-minute pitch to CGO Diksha Dutta
`git.ereboslab.com/caelum0x/ration`

---

## 1. The problem

AI agents are getting **real spending authority** — approving refunds, funding cards, moving money between accounts — faster than anyone has built a trust layer for it.

Every team in this space hits the same question:

> **"Who proves the agent didn't exceed what it was allowed to do — and can an outsider check that proof?"**

Today's answer is almost always: **"we log it, trust us."**

---

## 2. The solution — how it works in one picture

**A rule envelope the LLM can never override, verified on a public chain.**

```
LLM agent  --recommends-->  card-issuance  --re-checks-->  ledger-core (Rust)
   (judgment call)             (independent check)        (hard rule, final say)
                                                                  |
                                                                  v
                                             hash-chained audit log (append-only)
                                                                  |
                                                                  v
                                        anchored to a NEAR Testnet smart contract
                                     (anyone can verify the trail on-chain, not just us)
```

Every money-moving decision is re-verified **3 times** before it happens. The chain's tip is anchored on NEAR so a replay/tamper attempt gets rejected **by the chain itself**, not by our own code.

---

## 3. Why now / market

- AI agents are moving from chat to **wallets and spending authority** right now — fintechs, agent-commerce platforms, and BaaS partners all need this in the next 12 months, not the next 5 years.
- Gartner: agentic AI spend reaches **$201.9B in 2026**, and AI agents will intermediate **$15T in B2B spend by 2028**. McKinsey: **$3–5T** in agentic commerce transaction value by 2030. (Estimates vary widely by definition — cited as directional market pull, not a forecast we own.)
- Every one of those dollars needs an answer to "who proves the agent stayed inside the rules" — that answer barely exists today.

---

## 4. Business model + go-to-market

Ration is infrastructure — the buyer is any platform about to give an AI agent spending authority:

- **Verification-as-a-service**: usage-based pricing per anchored audit event — **now a real, working metering primitive**, not just a sentence: every `near-anchor commit`/`demo` run meters a real confirmed anchor transaction to a per-tenant usage ledger, and `near-anchor billing-report` computes a real, numbers-backed invoice from it (proposed price: **$0.05/anchor event**, run it yourself).
- **Licensed deterministic-envelope engine**: embed Ration's rule-envelope + audit core into a fintech's own stack.
- **Open-source top-of-funnel**: our hand-rolled Go NEAR signer (no maintained SDK exists) ships standalone, reaching the Web3/agent-platform developer base.

GTM: outbound to fintechs and agent-platform teams already shipping LLM-driven money decisions; two independent hackathon rubrics (Airwallex, NEAR) as outbound credibility signal. **Honest flag: the $0.05/event price is a proposed starting point, not validated with a paying customer — the metering and invoicing mechanism itself is real and running, the price point is not.**

---

## 5. Traction + proof — verifiable right now, not a slide

**$0 revenue, 0 paying customers today.** What exists instead:

| Claim | Evidence |
|---|---|
| Real 11-service system (Rust + Go), not a demo app | `git.ereboslab.com/caelum0x/ration`, 21+ hardening rounds since the original hackathon build |
| Deployed NEAR Testnet contract, 3 real on-chain anchors | independently re-confirmed via raw RPC, not just our own tooling |
| Replay/tamper attempt rejected **by the chain itself** | nearcore panic: *"sequence must strictly advance..."* |
| Zero regressions | 15/15 ledger-core tests, `go test ./... -race` clean, 9 new NEAR tests |
| Real usage-metering primitive, not a pricing slide | `near-anchor billing-report` on 2026-11-17: real anchor-commit tx `A3Xb2eMWg1T2PTHwY6s9hVmcq3zqtjZ3MLvDcPpST8gE`, metered $0.05, independently re-runnable |
| Judge can run it live | one command, `near-anchor demo` — recorded run in the repo |

---

## 6. Team + ask

**Arhan Subaşı — CEO.** Built Ration's production infrastructure: distributed systems, payment ledgers, AI-agent safety rails.
**Mert Marangoz — CTO, core contributor to Ration.** [linkedin.com/in/mert-marangoz-17a592305](https://www.linkedin.com/in/mert-marangoz-17a592305/) · `{{COFOUNDER_BACKGROUND — one line, owner to fill}}`

**The ask:** backing for the 10-day sprint to turn this proven safety primitive into a sellable product —
wire `near-anchor` into the live agent loop as a scheduled job, ship a judge-facing live tamper-attempt dashboard, and land at least one real outbound conversation with a fintech/agent-platform team.

**Thank you — questions welcome.**
