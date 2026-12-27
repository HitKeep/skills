---
name: hitkeep-analytics
description: 'Use for general HitKeep web analytics, saved segments, imported GA4 views, entry journeys, goals, annotations, QR campaigns, Web Vitals, Search Console landing outcomes, Opportunities, filtered exports, DuckDB downloads, site migration or MCP setup. Route to a specialist for traffic shifts, conversions, AI visibility or tracking verification.'
---

# HitKeep Analytics

Read [procedure.md](references/procedure.md). Use production HitKeep MCP read-only. Never request secrets or raw data.

- Connect via [Integration → Assistants](https://hitkeep.com/guides/integrations/mcp/) with OAuth (`sites:read analytics:read`, selected sites) or a scoped API client.
- For reports only, call `hitkeep_list_sites`. Use available tools. Keep filters and flag gaps. Limit `hitkeep_get_site_overview` sections, e.g. `["kpis"]`. Check `hitkeep_get_annotations`.
- Find `segment_name` via `hitkeep_list_saved_segments`, landing paths via `hitkeep_get_entry_journeys` and step timing via `hitkeep_get_funnel_stats`.
- `hitkeep_get_opportunities` reads saved results for `site_id`. Optionally filter by workflow `status` and set `limit`. Check `observation.state`. If absent, freshness is unknown.
- `hitkeep_get_ga4_views` needs an API client with `site.manage_data` and inclusive property dates. Analytics OAuth cannot read imports.
- Reuse `hitkeep_get_search_console_performance` Pacific dates and `mapping_revision` with a clean overall Web URL in `hitkeep_get_search_console_landings`.
- For [takeout](https://hitkeep.com/guides/data/takeout/) use `hitkeep_get_api_reference` (`GET /api/sites/{id}/takeout`) for docs only. Keep site transfers in the dashboard. Review conflicts before import.
