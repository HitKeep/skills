---
name: hitkeep-tracking-verifier
description: 'Use for HitKeep tracking verification, installed or firing scripts, tracker version, stale proxy caches, missing pageviews, automatic events, outbound clicks, downloads, form submissions, visible-time dwell gaps, excluded crawlers like OAI-SearchBot, WordPress, blockers, CSP or Do Not Track.'
---

# HitKeep Tracking Verifier

Read [procedure.md](references/procedure.md). Use available production HitKeep MCP reports and official setup docs. Flag missing diagnostics.

- Call `hitkeep_get_tracking_status` with only the site ID. Compare the latest hit and event times with a fresh test.
- For events use `hitkeep_get_event_names` and `hitkeep_get_event_breakdown`. Omit `property_key` to discover keys. Event names alone cannot verify the tracker version.
- Check sampled dwell with `hitkeep_get_visible_time`. Use `hitkeep_get_excluded_crawlers` for 1–90 inclusive UTC dates. Separate pageview, event, Web Vitals and visible-time requests.
- Verify a fresh install with browser, server or Live evidence before calling it fixed.
