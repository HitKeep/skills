# Tracking verification procedure

1. Confirm site, host, environment and install method. Check for duplicate trackers. Record a baseline, then ask the user to open a permitted test page once. Verify only when Live shows one fresh pageview matching the path and time after the baseline. HTTP 202, events or newer site activity alone are insufficient.
2. Check consent, Do Not Track, exclusions, blockers, CSP, proxy headers, script source, version and cache age. Historical defaults cannot prove freshness. Test a versioned URL if stale. Verify automatic and custom events separately by name, key and value. Event totals count occurrences. Property values count distinct native sessions per value, excluding imports. The same session can appear under multiple values.
3. Excluded crawler counts are browser requests by product and UTC day. They cannot verify identity or measure visits or log fetches. Missing days are unknown.
4. For the ten busiest paths compare measured and tracked views before citing median visible milliseconds. Null means unmeasured. Foreground beacons can measure single-page exits. Next-hit dwell estimates cannot.
5. Report evidence, gaps and the next user check. Empty reports alone cannot establish a broken install.
