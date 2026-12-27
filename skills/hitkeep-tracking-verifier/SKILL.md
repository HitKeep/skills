---
name: hitkeep-tracking-verifier
description: 'Use for HitKeep tracking verification, installed or firing scripts, tracker version, stale proxy caches, fresh pageview tests, missing pageviews, automatic events, outbound clicks, downloads, form submissions, visible-time dwell gaps, excluded crawlers like OAI-SearchBot, WordPress, blockers, CSP or Do Not Track.'
---

# HitKeep Tracking Verifier

Read [procedure.md](references/procedure.md). Use production HitKeep MCP for read-only reports and official docs. Edits need separate permission. Leave goals and deployment to users. Never request secrets.

- Check public URL and proxy. Keep Compose secrets private and NixOS secrets outside the store. Check Cloudflare Worker prefixes and duplicate scripts. Setup creates a token even with `--dry-run`.
- Call `hitkeep_get_tracking_status` with only `site_id` before and after. Site-wide `last_hit_at` can lag. Ask the user to confirm path and time in Live.
- Get `event_name` via `hitkeep_get_event_names`. Use `hitkeep_get_event_breakdown` without `property_key` for keys including imports. Pass one for native sessions per value (up to 20). Use site and dates without segments.
- Check `site_id`, `from` and `to` on `hitkeep_get_visible_time`. Flag missing scope. Compare `measured_views` / `tracked_views` per path. Use `hitkeep_get_excluded_crawlers` for 1–90 inclusive UTC dates. Separate pageview, event, Web Vitals and visible-time requests.
