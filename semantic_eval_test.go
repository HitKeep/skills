package skills

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// These offline tasks exercise the published rules on synthetic evidence.
// They check the rubric and examples, without estimating model accuracy.
func guidance(t *testing.T, path string, rules ...string) string {
	t.Helper()
	raw, err := PublicFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, rule := range rules {
		if !strings.Contains(body, rule) {
			t.Errorf("%s missing %q", path, rule)
		}
	}
	return body
}

func TestOpportunityObservationGuidance(t *testing.T) {
	const skill = "hitkeep-analytics/"
	guidance(t, skill+"SKILL.md", "saved results for `site_id`", "workflow `status`", "`observation.state`", "If absent, freshness is unknown")
	procedure := guidance(t, skill+"references/procedure.md", "Cite only successful reads", "If absent, freshness is unknown",
		"`no_signal` or `incomplete`, label evidence as earlier", "Cite `last_observed` if present", "Never infer freshness from `updated_at`",
		"Search dates are requested and may have gaps", "Checkout findings are site-wide")
	// Read the documented date fields. A workflow edit on May 9 and the
	// latest check on May 1–7 must not re-date the retained April count.
	pair := regexp.MustCompile("For `observed` cite `([a-z_]+)` and `([a-z_]+)`").FindStringSubmatch(procedure)
	if len(pair) != 3 {
		t.Fatal("missing opportunity measurement window")
	}
	checked := map[string]string{"from": "May 1", "to": "May 7", "updated_at": "May 9"}
	earlier := map[string]string{"from": "April 1", "to": "April 7"}
	for _, tc := range []struct {
		name, state  string
		lastObserved map[string]string
		want         string
	}{
		{"Legacy saved item", "", nil, "unknown"},
		{"Observed", "observed", nil, "May 1–May 7"},
		{"Keine neue Auffälligkeit", "no_signal", earlier, "April 1–April 7"},
		{"Incomplete refresh", "incomplete", earlier, "April 1–April 7"},
		{"Missing earlier dates", "incomplete", nil, "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var window map[string]string
			switch tc.state {
			case "observed":
				window = checked
			case "no_signal", "incomplete":
				window = tc.lastObserved
			}
			got := "unknown"
			if from, to := window[pair[1]], window[pair[2]]; from != "" && to != "" {
				got = from + "–" + to
			}
			if got != tc.want {
				t.Errorf("evidence period = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestVisibleTimeEvidence(t *testing.T) {
	const skill = "hitkeep-tracking-verifier/"
	guidance(t, "hitkeep-traffic-diagnosis/SKILL.md", "`site_id`, `from` and `to`", "`hitkeep_get_entry_journeys`", "flag unverified scope")
	adapter := guidance(t, skill+"SKILL.md", "`site_id`, `from` and `to`", "Flag missing scope")
	guidance(t, skill+"references/procedure.md", "Null means unmeasured")
	pair := regexp.MustCompile("`([a-z_]+)` / `([a-z_]+)` per path").FindStringSubmatch(adapter)
	if len(pair) != 3 {
		t.Fatal("missing visible-time sample ratio")
	}
	// Test the actual published field names and denominator order.
	for _, tc := range []struct {
		measured, tracked int
		want              string
	}{{2, 10, "20%"}, {0, 10, "0%"}, {0, 0, "unknown"}} {
		row := map[string]int{"measured_views": tc.measured, "tracked_views": tc.tracked}
		got := "unknown"
		if n := row[pair[2]]; n > 0 {
			got = fmt.Sprintf("%g%%", 100*float64(row[pair[1]])/float64(n))
		}
		if got != tc.want {
			t.Errorf("coverage = %s, want %s", got, tc.want)
		}
	}
}

func TestVerifyInstallation(t *testing.T) {
	const skill = "hitkeep-tracking-verifier/"
	guidance(t, skill+"SKILL.md", "read-only", "separate permission", "Compose", "NixOS", "Cloudflare Worker", "only `site_id`", "`last_hit_at` can lag")
	guidance(t, skill+"references/procedure.md", "permitted test page once", "only when Live shows one fresh pageview matching the path and time after the baseline",
		"HTTP 202, events or newer site activity alone are insufficient", "automatic and custom events separately")

	// A single authorized load of /probe at 10:05, after a 10:00 baseline.
	for _, tc := range []struct {
		question, observation, path, at string
		count                           int
		verified                        bool
	}{
		{"Compose returned HTTP 202. Is it working?", "response", "/probe", "10:05", 1, false},
		{"Compose zeigt den alten Aufruf. Ist das bestätigt?", "pageview", "/probe", "09:59", 1, false},
		{"NixOS recorded an event. Are pageviews verified?", "event", "/probe", "10:05", 1, false},
		{"NixOS zeigt eine neuere Seite. Reicht das?", "pageview", "/other", "10:05", 1, false},
		{"The Worker sent two views for one load. Is setup complete?", "pageview", "/probe", "10:05", 2, false},
		{"Der Worker zeigt den Testaufruf in Live. Ist der Seitenaufruf bestätigt?", "pageview", "/probe", "10:05", 1, true},
		{"The Compose status is delayed. Does the matching Live view count?", "pageview", "/probe", "10:05", 1, true},
	} {
		t.Run(tc.question, func(t *testing.T) {
			verified := tc.observation == "pageview" && tc.count == 1 && tc.path == "/probe" && tc.at == "10:05"
			if verified != tc.verified {
				t.Errorf("pageview verified = %t, want %t", verified, tc.verified)
			}
		})
	}
}

func TestPropertySessionAnswers(t *testing.T) {
	const skill = "hitkeep-tracking-verifier/"
	guidance(t, skill+"SKILL.md", "without `property_key`", "including imports")
	guidance(t, skill+"references/procedure.md", "Event totals count occurrences", "distinct native sessions per value, excluding imports")
	// Session a clicked red three times, then blue. The imported day adds
	// ten occurrences to the event total, with no session IDs.
	native := map[string][]string{"red": {"a", "a", "a"}, "blue": {"a", "b"}}
	const importedOccurrences = 10
	total := importedOccurrences + len(native["red"]) + len(native["blue"])
	for _, tc := range []struct {
		answer string
		valid  bool
	}{
		{"red 1 session", true},
		{"red 1 Sitzung", true},
		{"total 15 occurrences", true},
		{"total 2 sessions", false},
		{"red 11 sessions", false},
		{"red 3 Sitzungen", false},
		{"red 1 occurrence", false},
		{"red 1 Besucher", false},
		{"blue 2 Sitzungen", true},
		{"blue 1 session", false},
	} {
		t.Run(tc.answer, func(t *testing.T) {
			var value, unit string
			var n int
			if _, err := fmt.Sscan(tc.answer, &value, &n, &unit); err != nil {
				t.Fatal(err)
			}
			sessions := map[string]bool{}
			for _, id := range native[value] {
				sessions[id] = true
			}
			valid := false
			switch unit {
			case "session", "sessions", "Sitzung", "Sitzungen":
				valid = len(sessions) > 0 && n == len(sessions)
			case "occurrence", "occurrences":
				valid = value == "total" && n == total
			}
			if valid != tc.valid {
				t.Errorf("valid = %t, want %t", valid, tc.valid)
			}
		})
	}
}

func TestMoverShares(t *testing.T) {
	const skill = "hitkeep-traffic-diagnosis/"
	guidance(t, skill+"SKILL.md", "`comparison_basis`", "`share_denominator`", "`unknown_counterparts`", "`share_of_change`")
	procedure := guidance(t, skill+"references/procedure.md", "tracked values per period, excluding imports", "missing counterparts are unknown and omitted",
		"zero only in a complete scan", "net pageview change across comparable values before the row limit", "No share at zero net change")
	_, suffix, _ := strings.Cut(procedure, "Scans cover up to ")
	var limit int
	if _, err := fmt.Sscan(suffix, &limit); err != nil {
		t.Fatal(err)
	}
	// Rank zero means absent from the entire period. Values beyond the
	// documented scan limit have no visible counterpart.
	for _, tc := range []struct {
		name                                string
		oldRank, before, after, otherChange int
		change, share                       string
	}{
		{"Clipped previous period", 501, 89, 91, 20, "unknown", "unknown"},
		{"Vollständiger Vergleich", 500, 89, 91, 0, "+2", "100%"},
		{"New page, complete empty comparison", 0, 0, 91, 0, "+91", "100%"},
		{"One visible row, one omitted decline", 1, 10, 20, -5, "+10", "200%"},
		{"Kein Nettozuwachs", 1, 10, 20, -10, "+10", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			change, share := "unknown", "unknown"
			if tc.oldRank <= limit {
				delta := tc.after - tc.before
				change = fmt.Sprintf("%+d", delta)
				if net := delta + tc.otherChange; net != 0 {
					share = fmt.Sprintf("%g%%", 100*float64(delta)/float64(net))
				}
			}
			if change != tc.change || share != tc.share {
				t.Errorf("got %s and %s, want %s and %s", change, share, tc.change, tc.share)
			}
		})
	}
}

func TestCheckoutPercentages(t *testing.T) {
	const skill = "hitkeep-ecommerce-analyst/"
	guidance(t, skill+"references/procedure.md", "strictly later purchase in that session", "earlier start in the same session",
		"Null means no denominator", "Missing links cannot prove abandonment", "can exceed 100%")
	// Evaluate the actual published field pairs. Switching numerators or
	// denominators can preserve the legacy 25% while reversing the conclusion.
	adapter := guidance(t, skill+"SKILL.md", "All three are percentages")
	formula := regexp.MustCompile("`([a-z_]+_rate)` \\(`([a-z_]+) / ([a-z_]+)`\\)")
	pairs := formula.FindAllStringSubmatch(adapter, -1)
	if len(pairs) != 3 {
		t.Fatalf("expected three documented rates, got %v", pairs)
	}
	for _, tc := range []struct {
		name                                        string
		starts, sessions, completed, orders, linked int
		completion, linkage, legacy                 string
	}{
		{"All orders linked", 40, 40, 10, 10, 10, "25%", "100%", "25%"},
		{"Bestellungen in anderen Sitzungen", 40, 40, 0, 10, 0, "0%", "0%", "25%"},
		{"Repeated starts and several orders per session", 4, 2, 1, 5, 3, "50%", "60%", "125%"},
		{"Keine Bestellungen", 2, 1, 0, 0, 0, "0%", "unknown", "0%"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := map[string]int{"checkout_starts": tc.starts, "checkout_sessions": tc.sessions, "completed_checkout_sessions": tc.completed, "orders": tc.orders, "linked_orders": tc.linked}
			want := map[string]string{"checkout_completion_rate": tc.completion, "order_linkage_rate": tc.linkage, "checkout_conversion_rate": tc.legacy}
			for _, pair := range pairs {
				num, okNum := report[pair[2]]
				den, okDen := report[pair[3]]
				if !okNum || !okDen {
					t.Fatalf("unknown report field in %s", pair[0])
				}
				got := "unknown"
				if den != 0 {
					got = fmt.Sprintf("%g%%", 100*float64(num)/float64(den))
				}
				if got != want[pair[1]] {
					t.Errorf("%s = %s, want %s", pair[1], got, want[pair[1]])
				}
				delete(want, pair[1])
			}
		})
	}
}
