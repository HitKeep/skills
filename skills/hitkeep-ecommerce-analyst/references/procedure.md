# Ecommerce and funnel conversion procedure

1. Match periods, filters and traffic baselines. Separate conversion, average order value, products and campaigns. ROAS needs attributed revenue and matching spend. ROI needs profit and costs.
2. Use the selected dates and filters. Flag unavailable measures. Completion is the share of distinct checkout sessions with a strictly later purchase in that session. Linkage is the share of orders with an earlier start in the same session. Null means no denominator. Missing links cannot prove abandonment. Legacy orders per start event can exceed 100%.
3. Give step entries, completions and drop-off. Compare `median_dwell_seconds` on a step with `median_seconds_from_previous` between steps. Missing timing is unknown. Timing alone cannot establish friction.
4. Compare first-touch segments with overall rates and completion time. “Other” groups the remaining sessions. Check entry journeys, event properties or Web Vitals. Keep geographic and network data aggregate-only.
5. Give evidence, uncertainty and next action. For purchases and refunds point to the filtered transaction export (CSV, TSV or gzip CSV). Never request the file.
