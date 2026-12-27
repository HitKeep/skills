---
name: hitkeep-ecommerce-analyst
description: 'Use for HitKeep ecommerce, revenue, orders, average order value, products, UTM campaign ROAS or ROI, goal conversion, checkout or SaaS signup funnel drop-off, step timing, page dwell versus transition bottlenecks and breakdowns by entry_source, device, country, browser or landing page.'
---

# HitKeep Ecommerce & Funnel Analyst

Read [procedure.md](references/procedure.md). Use only available production HitKeep MCP aggregates. Report missing evidence.

- Compare `hitkeep_get_ecommerce` with a traffic baseline from `hitkeep_get_site_overview`. Report `checkout_completion_rate` (`completed_checkout_sessions / checkout_sessions`) and `order_linkage_rate` (`linked_orders / orders`). Label legacy `checkout_conversion_rate` (`orders / checkout_starts`) separately. All three are percentages.
- Get funnel IDs from the overview with `sections: ["goals"]`. Pass a funnel ID, supported filters and an optional first-touch `breakdown` to `hitkeep_get_funnel_stats`.
- For conversion by source and landing page use `hitkeep_get_entry_journeys` with `goal_id`. For event properties, call `hitkeep_get_event_breakdown` with `event_name` to discover keys. Add a returned `property_key` for distinct native sessions per value.
