---
name: hitkeep-analytics
description: 'Use for general HitKeep web analytics, saved segments, imported GA4 views, entry journeys, goals, annotations, QR campaigns, Web Vitals, Search Console landing outcomes, Opportunities, filtered exports, DuckDB downloads, site migration or MCP setup. Route to a specialist for traffic shifts, conversions, AI visibility or tracking verification.'
---

# HitKeep Analytics

Read [procedure.md](references/procedure.md). Use production HitKeep MCP for read-only aggregates. For setup or export guidance, skip site discovery.

- Connect under **Integration → Assistants** with OAuth (`sites:read analytics:read` and selected sites) or a scoped API client. See the [MCP guide](https://hitkeep.com/guides/integrations/mcp/). Never request secrets or raw data.
- For reports, call `hitkeep_list_sites`. Use available schemas, preserve filters and flag missing evidence. Request only needed `hitkeep_get_site_overview` sections, e.g. `["kpis"]`. Check `hitkeep_get_annotations` for context.
- Discover `segment_name` with `hitkeep_list_saved_segments`. Use `hitkeep_get_entry_journeys` for landing paths and `hitkeep_get_funnel_stats` for step timing.
- `hitkeep_get_ga4_views` needs an API client with `site.manage_data` and inclusive property dates. Analytics OAuth cannot read imports.
- For search, reuse `hitkeep_get_search_console_performance` Pacific dates and `mapping_revision` with a clean overall Web page URL in `hitkeep_get_search_console_landings`.
- See the [takeout guide](https://hitkeep.com/guides/data/takeout/). If available, pass `GET /api/sites/{id}/takeout` to `hitkeep_get_api_reference` for documentation only. Keep transfers in the dashboard. Review conflicts before import.
