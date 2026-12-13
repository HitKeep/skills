---
name: hitkeep-traffic-diagnosis
description: 'Use for HitKeep traffic, pageview, session, visitor or bounce rate changes, spikes, drops, shifts after deploys, weekday comparisons, top-moving pages or referrers, landing-page engagement, bot traffic, SEO versus referral splits and campaign source mix.'
---

# HitKeep Traffic Diagnosis

Read [procedure.md](references/procedure.md). Inspect production HitKeep MCP schemas for authorized aggregates.

- Compare `hitkeep_get_annotations`, `hitkeep_get_site_overview` and `hitkeep_get_breakdown` using matched periods. Supply `compare_from` and `compare_to` where supported. Check `comparison_basis` for change shares.
- Use `hitkeep_get_entry_journeys` and `hitkeep_get_visible_time` for engagement. Check `hitkeep_get_tracking_status` or `hitkeep_get_excluded_crawlers` for measurement changes.
- For organic trends use `hitkeep_get_search_console_performance`. Reuse its dates and `mapping_revision` for `hitkeep_get_search_console_context` or `hitkeep_get_search_console_landings` with the exact saved page URL.
