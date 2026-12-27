---
name: hitkeep-tracking-verifier
description: 'Use for HitKeep tracking verification, installed or firing scripts, tracker version, stale proxy caches, fresh pageview tests, missing pageviews, automatic events, outbound clicks, downloads, form submissions, visible-time dwell gaps, excluded crawlers like OAI-SearchBot, WordPress, blockers, CSP or Do Not Track.'
---

# HitKeep Tracking Verifier

Read [procedure.md](references/procedure.md). Use production HitKeep MCP for read-only reports and official setup docs. Repository edits need separate permission. Leave goals and deployment to the user. Never request secrets.

- Check the public URL and proxy for Compose or NixOS. Keep Compose secrets private and NixOS secrets outside the store. For a Cloudflare Worker check the proxy prefix and existing script. Even setup with `--dry-run` creates a token. Avoid duplicate trackers.
- Call `hitkeep_get_tracking_status` with only `site_id` before and after. Site-wide `last_hit_at` can lag. Ask the user to confirm path and time in Live.
- Get `event_name` from `hitkeep_get_event_names`. Call `hitkeep_get_event_breakdown` without `property_key` to discover keys, including imports. Pass a returned key for native sessions per value (request up to 20). Use site and dates without segment filters.
- Check sampled dwell with `hitkeep_get_visible_time`. Use `hitkeep_get_excluded_crawlers` for 1–90 inclusive UTC dates. Separate pageview, event, Web Vitals and visible-time requests.
