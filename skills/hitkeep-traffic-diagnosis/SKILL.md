---
name: hitkeep-traffic-diagnosis
description: 'Use this skill whenever the user asks why HitKeep traffic, pageviews, sessions, visitors, bounce rate, or sources spiked, dropped, or shifted—including deploy impacts, weekday comparisons, top-moving pages or referrers, landing-page engagement, bot/spam checks, or SEO vs referral splits. Do not use for initial installation verification (hitkeep-tracking-verifier) or revenue/checkout funnels (hitkeep-ecommerce-analyst).'
---

# HitKeep Traffic Diagnosis

Read [procedure.md](references/procedure.md) and follow it as the canonical diagnostic procedure.

## External-agent adapter

- Use production HitKeep MCP for scoped aggregate reports and official docs. Inspect live tool schemas instead of copying limits or defaults here.
- Recommended sequence: `hitkeep_get_annotations` → `hitkeep_get_site_overview` (with `compare_from`/`compare_to`) → `hitkeep_get_breakdown` (with `compare_from`/`compare_to` on `page` and `referrer` or `utm_source`) → `hitkeep_get_entry_journeys` (to see whether extra traffic engaged or exited immediately).
- Always report the `comparison_basis` caveat when citing breakdown change shares. If MCP is unavailable, state what cannot be verified.
- Keep diagnosis aggregate-only and return one ranked explanation rather than a flat list of guesses.
