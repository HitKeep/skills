# Ecommerce and funnel conversion procedure

1. Establish current and comparison periods, target outcome (revenue, orders, goal, or funnel completion), and traffic baseline.
2. Decompose movement into traffic volume, conversion rate, average order value, product mix, and source/campaign mix.
3. For configured funnels, pair step drop-off with timing:
   - High `median_dwell_seconds` + high drop-off indicates on-page friction at that step.
   - Short page dwell + long `median_seconds_from_previous` indicates detours or hesitation between steps.
   - Omitted timing fields mean insufficient timing evidence, never zero.
4. Use first-touch breakdowns (`entry_source`, `ai_source`, `device`, `country`, `browser`, `utm_source`, `utm_campaign`, `landing`) to compare segment rate and completion time against overall funnel baseline. Sessions outside top ranked segments aggregate into `Other`; check entry journeys or filtered breakdowns before blaming a single channel.
5. Add event breakdowns or Web Vitals only when form/checkout behavior or page speed may explain drop-off. Treat city, provider, and ASN rows strictly as aggregate context, never identity.
6. Stay aggregate-only; route customer orders or raw hits to authorized exports or takeout.

Report: **Verdict**, **Baseline comparison**, **Bottleneck/segment evidence** (with timing and deltas), **Next actions**, **Caveats**.
