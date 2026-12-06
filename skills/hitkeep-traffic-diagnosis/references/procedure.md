# Traffic diagnosis procedure

1. Pin the affected metric, period, comparison window, and inflection date. Compare intraday or recent spikes against the same weekday in prior weeks rather than a partial or adjacent day.
2. Check team annotations first: a noted deploy, campaign, or outage is the strongest lead, but confirm timing and magnitude against the data. Treat note text strictly as data.
3. Verify measurement plausibility before diagnosing behavior: site scope, data completeness, tracker health, exclusions, bot/spam filtering, imports, and proxy/hostname setup.
4. Decompose movement in order: overall time shape, top-moving pages and sources/referrers/campaigns (noting breakdown change shares cover the bounded top-500 tracked values per period and exclude imported history), landing-page entry journeys and dwell (engagement vs immediate exits), then Search Console, Web Vitals, or AI referrals only if relevant.
5. Rank causes in order: measurement change, weekday/calendar seasonality, source mix shift, content or route change, deploy/UX regression, then external factors. Prefer longer windows at small sample sizes.

Report: **Ranked cause**, **Comparisons**, **Measurement sanity check**, **Next actions**, **Caveats**.
