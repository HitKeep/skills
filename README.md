# HitKeep analytics skills

Use these [read-only skills](https://hitkeep.com/guides/integrations/hitkeep-agent-skills/) with Claude Code, Codex and other compatible assistants. The repository also provides the Go module used by HitKeep’s Ask AI.

## Included Skills

| Skill | Purpose |
| --- | --- |
| `hitkeep-analytics` | Saved segments, imported GA4 views, Search Console landing outcomes, goals, entry journeys, saved Opportunities, export guidance, site migration and setup. |
| `hitkeep-traffic-diagnosis` | Traffic spikes, drops, same-weekday comparisons, top-moving pages/sources, and engagement checks. |
| `hitkeep-ecommerce-analyst` | Revenue, orders, AOV, UTM ROI, and funnel step timing, dwell vs transition bottlenecks, and per-dimension breakdowns. |
| `hitkeep-ai-visibility-analyst` | Google AI search performance, saved DataForSEO citations, prompts and keyword volumes, crawler activity and referral conversions. |
| `hitkeep-tracking-verifier` | Reported tracker version, automatic events, visible-time coverage, crawler exclusions and proxy diagnostics. |

Each skill includes an external MCP adapter in `SKILL.md`, a shared interpretation guide in `references/procedure.md` and display metadata in `agents/openai.yaml`. HitKeep embeds only the guides in Ask AI and MCP prompts.

## Get started

### Claude Code Marketplace

```text
/plugin marketplace add HitKeep/skills
/plugin install hitkeep-analytics@hitkeep
```

### Skills CLI (Claude Code, Codex, Cursor, etc.)

```bash
npx skills add HitKeep/skills
```

### Go (HitKeep server / Ask AI embedding)

```bash
go get github.com/HitKeep/skills@v1.3.1
```

## Connect an Assistant

Installing a skill grants no data access. Connect your assistant to HitKeep's read-only production MCP endpoint under **Integration → Assistants** (`/integration/assistants`) using resource-bound OAuth (`sites:read analytics:read` plus consented sites) or a scoped API-client bearer token. See the [HitKeep MCP guide](https://hitkeep.com/guides/integrations/mcp/).

Check which tools your connected server exposes. Report unavailable evidence and use only the tools listed by this connection. Use an API client with site import management permission for GA4 history. The analytics OAuth grant alone cannot read imported GA4 views.

## Discover skills over MCP

Check `server/discover` for `io.modelcontextprotocol/skills`. On compatible servers, `skills/list` returns all five manifests. Pass a full URI such as `skill://hitkeep-analytics/SKILL.md` to `skills/get` for one manifest. Read the listed files with `resources/read` as needed and verify their byte counts and SHA-256 digests before loading them. Reading a resource grants no permissions. Clients without the extension can use the existing prompts.

## What dates and counts can I trust?

- **I saved an Opportunity today. Is the count from today?** Saving changes its workflow status. For `observed` use the check’s date range. With `no_signal`, the check found no new signal. With `incomplete`, it lacked full evidence. In both cases, date the earlier count from `last_observed` when present. If the report omits the observation or its measurement dates, say the date is unknown. Reading saved findings does not refresh them.
- **Do two visible-time samples cover all ten views?** They cover 20% of that path’s tracked views. A missing median means the time is unknown. Before comparing with entry journeys, match the site, filters and both dates. Older reports may omit the site or dates. Flag that gap and withhold the comparison.

## Reading AI visibility

- Search Console combines AI Overviews and AI Mode in its Google AI report. Compare it separately with overall Web performance. The traffic overlay uses matching Pacific dates and all-site activity. Landing outcomes cover all sources.
- DataForSEO snapshots come from prior, manually confirmed checks. Reading them makes no provider call and incurs no charge. Compare the same platform, location and language across capture times. The Google platform here covers AI Overviews. A check with no matching row has unknown metrics.
- When available, cited prompts pair sampled questions with source URLs. Keyword volume estimates apply to a market across platforms. Compare the same keyword and market month by month.
- Crawler requests, AI referral sessions and source mentions measure different things. A later referral to a fetched page cannot identify a particular answer or citation.

## Contributing

We welcome [AI-assisted contributions](https://github.com/HitKeep/.github/blob/main/CONTRIBUTING.md). Keep skill guidance consistent with the tools a connected HitKeep instance exposes. Use synthetic examples and run the package tests.

```bash
go test -race -v ./...
```
