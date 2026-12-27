package skills

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAnalyticsProceduresAreTransportNeutral(t *testing.T) {
	procedures := AnalyticsProcedures()
	if len(procedures) != len(canonicalSkills) {
		t.Fatalf("got %d procedures, want %d", len(procedures), len(canonicalSkills))
	}
	forbidden := []string{"MCP", "hitkeep_get_", "hitkeep_list_", "API client token", "./hk", "hk_doctor", "TranslocoPipe", "demo@example.com", "demo1234"}
	for _, p := range procedures {
		if p.Title == "" || strings.TrimSpace(p.Markdown) == "" {
			t.Errorf("%s has empty title or body", p.Name)
		}
		for _, term := range forbidden {
			if strings.Contains(p.Markdown, term) {
				t.Errorf("%s transport-neutral procedure contains forbidden term %q", p.Name, term)
			}
		}
	}
	pack := EmbeddedAnalyticsProcedurePack()
	for _, name := range []string{"General analytics procedure", "Traffic diagnosis procedure", "Ecommerce and funnel conversion procedure", "AI visibility procedure", "Tracking verification procedure"} {
		if !strings.Contains(pack, name) {
			t.Errorf("procedure pack missing %q", name)
		}
	}
}

func TestSkillContractsAndOpenAIMetadata(t *testing.T) {
	entries, err := os.ReadDir("skills")
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	want := slices.Clone(canonicalSkills)
	slices.Sort(dirs)
	slices.Sort(want)
	if !slices.Equal(dirs, want) {
		t.Fatalf("skill directories = %v, want %v", dirs, want)
	}

	for _, name := range canonicalSkills {
		raw, err := PublicFile(name + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		metaName, desc, err := parseFrontmatter(string(raw))
		if err != nil {
			t.Fatalf("%s frontmatter: %v", name, err)
		}
		if metaName != name {
			t.Errorf("%s metadata name = %q", name, metaName)
		}
		if len(desc) < 80 || len(desc) > 500 {
			t.Errorf("%s description length = %d (want 80..500)", name, len(desc))
		}
		body := string(raw)
		for _, req := range []string{"references/procedure.md", "production HitKeep MCP"} {
			if !strings.Contains(body, req) {
				t.Errorf("%s SKILL.md missing %q", name, req)
			}
		}

		openAI, err := os.ReadFile(filepath.Join("skills", name, "agents", "openai.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		short := yamlQuoted(string(openAI), "short_description")
		if len(short) < 25 || len(short) > 64 {
			t.Errorf("%s short_description length = %d (%q)", name, len(short), short)
		}
		prompt := yamlQuoted(string(openAI), "default_prompt")
		if !strings.Contains(prompt, "$"+name) {
			t.Errorf("%s default_prompt missing $%s: %q", name, name, prompt)
		}
	}
}

func TestSharedReportAdapters(t *testing.T) {
	tools := map[string][]string{
		"hitkeep-analytics":             {"list_saved_segments", "get_ga4_views", "get_search_console_landings", "get_opportunities"},
		"hitkeep-ai-visibility-analyst": {"get_ai_activity", "get_dataforseo_citations", "get_search_console_performance", "get_search_console_context"},
		"hitkeep-traffic-diagnosis":     {"get_site_overview", "get_breakdown", "get_search_console_performance", "get_search_console_landings", "get_entry_journeys", "get_visible_time"},
		"hitkeep-tracking-verifier":     {"get_tracking_status", "get_excluded_crawlers", "get_visible_time", "get_event_names", "get_event_breakdown"},
		"hitkeep-ecommerce-analyst":     {"get_ecommerce", "get_site_overview", "get_funnel_stats", "get_entry_journeys", "get_event_breakdown"},
	}
	for name, reads := range tools {
		adapter, err := PublicFile(name + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		for _, read := range reads {
			if !bytes.Contains(adapter, []byte("`hitkeep_"+read+"`")) {
				t.Errorf("%s missing hitkeep_%s", name, read)
			}
		}
	}
}

func TestCallersCannotChangeEmbeddedSkills(t *testing.T) {
	procs := AnalyticsProcedures()
	procs[0].Markdown = "changed"
	if AnalyticsProcedures()[0].Markdown == "changed" {
		t.Fatal("procedure mutation leaked between callers")
	}
	index, err := PublicIndex("https://first.example/")
	if err != nil {
		t.Fatal(err)
	}
	index.Skills[0].URL = "changed"
	other, err := PublicIndex("https://second.example/prefix/")
	if err != nil || !strings.HasPrefix(other.Skills[0].URL, "https://second.example/prefix/skills/") {
		t.Fatalf("skill URL leaked between instances: %v", err)
	}
}

func TestPublicArchiveAndIndexDeterminism(t *testing.T) {
	idx, err := PublicIndex("https://analytics.example.com/")
	if err != nil {
		t.Fatal(err)
	}
	if idx.Schema != "https://schemas.agentskills.io/discovery/0.2.0/schema.json" {
		t.Fatalf("unexpected schema %q", idx.Schema)
	}
	if len(idx.Skills) != len(canonicalSkills) {
		t.Fatalf("got %d skills, want %d", len(idx.Skills), len(canonicalSkills))
	}
	for _, s := range idx.Skills {
		a1, err := PublicArchive(s.Name)
		if err != nil {
			t.Fatal(err)
		}
		a2, err := PublicArchive(s.Name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a1, a2) {
			t.Fatalf("%s archive is not deterministic", s.Name)
		}
		if wantDigest := fmt.Sprintf("sha256:%x", sha256.Sum256(a1)); s.Digest != wantDigest {
			t.Fatalf("%s digest = %s, want %s", s.Name, s.Digest, wantDigest)
		}
		if wantURL := "https://analytics.example.com/skills/" + s.Name + "/skill.zip"; s.URL != wantURL {
			t.Fatalf("%s URL = %s, want %s", s.Name, s.URL, wantURL)
		}
		zr, err := zip.NewReader(bytes.NewReader(a1), int64(len(a1)))
		if err != nil {
			t.Fatal(err)
		}
		if len(zr.File) != 2 || zr.File[0].Name != "SKILL.md" || zr.File[1].Name != "references/procedure.md" {
			t.Fatalf("%s unexpected zip entries: %v", s.Name, zr.File)
		}
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			got, _ := io.ReadAll(rc)
			rc.Close()
			want, _ := PublicFile(s.Name + "/" + f.Name)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s/%s archive content differs from canonical file", s.Name, f.Name)
			}
		}
	}
	if _, err := PublicFile("hitkeep-analytics/agents/openai.yaml"); err == nil {
		t.Fatal("PublicFile exposed non-public file")
	}
	if _, err := PublicFile("../go.mod"); err == nil {
		t.Fatal("PublicFile allowed traversal")
	}
}

func TestMarketplaceAndPluginManifests(t *testing.T) {
	readJSON := func(path string) map[string]any {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("%s invalid json: %v", path, err)
		}
		return out
	}

	claudeMarket := readJSON(".claude-plugin/marketplace.json")
	if claudeMarket["name"] != "hitkeep" {
		t.Fatalf("unexpected claude marketplace name: %v", claudeMarket["name"])
	}
	claudePlugin := readJSON(".claude-plugin/plugin.json")
	if claudePlugin["name"] != "hitkeep-analytics" || claudePlugin["skills"] != "./skills/" || claudePlugin["license"] != "MIT" {
		t.Fatalf("unexpected claude plugin manifest: %v", claudePlugin)
	}
	openAIMarket := readJSON(".agents/plugins/marketplace.json")
	if openAIMarket["name"] != "hitkeep" {
		t.Fatalf("unexpected agents marketplace name: %v", openAIMarket["name"])
	}
	openAIPlugin := readJSON("plugin.json")
	if openAIPlugin["name"] != "hitkeep-analytics" || openAIPlugin["$schema"] != "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json" {
		t.Fatalf("unexpected portable plugin manifest: %v", openAIPlugin)
	}
}

func yamlQuoted(raw, key string) string {
	prefix := "  " + key + ": \""
	for line := range strings.SplitSeq(raw, "\n") {
		if after, ok := strings.CutPrefix(line, prefix); ok {
			return strings.TrimSuffix(after, "\"")
		}
	}
	return ""
}
