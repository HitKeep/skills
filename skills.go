// Package skills embeds the canonical HitKeep product analytics skills for
// HitKeep Ask AI, MCP prompts, and AgentSkills discovery endpoints.
package skills

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"time"
)

//go:embed skills/hitkeep-*/SKILL.md skills/hitkeep-*/references/procedure.md
var files embed.FS

var canonicalSkills = []string{
	"hitkeep-analytics",
	"hitkeep-traffic-diagnosis",
	"hitkeep-ai-visibility-analyst",
	"hitkeep-ecommerce-analyst",
	"hitkeep-tracking-verifier",
}

// Names returns the canonical product skill identities in stable order.
func Names() []string {
	return slices.Clone(canonicalSkills)
}

// Procedure is one transport-neutral analytics procedure shared with Ask AI and MCP prompts.
type Procedure struct {
	Name     string
	Title    string
	Markdown string
}

// AnalyticsProcedures returns each embedded transport-neutral procedure, titled by its heading.
func AnalyticsProcedures() []Procedure {
	return slices.Clone(procedures())
}

var procedures = sync.OnceValue(func() []Procedure {
	out := make([]Procedure, 0, len(canonicalSkills))
	for _, name := range canonicalSkills {
		data, err := PublicFile(name + "/references/procedure.md")
		if err != nil {
			continue
		}
		markdown := string(data)
		heading, _, _ := strings.Cut(markdown, "\n")
		out = append(out, Procedure{
			Name:     name,
			Title:    strings.TrimSpace(strings.TrimPrefix(heading, "#")),
			Markdown: markdown,
		})
	}
	return out
})

// EmbeddedAnalyticsProcedurePack returns the concatenated transport-neutral
// analytics procedures used to ground HitKeep Ask AI.
func EmbeddedAnalyticsProcedurePack() string {
	return procedurePack()
}

var procedurePack = sync.OnceValue(func() string {
	parts := make([]string, 0, len(canonicalSkills))
	for _, p := range procedures() {
		parts = append(parts, p.Markdown)
	}
	return strings.Join(parts, "\n\n---\n\n")
})

// PublicFile returns a canonical SKILL.md adapter or its references/procedure.md.
// Name must be "<skill>/SKILL.md" or "<skill>/references/procedure.md".
func PublicFile(name string) ([]byte, error) {
	skill, rel, ok := strings.Cut(name, "/")
	if !ok || !slices.Contains(canonicalSkills, skill) {
		return nil, fs.ErrNotExist
	}
	switch rel {
	case "SKILL.md", "references/procedure.md":
		return files.ReadFile("skills/" + name)
	default:
		return nil, fs.ErrNotExist
	}
}

// DiscoveryIndex describes the AgentSkills discovery v0.2 catalog.
type DiscoveryIndex struct {
	Schema string           `json:"$schema"`
	Skills []DiscoverySkill `json:"skills"`
}

// DiscoverySkill describes one archive-backed skill in DiscoveryIndex.
type DiscoverySkill struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Digest      string `json:"digest"`
}

// PublicArchive packages only SKILL.md and references/procedure.md deterministically.
func PublicArchive(name string) ([]byte, error) {
	if !slices.Contains(canonicalSkills, name) {
		return nil, fs.ErrNotExist
	}
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	for _, file := range []string{"SKILL.md", "references/procedure.md"} {
		content, err := PublicFile(name + "/" + file)
		if err != nil {
			return nil, err
		}
		header := &zip.FileHeader{
			Name:     file,
			Method:   zip.Store,
			Modified: time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC),
		}
		header.SetMode(0o644)
		writer, err := archive.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err = writer.Write(content); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

// PublicIndex derives descriptions and SHA-256 digests from the embedded skills.
func PublicIndex(base string) (DiscoveryIndex, error) {
	index, err := discoveryIndex()
	if err != nil {
		return DiscoveryIndex{}, err
	}
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	index.Skills = slices.Clone(index.Skills)
	for i := range index.Skills {
		index.Skills[i].URL = base + index.Skills[i].URL
	}
	return index, nil
}

// Archives and digests are identical across deployments. Keep the origin
// out of the cached entries so instances with different prefixes stay isolated.
var discoveryIndex = sync.OnceValues(func() (DiscoveryIndex, error) {
	index := DiscoveryIndex{
		Schema: "https://schemas.agentskills.io/discovery/0.2.0/schema.json",
		Skills: make([]DiscoverySkill, 0, len(canonicalSkills)),
	}
	for _, name := range canonicalSkills {
		adapter, err := PublicFile(name + "/SKILL.md")
		if err != nil {
			return index, err
		}
		metaName, desc, err := parseFrontmatter(string(adapter))
		if err != nil {
			return index, fmt.Errorf("skill %s: %w", name, err)
		}
		if metaName != name {
			return index, fmt.Errorf("skill %s has mismatched frontmatter name %q", name, metaName)
		}
		artifact, err := PublicArchive(name)
		if err != nil {
			return index, err
		}
		index.Skills = append(index.Skills, DiscoverySkill{
			Name:        name,
			Type:        "archive",
			Description: desc,
			URL:         "/skills/" + name + "/skill.zip",
			Digest:      fmt.Sprintf("sha256:%x", sha256.Sum256(artifact)),
		})
	}
	return index, nil
})

// parseFrontmatter extracts exact name and description keys from SKILL.md YAML frontmatter
// without external dependencies, rejecting unknown keys or unclosed blocks.
func parseFrontmatter(raw string) (name, description string, err error) {
	after, ok := strings.CutPrefix(raw, "---\n")
	if !ok {
		return "", "", fmt.Errorf("missing opening frontmatter delimiter")
	}
	block, _, ok := strings.Cut(after, "\n---")
	if !ok {
		return "", "", fmt.Errorf("missing closing frontmatter delimiter")
	}
	for line := range strings.SplitSeq(block, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			return "", "", fmt.Errorf("invalid frontmatter line %q", line)
		}
		val = unquoteYAML(strings.TrimSpace(val))
		switch strings.TrimSpace(key) {
		case "name":
			name = val
		case "description":
			description = val
		default:
			return "", "", fmt.Errorf("unsupported frontmatter key %q", key)
		}
	}
	if name == "" || description == "" {
		return "", "", fmt.Errorf("frontmatter requires name and description")
	}
	return name, description, nil
}

func unquoteYAML(s string) string {
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}
