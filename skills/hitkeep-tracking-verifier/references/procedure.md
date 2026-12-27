# Tracking verification procedure

1. Check site, host, setup and duplicates. Record a baseline. Ask the user to open a permitted test page once. Verify only when Live shows one fresh pageview matching the path and time after the baseline. HTTP 202, events or newer site activity alone are insufficient.
2. Check consent, Do Not Track, exclusions, blockers, CSP, proxy headers, source, version and cache age. Defaults cannot prove freshness. Test a versioned URL if stale. Check automatic and custom events separately by name, key and value. Event totals count occurrences. Properties count distinct native sessions per value, excluding imports. Sessions can span values.
3. Excluded crawler counts cover browser requests by product and UTC day. They cannot prove identity, visits or log fetches. Missing days are unknown.
4. For the ten busiest paths compare measured and tracked views before citing median visible ms. Null means unmeasured. Foreground beacons can measure single-page exits. Next-hit dwell cannot.
5. Give evidence, gaps and next check. Empty reports alone cannot prove failure.
