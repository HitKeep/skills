---
name: hitkeep-tracking-verifier
description: 'Use this skill whenever the user asks whether HitKeep tracking is installed, firing, or broken—including zero or missing pageviews, custom or automatic events (outbound clicks, downloads, form submissions), visible-time dwell gaps, WordPress or tracking-snippet installs, ad blockers, consent, CSP, Do Not Track, hostname mismatches, or trusted-proxy issues.'
---

# HitKeep Tracking Verifier

Read [procedure.md](references/procedure.md) and follow it as the canonical verification procedure.

## External-agent adapter

- Use production HitKeep MCP (`hitkeep_get_site_overview`, `hitkeep_get_event_names`, `hitkeep_get_event_breakdown`, `hitkeep_get_entry_journeys`, and official HitKeep docs) for aggregate evidence and setup reference.
- Pair aggregate checks with dashboard setup status, Live visitors, or browser/server network proof when confirming a fresh install; aggregate counts alone cannot prove raw browser requests.
- Never call tracking fixed until an expected hit or event appears on an authorized surface.
