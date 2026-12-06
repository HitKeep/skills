---
name: hitkeep-analytics
description: 'Use this skill for general HitKeep web analytics questions, multi-metric summaries, entry journeys, funnel or goal overviews, annotations, QR campaigns, Web Vitals, Search Console, Opportunities, or MCP setup. Route to a specialist skill when the task specifically targets a traffic spike/drop (hitkeep-traffic-diagnosis), revenue or funnel conversion/timing (hitkeep-ecommerce-analyst), AI crawlers/referrals (hitkeep-ai-visibility-analyst), or broken tracking (hitkeep-tracking-verifier).'
---

# HitKeep Analytics

Read [procedure.md](references/procedure.md) before analyzing data. It is the canonical, transport-neutral reasoning procedure shared with HitKeep Ask AI.

## External-agent adapter

- Use production HitKeep MCP for scoped, read-only aggregate analytics and official docs lookup.
- Connect via **Integration → Assistants** using resource-bound OAuth (`sites:read analytics:read` plus consented sites) or a scoped API-client bearer token. See the [MCP guide](https://hitkeep.com/guides/integrations/mcp/). Installing skills does not grant data access.
- Call `hitkeep_list_sites` first, then request only the site overview `sections` or specialist tools needed; inspect live tool schemas instead of assuming defaults.
- Use `hitkeep_get_annotations` before explaining movement, `hitkeep_get_entry_journeys` for landing-page follow-through and dwell, and `hitkeep_get_funnel_stats` (with optional `filters` and `breakdown`) for funnel drop-off and timing.
- If MCP is unavailable, state what cannot be verified and fall back to official HitKeep docs or user-provided data.
- Never use local `hk` developer MCP for customer analytics, and never request dashboard cookies, raw visitor/hit rows, credentials, billing mutations, or admin actions.

Delegate to `$hitkeep-traffic-diagnosis`, `$hitkeep-ecommerce-analyst`, `$hitkeep-ai-visibility-analyst`, or `$hitkeep-tracking-verifier` when installed and the question matches one specialist.
