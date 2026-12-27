---
name: hitkeep-traffic-diagnosis
description: 'Use for HitKeep traffic, pageview, session, visitor or bounce rate changes, spikes, drops, shifts after deploys, weekday comparisons, top-moving pages or referrers, landing-page engagement, bot traffic, SEO versus referral splits and campaign source mix.'
---

# HitKeep Traffic Diagnosis

Read [procedure.md](references/procedure.md). Use production HitKeep MCP. Flag gaps.

- Compare `hitkeep_get_site_overview` and `hitkeep_get_breakdown` with matched RFC3339 `compare_from` and `compare_to`. Set `dimension` for breakdowns. Cite `comparison_basis`, `share_denominator` and `unknown_counterparts`. Read `share_of_change` as a signed fraction of comparable net `pageview_change`. Check `hitkeep_get_annotations`.
- Check `hitkeep_get_tracking_status` or `hitkeep_get_excluded_crawlers`. Match `site_id`, `from` and `to` on `hitkeep_get_entry_journeys` and `hitkeep_get_visible_time`. If missing, flag unverified scope and withhold comparisons.
- Reuse Pacific dates and `mapping_revision` from `hitkeep_get_search_console_performance` for `hitkeep_get_search_console_context` or `hitkeep_get_search_console_landings`. Landings need a clean overall Web URL. Flag legacy `hitkeep_get_search_console` coverage.
