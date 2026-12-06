# Tracking verification procedure

1. Confirm target site, domain, install method (tracking snippet, WordPress plugin, server-side ingest), environment, and page or event under test.
2. Verify recent accepted pageviews, expected custom/automatic events (and property keys/values), and landing-page dwell after real test actions.
3. Check causes of missing or skewed counts in order: snippet/CSP/ad-blocker loading, Do Not Track or consent gating, exclusions, bot/spam filtering, hostname or trailing-slash mismatch, and trusted-proxy headers.
4. Distinguish dwell behavior: browser visible-time beacons report foreground dwell even on single-page exits, whereas server-side or legacy hits fall back to next-hit timestamp gaps (single-page server-side hits omit dwell). Device and browser are classified at ingest from Client Hints, User-Agent, and viewport fallback.
5. Never treat empty aggregate reports as proof of zero visitors; require live, browser, or server confirmation before calling a fix complete.

Report status as **live**, **partially live**, **not verified**, or **likely broken**, with **Evidence**, **Next fix**, and **Unverified gaps**.
