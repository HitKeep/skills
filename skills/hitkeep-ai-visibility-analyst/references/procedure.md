# AI visibility procedure

1. Clarify the target: crawler fetch access, human AI-referred visits, fetch-to-visit correlation, HTTP fetch failures, downstream conversion quality, or organic-search context.
2. Query AI visibility with supported dimensions only. Add site overview, Search Console (check sync status first), or `ai_source` funnel/entry-journey context only when materially relevant.
3. Keep server-side crawler fetches strictly separate from human AI-referred visits. A fetched path later getting AI-referred traffic is directional correlation, never proof that the same assistant cited or caused the visit.
4. Separate assistant families from bot names, treat citation yield directionally at small samples, and check HTTP status codes, robots/access rules, and resource types before blaming content quality.
5. Never claim answer placement, ranking, or source attribution unsupported by aggregates.

Report: **Finding**, **Fetch-vs-referral evidence**, **Search/conversion context**, **Next action**, **Caveats**.
