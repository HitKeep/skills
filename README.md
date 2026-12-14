# Official HitKeep Analytics Skills

Canonical repository for HitKeep's read-only product analytics skills, Claude Code & Codex marketplace packages, and zero-dependency Go embed module (`github.com/HitKeep/skills`).

## Included Skills

| Skill | Purpose |
| --- | --- |
| `hitkeep-analytics` | Saved segments, imported GA4 views, Search Console landing outcomes, goals, entry journeys, export guidance, site migration and setup. |
| `hitkeep-traffic-diagnosis` | Traffic spikes, drops, same-weekday comparisons, top-moving pages/sources, and engagement checks. |
| `hitkeep-ecommerce-analyst` | Revenue, orders, AOV, UTM ROI, and funnel step timing, dwell vs transition bottlenecks, and per-dimension breakdowns. |
| `hitkeep-ai-visibility-analyst` | Google AI search performance, saved DataForSEO source citations, crawler activity and referral conversions. |
| `hitkeep-tracking-verifier` | Reported tracker version, automatic events, visible-time coverage, crawler exclusions and proxy diagnostics. |

Each skill includes an external MCP adapter in `SKILL.md`, a shared interpretation guide in `references/procedure.md` and display metadata in `agents/openai.yaml`. HitKeep embeds only the guides in Ask AI and MCP prompts.

## Install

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
go get github.com/HitKeep/skills@v1.2.0
```

## Connect an Assistant

Installing a skill grants no data access. Connect your assistant to HitKeep's read-only production MCP endpoint under **Integration → Assistants** (`/integration/assistants`) using resource-bound OAuth (`sites:read analytics:read` plus consented sites) or a scoped API-client bearer token. See the [HitKeep MCP guide](https://hitkeep.com/guides/integrations/mcp/).

Check which tools your connected server exposes. Report unavailable evidence and use only the tools listed by this connection. Use an API client with site import management permission for GA4 history. The analytics OAuth grant alone cannot read imported GA4 views.

## Discover skills over MCP

Check `server/discover` for `io.modelcontextprotocol/skills`. On compatible servers, `skills/list` returns all five manifests. Pass a full URI such as `skill://hitkeep-analytics/SKILL.md` to `skills/get` for one manifest. Read the listed files with `resources/read` as needed and verify their byte counts and SHA-256 digests before loading them. Reading a resource grants no permissions. Clients without the extension can use the existing prompts.

## Reading AI visibility

- Search Console combines AI Overviews and AI Mode in its Google AI report. Compare it separately with overall Web performance. The traffic overlay uses matching Pacific dates and all-site activity. Landing outcomes cover all sources.
- DataForSEO snapshots come from prior, manually confirmed checks. Reading them makes no provider call and incurs no charge. Compare the same platform, location and language across capture times. The Google platform here covers AI Overviews. A check with no matching row has unknown metrics.
- Crawler requests, AI referral sessions and source mentions measure different things. A later referral to a fetched page cannot identify a particular answer or citation.

## Validate Locally

```bash
go test -race -v ./...
```
