---
name: hitkeep-ai-visibility-analyst
description: 'Use for HitKeep AI visibility, Google Search Console AI Overviews or AI Mode, DataForSEO source citations, AI crawler fetches (GPTBot, ClaudeBot, PerplexityBot), fetch failures, ChatGPT or Perplexity referrals, citation yield, AI-source funnel conversions and AI discovery versus organic search traffic.'
---

# HitKeep AI Visibility Analyst

Read [procedure.md](references/procedure.md). Check production HitKeep MCP schemas for authorized reports. Choose only the relevant read.

- Use `hitkeep_get_ai_activity` for requests and referrals, `hitkeep_get_ai_visibility` with `include_correlation` for path patterns, or `hitkeep_get_funnel_stats` with `ai_source` breakdown for conversion.
- Use `hitkeep_get_search_console_performance` with `scope` set to `overall` or `generativeAi` and 1–90 inclusive Pacific dates. Pass the same dates and `mapping_revision` to `hitkeep_get_search_console_context` for site-wide trends ending at least three days ago. Use `hitkeep_get_search_console_status` to check mapping and legacy `hitkeep_get_search_console` sync. Only the performance report provides Google AI coverage.
- Read `hitkeep_get_dataforseo_citations` using RFC3339 capture times, inclusive `from` and exclusive `to`, up to 90 days. Match `platform` (`google` or `chat_gpt`), `location_code` and `language_code`. Check `truncated`. Never request a key or initiate paid checks.
