---
name: hitkeep-analytics
description: 'Use for general HitKeep web analytics, saved segments, imported GA4 views, entry journeys, goals, annotations, QR campaigns, Web Vitals, Search Console landing outcomes, Opportunities or MCP setup. Route to a specialist for traffic shifts, conversions, AI visibility or tracking verification.'
---

# HitKeep Analytics

Read [procedure.md](references/procedure.md). Use production HitKeep MCP for read-only aggregates and official docs.

- Connect via **Integration → Assistants** with resource-bound OAuth (`sites:read analytics:read` and site consent) or a scoped API-client bearer token. See the [MCP guide](https://hitkeep.com/guides/integrations/mcp/).
- Start with `hitkeep_list_sites`. Check available schemas and request only needed `hitkeep_get_site_overview` sections. Use `hitkeep_get_annotations` for context.
- Discover site-shared definitions with `hitkeep_list_saved_segments`. Apply `segment_name` only where supported. Use `hitkeep_get_entry_journeys` for landing paths and `hitkeep_get_funnel_stats` for step timing.
- For retained imports use `hitkeep_get_ga4_views` with an API client allowed to manage imports and 1–90 inclusive property dates. The analytics OAuth grant alone cannot read import history.
- For search use `hitkeep_get_search_console_performance`. Pass `mapping_revision`, the same Pacific dates and a clean overall Web page URL to `hitkeep_get_search_console_landings`.
- State access gaps. Use official docs or user-supplied aggregates if the service is unavailable. Never use developer MCP or request secrets, cookies, raw hits, billing or admin changes.
