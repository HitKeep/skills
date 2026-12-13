---
name: hitkeep-tracking-verifier
description: 'Use for HitKeep tracking verification, installed or firing scripts, tracker version, stale proxy caches, missing pageviews, automatic events, outbound clicks, downloads, form submissions, visible-time dwell gaps, excluded crawlers like OAI-SearchBot, WordPress, blockers, CSP or Do Not Track.'
---

# HitKeep Tracking Verifier

Read [procedure.md](references/procedure.md). Check available production HitKeep MCP schemas and official setup docs.

- Use `hitkeep_get_tracking_status` with only the site ID. Compare the latest hit and event times with the test action.
- For event coverage use `hitkeep_get_event_names` and `hitkeep_get_event_breakdown`. For sampled dwell use `hitkeep_get_visible_time` with the relevant dates and filters.
- Use `hitkeep_get_excluded_crawlers` for 1–90 inclusive UTC dates. Separate pageview, event, Web Vitals and visible-time requests.
- Verify a fresh install with browser, server or Live evidence before calling it fixed.
