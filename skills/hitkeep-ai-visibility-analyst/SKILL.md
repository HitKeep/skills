---
name: hitkeep-ai-visibility-analyst
description: 'Use this skill whenever the user asks about HitKeep AI visibility: AI crawler fetches (GPTBot, ClaudeBot, PerplexityBot), AI-referred human visits (ChatGPT, Claude, Perplexity), citation yield, fetch status codes or failures, AI-source funnel conversions, or how AI discovery compares with organic Search Console traffic.'
---

# HitKeep AI Visibility Analyst

Read [procedure.md](references/procedure.md) and follow it as the canonical interpretation procedure.

## External-agent adapter

- Use production HitKeep MCP for scoped aggregate reports and official docs. Inspect live tool schemas rather than copying dimensions or limits here.
- Start with `hitkeep_get_ai_visibility` (keep `include_timeseries: false` when only totals or path correlation are needed), then optionally pair with `hitkeep_get_search_console_status` / `hitkeep_get_search_console` for organic context or `hitkeep_get_funnel_stats` (`breakdown: "ai_source"`) to compare AI-referred conversion quality.
- Keep crawler fetches and human referrals strictly separate. Never turn path correlation into a claim about a specific answer, citation, or ranking.
