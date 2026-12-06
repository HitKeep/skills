---
name: hitkeep-ecommerce-analyst
description: 'Use this skill whenever the user asks about HitKeep revenue, orders, average order value, products, campaign revenue, ROAS or ROI evidence, goal conversion, checkout or SaaS/lead funnel drop-off, funnel step timing, page dwell vs transition bottlenecks, or per-dimension funnel breakdowns (entry_source, ai_source, device, country, browser, landing, UTM).'
---

# HitKeep Ecommerce & Funnel Analyst

Read [procedure.md](references/procedure.md) and follow it as the canonical conversion-analysis procedure.

## External-agent adapter

- Use production HitKeep MCP for scoped aggregate reports and official docs. Inspect live tool schemas instead of copying dimensions or limits here.
- For ecommerce questions, combine `hitkeep_get_site_overview` (goals/traffic baseline) with `hitkeep_get_ecommerce`.
- For checkout, signup, or lead funnels, read funnel IDs from `hitkeep_get_site_overview` (`sections: ["goals"]`), then call `hitkeep_get_funnel_stats` with optional `filters` (including `landing` or `entry_source`) and a first-touch `breakdown`. Use `hitkeep_get_entry_journeys` with `goal_id` to inspect which source + landing-page paths convert.
- Keep analysis aggregate-only; route customer-level orders or raw events to supported exports or takeout.
