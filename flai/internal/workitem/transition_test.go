package workitem

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// ADR-0312 §3: the suites an acceptance needs are those the verify of the
// transition with the accept effect lists: the baseline's all; a list as
// given, as a copy; none when that transition gives no verify, though another
// does, or when the type has no acceptance; and all for a file that gives none
// of ADR-0312's keys, which reads as the baseline.
func TestAcceptSuitesAreTheVerifyOfTheAcceptance(t *testing.T) {
	const accept = "effects: [accept], rules: [children-closed, criteria-ticked]}"
	parsed := func(t *testing.T, old, new string) workflow.Workflow {
		t.Helper()
		if !strings.Contains(testFlowFile, old) {
			t.Fatalf("the fixture workflow has no %q", old)
		}
		w, p := workflow.Parse("design/workflows/board.md", strings.Replace(testFlowFile, old, new, 1))
		if p != nil {
			t.Fatalf("the edited workflow does not parse: %s", p)
		}
		return w
	}
	for _, tc := range []struct {
		name string
		w    workflow.Workflow
		typ  string
		want *workflow.Suites
	}{
		{"the baseline", workflow.Baseline(), Story, &workflow.Suites{All: true}},
		{"the baseline's epic", workflow.Baseline(), Epic, &workflow.Suites{All: true}},
		{"a task, which has no acceptance", workflow.Baseline(), Task, nil},
		{"a list", parsed(t, accept, strings.TrimSuffix(accept, "}")+", verify: [static, behavior]}"), Story,
			&workflow.Suites{Names: []string{"static", "behavior"}}},
		{"no verify on the acceptance", parsed(t, "{from: doing, to: testing}", "{from: doing, to: testing, verify: [static]}"), Story, nil},
		{"a file with no suite keys", *testFlow(t), Story, &workflow.Suites{All: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := AcceptSuites(tc.w, tc.typ)
			if got != nil {
				got.Line = 0
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("AcceptSuites = %+v; want %+v", got, tc.want)
			}
		})
	}
	t.Run("a copy", func(t *testing.T) {
		w := parsed(t, accept, strings.TrimSuffix(accept, "}")+", verify: [static]}")
		AcceptSuites(w, Story).Names[0] = "changed"
		if got := AcceptSuites(w, Story).Names; !reflect.DeepEqual(got, []string{"static"}) {
			t.Errorf("after a caller changed its copy, AcceptSuites names %q; want static", got)
		}
	})
}

// ADR-0359 §2, §3: the acceptance's when is read from the transition with the
// accept effect. While the merge queue can batch, a suite it names is needed
// only for a story whose claim or changed paths match its patterns: left,
// and out of a list, for one they do not match; under all it stays all, the
// left suite named for the gates that judge tiers. While the queue cannot
// batch, or with no when, the suites are AcceptSuites' and nothing is left.
func TestAcceptSuitesForReadTheAcceptancesWhen(t *testing.T) {
	const accept = "effects: [accept], rules: [children-closed, criteria-ticked]}"
	parsed := func(t *testing.T, verify string) workflow.Workflow {
		t.Helper()
		w, p := workflow.Parse("design/workflows/board.md", strings.Replace(testFlowFile, accept, strings.TrimSuffix(accept, "}")+", verify: "+verify+"}", 1))
		if p != nil {
			t.Fatalf("the edited workflow does not parse: %s", p)
		}
		return w
	}
	list := parsed(t, `{suites: [static, integration], when: {integration: ["flai/**"]}}`)
	all := parsed(t, `{suites: all, when: {integration: ["flai/**"]}}`)
	none := parsed(t, `[static, integration]`)
	if got := AcceptWhen(list, Story); !reflect.DeepEqual(got, map[string][]string{"integration": {"flai/**"}}) {
		t.Errorf("AcceptWhen = %v; want integration's flai/**", got)
	}
	if got := AcceptWhen(none, Story); got != nil {
		t.Errorf("an acceptance with no when must give none: %v", got)
	}
	for _, tc := range []struct {
		name             string
		w                workflow.Workflow
		claim, changed   []string
		batches          bool
		wantAll          bool
		wantNames, wantL []string
	}{
		{"a list, a story whose claim matches", list, []string{"flai/internal/verify"}, nil, true, false, []string{"static", "integration"}, nil},
		{"a list, a story whose changed path matches", list, []string{"docs"}, []string{"flai/x.go"}, true, false, []string{"static", "integration"}, nil},
		{"a list, a story that does not match", list, []string{"docs"}, []string{"docs/a.md"}, true, false, []string{"static"}, []string{"integration"}},
		{"a list, the queue cannot batch", list, []string{"docs"}, []string{"docs/a.md"}, false, false, []string{"static", "integration"}, nil},
		{"all, a story that matches", all, nil, []string{"flai/x.go"}, true, true, nil, nil},
		{"all, a story that does not match", all, nil, []string{"docs/a.md"}, true, true, nil, []string{"integration"}},
		{"no when", none, nil, []string{"docs/a.md"}, true, false, []string{"static", "integration"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			need, left := AcceptSuitesFor(tc.w, Story, tc.claim, tc.changed, tc.batches)
			if need == nil || need.All != tc.wantAll || !slices.Equal(need.Names, tc.wantNames) || !slices.Equal(left, tc.wantL) {
				t.Errorf("AcceptSuitesFor = %+v, left %q; want all %v, %q, left %q", need, left, tc.wantAll, tc.wantNames, tc.wantL)
			}
		})
	}
	t.Run("AcceptSuites is unchanged", func(t *testing.T) {
		AcceptSuitesFor(list, Story, nil, []string{"docs/a.md"}, true)
		if got := AcceptSuites(list, Story); !slices.Equal(got.Names, []string{"static", "integration"}) {
			t.Errorf("AcceptSuites must still name both suites: %q", got.Names)
		}
	})
}
