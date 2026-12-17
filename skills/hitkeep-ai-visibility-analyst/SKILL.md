---
name: hitkeep-ai-visibility-analyst
description: 'Use for HitKeep AI visibility, Google Search Console AI Overviews or AI Mode, DataForSEO source citations, cited prompts and AI keyword search volume, AI crawler fetches (GPTBot, ClaudeBot, PerplexityBot), fetch failures, ChatGPT or Perplexity referrals, citation yield, AI-source funnel conversions and AI discovery versus organic search traffic.'
---

# HitKeep AI Visibility Analyst

Read [procedure.md](references/procedure.md). Use only available production HitKeep MCP reports. Flag missing signals.

- Use `hitkeep_get_ai_activity` for requests and referrals, `hitkeep_get_ai_visibility` with `include_correlation` for path patterns, or `hitkeep_get_funnel_stats` with `ai_source` breakdown for conversions.
- Use `hitkeep_get_search_console_performance` with `scope` set to `overall` or `generativeAi` for 1–90 inclusive Pacific dates. Reuse the dates and `mapping_revision` in `hitkeep_get_search_console_context` for site trends ending at least three days ago. Check mapping with `hitkeep_get_search_console_status`. Never infer Google AI coverage from legacy `hitkeep_get_search_console`.
- For `hitkeep_get_dataforseo_citations`, use RFC3339 capture times over at most 90 days, inclusive `from` and exclusive `to`. Match `platform` (`google` or `chat_gpt`), `location_code` and `language_code`. Check `truncated` for snapshots. If present, `prompts` lists sampled questions and cited URLs. The `platform` filter applies to prompts and snapshots. Compare `keyword_volumes` by market and month across platforms. Never request keys or start paid checks.
