---
name: hitkeep-traffic-diagnosis
description: 'Use for HitKeep traffic, pageview, session, visitor or bounce rate changes, spikes, drops, shifts after deploys, weekday comparisons, top-moving pages or referrers, landing-page engagement, bot traffic, SEO versus referral splits and campaign source mix.'
---

# HitKeep Traffic Diagnosis

Read [procedure.md](references/procedure.md). Use the reports available through production HitKeep MCP. Flag missing evidence.

- Compare matched periods with `hitkeep_get_site_overview` and `hitkeep_get_breakdown` using `compare_from` and `compare_to`. Cite `comparison_basis`. Check `hitkeep_get_annotations` for context.
- For measurement changes check `hitkeep_get_tracking_status` or `hitkeep_get_excluded_crawlers`. For engagement use `hitkeep_get_entry_journeys` and `hitkeep_get_visible_time`.
- Check organic clicks with `hitkeep_get_search_console_performance`. Reuse its Pacific dates and `mapping_revision` for `hitkeep_get_search_console_context` or `hitkeep_get_search_console_landings` with the exact overall Web page URL. If only `hitkeep_get_search_console` exists, label its imported coverage.
