package skills

import (
	"strings"
	"testing"
	"unicode"
)

// TestSkillTokenBudgets enforces progressive-disclosure size limits so the 5
// skills stay lean in Tier 1 (always-loaded metadata), Tier 2 (SKILL.md), and
// Tier 3 (embedded Ask AI procedures).
func TestSkillTokenBudgets(t *testing.T) {
	var tier1Bytes, tier2Bytes, tier3Bytes int
	for _, name := range canonicalSkills {
		adapter, err := PublicFile(name + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		proc, err := PublicFile(name + "/references/procedure.md")
		if err != nil {
			t.Fatal(err)
		}
		_, desc, err := parseFrontmatter(string(adapter))
		if err != nil {
			t.Fatal(err)
		}
		tier1Bytes += len(name) + len(desc)
		tier2Bytes += len(adapter)
		tier3Bytes += len(proc)
	}
	t.Logf("skill footprint: tier1=%dB (~%d tok), tier2=%dB (~%d tok), tier3=%dB (~%d tok)",
		tier1Bytes, tier1Bytes/4, tier2Bytes, tier2Bytes/4, tier3Bytes, tier3Bytes/4)
	if tier1Bytes > 2400 {
		t.Errorf("Tier 1 frontmatter too large: %dB (budget <= 2400B)", tier1Bytes)
	}
	if tier2Bytes > 7500 {
		t.Errorf("Tier 2 SKILL.md pack too large: %dB (budget <= 7500B)", tier2Bytes)
	}
	if tier3Bytes > 6500 {
		t.Errorf("Tier 3 procedure pack too large: %dB (budget <= 6500B)", tier3Bytes)
	}
}

// TestSkillTriggerRoutingEval measures lexical trigger precision across
// positive, specialist, and negative distractor prompts using Tier 1 metadata.
func TestSkillTriggerRoutingEval(t *testing.T) {
	descriptions := make(map[string]string, len(canonicalSkills))
	for _, name := range canonicalSkills {
		raw, err := PublicFile(name + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		_, desc, err := parseFrontmatter(string(raw))
		if err != nil {
			t.Fatal(err)
		}
		// Strip negative "Do not use..." / "Route to..." clauses before scoring positive trigger affinity.
		positive := desc
		for _, marker := range []string{"Do not use", "Route to"} {
			if before, _, ok := strings.Cut(positive, marker); ok {
				positive = before
			}
		}
		descriptions[name] = positive
	}

	cases := []struct {
		prompt string
		want   string // "" means out-of-scope distractor (must score below threshold)
	}{
		// hitkeep-traffic-diagnosis
		{"Which referrers explain our traffic shifts after deploys?", "hitkeep-traffic-diagnosis"},
		{"Why did HitKeep traffic and pageviews spike compared with last weekday?", "hitkeep-traffic-diagnosis"},
		{"Which pages and referrers drove the drop in sessions after our deploy?", "hitkeep-traffic-diagnosis"},
		{"Did bounce rate shift because of bot traffic or a source mix change?", "hitkeep-traffic-diagnosis"},
		{"Separate SEO versus referral explanations for our traffic drop.", "hitkeep-traffic-diagnosis"},

		// hitkeep-ecommerce-analyst
		{"Why are visitors dropping off in our checkout funnel and how long is step timing?", "hitkeep-ecommerce-analyst"},
		{"Break down our SaaS signup funnel by device, country, and entry_source.", "hitkeep-ecommerce-analyst"},
		{"Compare page dwell versus transition bottlenecks in our purchase funnel.", "hitkeep-ecommerce-analyst"},
		{"Analyze HitKeep revenue, orders, average order value, and UTM campaign ROI.", "hitkeep-ecommerce-analyst"},

		// hitkeep-ai-visibility-analyst
		{"Compare Google AI Overviews and AI Mode with our Search Console performance.", "hitkeep-ai-visibility-analyst"},
		{"Are the saved DataForSEO source citations for ChatGPT missing or zero?", "hitkeep-ai-visibility-analyst"},
		{"Which DataForSEO cited prompts have the most AI keyword search volume?", "hitkeep-ai-visibility-analyst"},
		{"How many GPTBot and ClaudeBot crawler fetches hit our docs vs ChatGPT referrals?", "hitkeep-ai-visibility-analyst"},
		{"Check AI visibility citation yield and fetch status failures for PerplexityBot.", "hitkeep-ai-visibility-analyst"},
		{"Compare AI discovery with organic Search Console traffic and AI-source funnel conversions.", "hitkeep-ai-visibility-analyst"},

		// hitkeep-tracking-verifier
		{"Verify a fresh pageview on our new HitKeep install.", "hitkeep-tracking-verifier"},
		{"Verify tracker version and stale proxy caches.", "hitkeep-tracking-verifier"},
		{"How many excluded crawler requests came from OAI-SearchBot?", "hitkeep-tracking-verifier"},
		{"Is HitKeep tracking installed and firing? We see missing pageviews and zero reports.", "hitkeep-tracking-verifier"},
		{"Verify automatic events like outbound clicks, downloads, and form submissions plus CSP and ad blockers.", "hitkeep-tracking-verifier"},
		{"Check why visible-time dwell gaps appear on our WordPress install with Do Not Track.", "hitkeep-tracking-verifier"},

		// hitkeep-analytics (general / multi-surface)
		{"When were my saved Opportunities measured?", "hitkeep-analytics"},
		{"Read the exact daily GA4 views in this imported history.", "hitkeep-analytics"},
		{"What are the Search Console landing outcomes by page?", "hitkeep-analytics"},
		{"Show saved segments for the reported site.", "hitkeep-analytics"},
		{"Give me a general HitKeep web analytics summary with entry journeys, goals, annotations, and QR campaigns.", "hitkeep-analytics"},
		{"How do I check HitKeep Opportunities, Web Vitals, and MCP setup?", "hitkeep-analytics"},

		{"How do I move a site with HitKeep migration and check exports?", "hitkeep-analytics"},
		{"Where are filtered exports and DuckDB downloads in HitKeep?", "hitkeep-analytics"},

		// Out-of-scope distractors (must NOT strongly trigger any analytics skill)
		{"Write a Python script to sort a CSV file by timestamp.", ""},
		{"Refactor my Kubernetes Terraform module for AWS EKS.", ""},
	}

	passed := 0
	for _, tc := range cases {
		bestName, bestScore := "", 0.0
		for name, desc := range descriptions {
			if score := tokenOverlap(tc.prompt, desc); score > bestScore {
				bestScore = score
				bestName = name
			}
		}
		got := ""
		if bestScore >= 0.12 {
			got = bestName
		}
		if got == tc.want {
			passed++
		} else {
			t.Errorf("prompt %q routed to %q (score=%.3f), want %q", tc.prompt, got, bestScore, tc.want)
		}
	}
	t.Logf("trigger routing eval: %d/%d passed", passed, len(cases))
}

func tokenOverlap(prompt, desc string) float64 {
	stop := map[string]bool{
		"the": true, "and": true, "for": true, "our": true, "with": true, "are": true,
		"this": true, "that": true, "use": true, "when": true, "how": true, "why": true,
		"did": true, "from": true, "into": true, "about": true, "hitkeep": true, "skill": true,
	}
	tokenize := func(s string) map[string]bool {
		out := map[string]bool{}
		for _, tok := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
		}) {
			if len(tok) < 3 || stop[tok] {
				continue
			}
			out[tok] = true
		}
		return out
	}
	pt := tokenize(prompt)
	dt := tokenize(desc)
	if len(pt) == 0 {
		return 0
	}
	matches := 0
	for tok := range pt {
		if dt[tok] {
			matches++
		}
	}
	return float64(matches) / float64(len(pt))
}
