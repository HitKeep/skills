# Tracking verification procedure

1. Confirm site, hostname, environment, install method and test action. Compare current tracker source, version and last activity with a fresh accepted hit or event. Verify automatic events independently of custom events. Check event property keys and values. Historical defaults cannot establish script freshness.
2. Check script loading, consent, Do Not Track, blockers, CSP, exclusions, host and trusted proxy headers. After proxy upgrades verify the served script and cache age. Test a versioned URL if stale code persists.
3. Excluded crawler counts are browser requests by product and UTC day. They cannot verify identity or measure visits or log fetches. Missing days are unknown.
4. For the ten busiest paths compare measured and tracked views before citing median visible milliseconds. Null means unmeasured. Foreground beacons can measure single-page exits. Next-hit dwell estimates cannot.
5. Report what was verified, remaining gaps and the next check. Empty reports alone cannot establish a broken install.
