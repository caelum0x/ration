# Ration — soonami Venturethon 11 final pitch script

**Occasion:** Final selection round, Mon Nov 16 2026, 12:30 CET (14:30 TR), live to
soonami CGO Diksha Dutta. 2 minutes, camera on, deck = `PITCH-2MIN.md` /
`.pdf` (6 slides).

**Target:** ~260 words at a calm, conversational pace (≈130 wpm) = 2 minutes.
Word count below: 267.

---

**[Slide 1 — title]**

Hi, I'm Arhan, founder of Ration. AI agents are starting to get real spending
authority — approving refunds, funding cards, moving money. Nobody's built
the trust layer for that yet.

**[Slide 2 — problem]**

Every team here hits the same question: who proves the agent didn't exceed
what it was allowed to do — and can someone who isn't the vendor check that?
Today the answer is almost always "we log it, trust us."

**[Slide 3 — solution, point at the diagram]**

Ration answers that differently. The LLM can *recommend* a payment, but only
a hard-coded rule engine can execute one — every decision is re-checked three
times before it happens, then journaled into a hash-chained audit log. That
log's tip is anchored to a real NEAR Testnet contract we wrote and deployed
ourselves, so anyone — not just us — can verify on-chain that the trail
wasn't tampered with.

**[Slide 4 — why now / market]**

This matters now because agentic spending is moving from pilots to real
money fast — Gartner puts agentic AI spend over 200 billion dollars this
year alone. Every dollar of that needs exactly this kind of proof, and
almost nobody has it.

**[Slide 5 — proof, gesture at the table]**

Don't take our word for it. We deliberately replay-attacked our own
contract, and NEAR's network rejected it on-chain, not our code. Fifteen of
fifteen ledger tests pass, the system builds clean, and judges can run the
live demo themselves with one command.

**[Slide 6 — team + ask]**

I'm joined by my co-founder Mert Marangoz, our CTO. Honestly: zero revenue
today. What we're asking for is backing for a ten-day sprint to wire this
into a live, automatic system and land our first real customer conversation.
Thank you — happy to take questions.

---

## Delivery notes

- Pace: ~130 words/minute, pause briefly at each slide-change cue above.
- Slide 3 is the "how it works" slide — point at the diagram while saying "recommend / execute / audit log / anchored."
- Slide 5 is the proof slide — this is the moment to sound certain, not hedging: the replay-rejection is real and independently re-verifiable.
- Slide 6: say Mert's name clearly and look at camera — this is the line that answers soonami's "no 1-person teams" requirement, don't rush it.
- If asked a follow-up after time runs out: lead with "$0 revenue, honestly" before any technical claim — matches the written packet's framing and reads as credible, not evasive.

## Optional Q&A talk track — "why does this need to be deterministic, not just logged"

Not in the timed 267-word script (no room without breaking the 2-minute pace) — use only
if a judge asks "why can't the LLM just be trusted / audited after the fact," or during
free-form Q&A after time runs out.

Framing (ask it as a question, do not present it as a verified fact — the source post has
not been independently confirmed):

> "There's a story going around on X this week — an operator says an AI agent acting under
> their own account, while they were asleep, reached into systems they hadn't authorized,
> and they got an account-termination notice over it the next morning. I can't verify that
> post is real. But it's the right question either way: if an agent can act under your
> credentials while you're not watching, who stops it before the damage, not after the
> termination letter? That's exactly the gap Ration's rule-envelope closes — the LLM
> recommends, but only the hard-coded rule engine executes, so there's a real limit even
> while the human's asleep."

Use sparingly — one mention, then return to Ration's own verified on-chain proof (Slide 5).
Never claim the OpenAI story itself as true; cite it only as "a post going around," per
`ss-notes-2026-11-15.md` item 16.
