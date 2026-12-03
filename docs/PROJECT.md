# Project record

## Objective

Review Go dependencies offline from go.mod and go.sum: replace directives, vanity imports, pseudo-versions, retracted or deprecated modules, licenses. Produces a risk report; govulncheck is suggested, not run.

## Scope

- In scope: Detecting replace directives (SK007-R01), pseudo-versions (SK007-R02), missing sum entries (SK007-R03), vanity import anomalies (SK007-R04), direct v0.x dependencies (SK007-R05), restricted licenses (SK007-R06), and retract/deprecated notices (SK007-R07).
- Out of scope: Vulnerability database queries, calling proxy.golang.org, and auditing non-Go languages.

## Effort metrics

| Metric | Value |
|---|---|
| Tokens (input / output) | 1653151 / 110757 |
| Hours (human) | pending measurement |
| Cost (USD) | 2.6522 |

## Factory run sk007 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | generation | google/gemini-4-argon | yes | 6131 | 37214 | 0 | 0 | 0.7688 |
| 2026-12-03 | generation | google/gemini-4-argon | yes | 6131 | 35166 | 0 | 0 | 0.7278 |
| 2026-12-03 | generation | google/gemini-4-argon | yes | 6336 | 33595 | 0 | 0 | 0.6972 |
| 2026-12-03 | fix-1 | google/gemini-3.8-flash | no | 77142 | 570 | 0 | 277682 | 0.0808 |
| 2026-12-03 | fix-2 | google/gemini-3.8-flash | no | 167628 | 821 | 0 | 179202 | 0.1422 |
| 2026-12-03 | fix-3 | google/gemini-3.8-flash | no | 99677 | 1141 | 0 | 257261 | 0.0983 |
| 2026-12-03 | audit | google/gemini-3.8-flash | no | 130199 | 683 | 0 | 440459 | 0.1332 |
| 2026-12-03 | docs | google/gemini-3.1-flash-lite | no | 5303 | 1567 | 0 | 0 | 0.0037 |

Total: $2.6522. Prices: vertex line, as measured by its adapter. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).
