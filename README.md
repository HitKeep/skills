# Official HitKeep Analytics Skills

Canonical repository for HitKeep's read-only product analytics skills, Claude Code & Codex marketplace packages, and zero-dependency Go embed module (`github.com/HitKeep/skills`).

## Included Skills

| Skill | Purpose |
| --- | --- |
| `hitkeep-analytics` | Broad analytics routing, entry journeys, goals, funnels, annotations, QR campaigns, and MCP setup. |
| `hitkeep-traffic-diagnosis` | Traffic spikes, drops, same-weekday comparisons, top-moving pages/sources, and engagement checks. |
| `hitkeep-ecommerce-analyst` | Revenue, orders, AOV, UTM ROI, and funnel step timing, dwell vs transition bottlenecks, and per-dimension breakdowns. |
| `hitkeep-ai-visibility-analyst` | AI crawler fetches, human AI referrals, citation yield, fetch failures, and `ai_source` funnel conversion quality. |
| `hitkeep-tracking-verifier` | Script/WordPress install verification, automatic events, visible-time dwell, blockers, CSP, and proxy diagnostics. |

Each skill splits cleanly into:
- `SKILL.md`: thin external MCP adapter with trigger frontmatter.
- `references/procedure.md`: transport-neutral reasoning procedure compiled directly into HitKeep Ask AI and MCP prompts via `github.com/HitKeep/skills`.
- `agents/openai.yaml`: Codex/OpenAI display metadata and default prompt.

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
go get github.com/HitKeep/skills@v1.0.1
```

## Connect an Assistant

Installing skills supplies workflows, not data access. Connect your assistant to HitKeep's read-only production MCP endpoint under **Integration → Assistants** (`/integration/assistants`) using resource-bound OAuth (`sites:read analytics:read` plus consented sites) or a scoped API-client bearer token. See the [HitKeep MCP guide](https://hitkeep.com/guides/integrations/mcp/).

## Validate Locally

```bash
go test -race -v ./...
```
