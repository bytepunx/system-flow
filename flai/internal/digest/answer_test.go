package digest

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// thread parses a thread titled title, anchored by anchor (the lines under
// "anchor:"), whose entries are given as "<ts> <author>" headings each
// followed by its text.
func thread(t *testing.T, title, anchor string, entries ...string) *threads.Thread {
	t.Helper()
	var b strings.Builder
	b.WriteString("---\nid: TH-0042\ntitle: " + title + "\nanchor:\n" + anchor + "status: answered\nparticipants: [claude, alex]\ncreated: 2026-09-17T21:00:00Z\nupdated: 2026-09-17T21:05:00Z\n---\n\n# TH-0042 " + title + "\n\n## Entries\n")
	for i := 0; i+1 < len(entries); i += 2 {
		b.WriteString("\n### " + entries[i] + "\n" + entries[i+1] + "\n")
	}
	th, err := threads.Parse(b.String())
	if err != nil {
		t.Fatal(err)
	}
	return th
}

const pathAnchor = "  path: design/system/plan.md\n"

// decision is the text of an entry flai writes for the delegate.
const decision = "Verdict: Left, for now.\n\nClass: routine\n\nChoice: Left.\n\nPassed over: there was no other option.\n\nReason: It is easier to undo.\n\nNo source: this decision rests on none."

// confirming is the text of the decision that confirms the orchestrator's
// recommendation of 21:01, and waiving of one that waives a criterion, whose
// choice is flai's own words.
const (
	confirming = "Verdict: Right it is.\n\nClass: routine\n\nChoice: the recommendation of 2026-09-17T21:01:00Z orchestrator, confirmed.\n\nPassed over: there was no other option.\n\nReason: It is easier to undo.\n\nNo source: this decision rests on none."
	waiving    = "Verdict: The width is waived.\n\nClass: waivers\n\nChoice: the waiver of what it names below, of S-0042.\n\nWaives: 2\n\nPassed over: there was no other option.\n\nReason: Nobody reads it.\n\nNo source: this decision rests on none."
)

// overruling is the text of the overrule of the delegate's decision of 21:02,
// whose verdict is given, with answer as its paragraph has it, and with every
// paragraph flai writes around it.
func overruling(verdict, answer string) string {
	return "Overrules: the decision of 2026-09-17T21:02:00Z delegate: " + verdict + "\n\nAnswer: " + answer + "\n\nPreference: P-07\n\nFor the agent: undo what was built on that decision, and go by the answer above.\n\nFrom flai: The criterion is open again."
}

func TestAnswersGivesTheOperatorsAnswers(t *testing.T) {
	cases := []struct {
		name string
		th   *threads.Thread
		want []Candidate
	}{
		{
			name: "a plain owner reply is an answer",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z alex", "Left. The plan says so.\n\nAnd it is cheaper."),
			want: []Candidate{{Kind: "answer", Ref: "2026-09-17T21:01:00Z", Title: "Which shape: Left.", Text: "Left. The plan says so.\n\nAnd it is cheaper."}},
		},
		{
			name: "a confirmation answers with the recommendation's text",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "**Right**, as the plan says.\n\nSource: design/system/plan.md § Shape",
				"2026-09-17T21:02:00Z alex", "Confirmed the recommendation of 2026-09-17T21:01:00Z orchestrator.\n\nSource: design/system/plan.md § Shape"),
			want: []Candidate{{Kind: "answer", Ref: "2026-09-17T21:02:00Z", Title: "Which shape: Right, as the plan says.", Text: "**Right**, as the plan says.\n\nSource: design/system/plan.md § Shape"}},
		},
		{
			name: "a confirmation naming no recommendation takes the latest before it",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "Right.",
				"2026-09-17T21:02:00Z alex", "Confirmed the recommendation of 2026-09-17T20:00:00Z nobody."),
			want: []Candidate{{Kind: "answer", Ref: "2026-09-17T21:02:00Z", Title: "Which shape: Right.", Text: "Right."}},
		},
		{
			name: "an owner reply to a pending recommendation overrules it",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "Right, as the plan says.",
				"2026-09-17T21:02:00Z alex", "- Left: right is too dear.",
				"2026-09-17T21:03:00Z alex", "Resolved."),
			want: []Candidate{{Kind: "recommendation", Ref: "2026-09-17T21:02:00Z", Title: "Which shape: Left: right is too dear.", Text: "- Left: right is too dear.", Overruled: "Right, as the plan says."}},
		},
		{
			name: "a recommendation the owner already answered is not overruled by a later reply",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "Right.",
				"2026-09-17T21:02:00Z alex", "Left.",
				"2026-09-17T21:03:00Z claude", "Left it is.",
				"2026-09-17T21:04:00Z alex", "Narrow, too."),
			want: []Candidate{
				{Kind: "recommendation", Ref: "2026-09-17T21:02:00Z", Title: "Which shape: Left.", Text: "Left.", Overruled: "Right."},
				{Kind: "answer", Ref: "2026-09-17T21:04:00Z", Title: "Which shape: Narrow, too.", Text: "Narrow, too."},
			},
		},
		{
			name: "a reply after the delegate decided on a recommendation overrules none",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "Right.",
				"2026-09-17T21:02:00Z delegate (decision)", decision,
				"2026-09-17T21:03:00Z alex", "Narrow, too."),
			want: []Candidate{{Kind: "answer", Ref: "2026-09-17T21:03:00Z", Title: "Which shape: Narrow, too.", Text: "Narrow, too."}},
		},
		{
			name: "a decision of the delegate's gives nothing",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:02:00Z delegate (decision)", decision),
		},
		{
			name: "an overrule of a decision that confirmed a recommendation overrules that recommendation",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "Right, as the plan says.",
				"2026-09-17T21:02:00Z delegate (decision)", confirming,
				"2026-09-17T21:03:00Z alex (overrule)", overruling("Right it is.", "Left. Right is too dear.")),
			want: []Candidate{{Kind: "recommendation", Ref: "2026-09-17T21:03:00Z", Title: "Which shape: Left.", Text: "Left. Right is too dear.", Overruled: "Right, as the plan says."}},
		},
		{
			name: "an overrule of a decision that overruled a recommendation overrules the decision's choice",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "Right.",
				"2026-09-17T21:02:00Z delegate (decision)", strings.Replace(decision, "Passed over:", "Overrules: the recommendation of 2026-09-17T21:01:00Z orchestrator.\n\nPassed over:", 1),
				"2026-09-17T21:03:00Z alex (overrule)", overruling("Left, for now.", "Neither.")),
			want: []Candidate{{Kind: "recommendation", Ref: "2026-09-17T21:03:00Z", Title: "Which shape: Neither.", Text: "Neither.", Overruled: "Left."}},
		},
		{
			name: "an overrule that holds only a list, of a decision with no recommendation before it",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:02:00Z delegate (decision)", decision,
				"2026-09-17T21:03:00Z alex (overrule)", overruling("Left, for now.", "\n\n- Right\n- and narrow"),
				"2026-09-17T21:04:00Z alex", "Resolved."),
			want: []Candidate{{Kind: "recommendation", Ref: "2026-09-17T21:03:00Z", Title: "Which shape: Right", Text: "- Right\n- and narrow", Overruled: "Left."}},
		},
		{
			name: "an overrule keeps an answer that reads as a resolution or a confirmation",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "Right.",
				"2026-09-17T21:02:00Z delegate (decision)", decision,
				"2026-09-17T21:03:00Z alex (overrule)", overruling("Left, for now.", "\n\nConfirmed the recommendation of 2026-09-17T21:01:00Z orchestrator.\n\nResolved: by me.")),
			want: []Candidate{{Kind: "recommendation", Ref: "2026-09-17T21:03:00Z", Title: "Which shape: Confirmed the recommendation of 2026-09-17T21:01:00Z orchestrator.", Text: "Confirmed the recommendation of 2026-09-17T21:01:00Z orchestrator.\n\nResolved: by me.", Overruled: "Left."}},
		},
		{
			name: "an overrule of a waiver names it by the verdict too",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:02:00Z delegate (decision)", waiving,
				"2026-09-17T21:03:00Z alex (overrule)", overruling("The width is waived.", "Build it.")),
			want: []Candidate{{Kind: "recommendation", Ref: "2026-09-17T21:03:00Z", Title: "Which shape: Build it.", Text: "Build it.", Overruled: "The width is waived.\n\nthe waiver of what it names below, of S-0042."}},
		},
		{
			name: "an overrule whose decision is gone overrules the verdict it names",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:03:00Z alex (overrule)", overruling("Left, for now.", "Right.")),
			want: []Candidate{{Kind: "recommendation", Ref: "2026-09-17T21:03:00Z", Title: "Which shape: Right.", Text: "Right.", Overruled: "Left, for now."}},
		},
		{
			name: "an overrule of a decision whose recommendation is gone overrules the verdict",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:02:00Z delegate (decision)", confirming,
				"2026-09-17T21:03:00Z alex (overrule)", overruling("Right it is.", "Left.")),
			want: []Candidate{{Kind: "recommendation", Ref: "2026-09-17T21:03:00Z", Title: "Which shape: Left.", Text: "Left.", Overruled: "Right it is."}},
		},
		{
			name: "an overrule ends a recommendation made since the decision, whoever reads next",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:02:00Z delegate (decision)", decision,
				"2026-09-17T21:03:00Z orchestrator (recommendation)", "Keep left.",
				"2026-09-17T21:04:00Z alex (overrule)", overruling("Left, for now.", "Right."),
				"2026-09-17T21:05:00Z alex", "Narrow, too."),
			want: []Candidate{
				{Kind: "recommendation", Ref: "2026-09-17T21:04:00Z", Title: "Which shape: Right.", Text: "Right.", Overruled: "Left."},
				{Kind: "answer", Ref: "2026-09-17T21:05:00Z", Title: "Which shape: Narrow, too.", Text: "Narrow, too."},
			},
		},
		{
			name: "another operator's overrule is none of the owner's answers, and ends the recommendation",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:02:00Z delegate (decision)", decision,
				"2026-09-17T21:03:00Z orchestrator (recommendation)", "Keep left.",
				"2026-09-17T21:04:00Z sam (overrule)", overruling("Left, for now.", "Right."),
				"2026-09-17T21:05:00Z alex", "Narrow, too."),
			want: []Candidate{{Kind: "answer", Ref: "2026-09-17T21:05:00Z", Title: "Which shape: Narrow, too.", Text: "Narrow, too."}},
		},
		{
			name: "an overrule on the owner's own thread gives nothing",
			th: thread(t, "Is the shape right?", pathAnchor,
				"2026-09-17T21:00:00Z alex", "I wonder.",
				"2026-09-17T21:02:00Z delegate (decision)", decision,
				"2026-09-17T21:03:00Z alex (overrule)", overruling("Left, for now.", "Right.")),
		},
		{
			name: "an overrule on a permission-prompt thread gives nothing",
			th: thread(t, "Allow Write .claude/settings.json?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "May I write .claude/settings.json?",
				"2026-09-17T21:02:00Z delegate (decision)", decision,
				"2026-09-17T21:03:00Z alex (overrule)", overruling("Left, for now.", "No.")),
		},
		{
			name: "an entry by delegate that is no decision leaves the recommendation pending",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "Right.",
				"2026-09-17T21:02:00Z delegate", "Confirmed the recommendation of 2026-09-17T21:01:00Z orchestrator.",
				"2026-09-17T21:03:00Z alex", "Left."),
			want: []Candidate{{Kind: "recommendation", Ref: "2026-09-17T21:03:00Z", Title: "Which shape: Left.", Text: "Left.", Overruled: "Right."}},
		},
		{
			name: "a reply and its resolution in the same second keep the reply only",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z alex", "Left.\n\nResolved: S-0042 was accepted"),
			want: []Candidate{{Kind: "answer", Ref: "2026-09-17T21:01:00Z", Title: "Which shape: Left.", Text: "Left."}},
		},
		{
			name: "a thread resolved with no answer gives nothing",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z alex", "Resolved.",
				"2026-09-17T21:02:00Z alex", "Resolved: S-0042 was accepted"),
		},
		{
			name: "a thread whose only replies are agents' gives nothing",
			th: thread(t, "Which shape?", pathAnchor,
				"2026-09-17T21:00:00Z claude", "Left or right?",
				"2026-09-17T21:01:00Z orchestrator (recommendation)", "Right.",
				"2026-09-17T21:02:00Z reviewer", "Confirmed the recommendation of 2026-09-17T21:01:00Z orchestrator.",
				"2026-09-17T21:03:00Z claude", "Resolved."),
		},
		{
			name: "the owner's own thread gives nothing",
			th: thread(t, "Is the shape right?", pathAnchor,
				"2026-09-17T21:00:00Z alex", "I wonder.",
				"2026-09-17T21:01:00Z claude", "Yes.",
				"2026-09-17T21:02:00Z alex", "Then go on."),
		},
		{
			name: "a permission-prompt thread gives nothing",
			th: thread(t, "Allow Write .claude/settings.json?", "  path: wip/kanban/stories/S-0042-x.md\n  item: S-0042\n",
				"2026-09-17T21:00:00Z claude", "May I write .claude/settings.json?",
				"2026-09-17T21:01:00Z alex", "yes"),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Answers(tc.th, "alex", nil)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d candidates, want %d: %+v", len(got), len(tc.want), got)
			}
			for i, w := range tc.want {
				g := got[i]
				if g.Kind != w.Kind || g.Ref != w.Ref || g.At != w.Ref || g.Title != w.Title || g.Text != w.Text || g.Overruled != w.Overruled {
					t.Errorf("candidate %d:\n got %+v\nwant %+v", i, g, w)
				}
				if g.Source != "TH-0042" || g.Date != "2026-09-17" || g.Question != "Left or right?" {
					t.Errorf("candidate %d: source %q, date %q, question %q", i, g.Source, g.Date, g.Question)
				}
			}
		})
	}
}

func TestAnswersTakesTopicsAndPathsFromTheAnchoredItem(t *testing.T) {
	asked := ""
	lookup := func(id string) ([]string, []string) {
		asked = id
		return []string{"digest"}, []string{"flai/internal/digest/"}
	}
	onItem := thread(t, "Which shape?", "  path: wip/kanban/stories/S-0042-x.md\n  item: S-0042\n",
		"2026-09-17T21:00:00Z claude", "Left or right?",
		"2026-09-17T21:01:00Z alex", "Left.")
	got := Answers(onItem, "alex", lookup)
	if len(got) != 1 || asked != "S-0042" || strings.Join(got[0].Topics, ",") != "digest" || strings.Join(got[0].Paths, ",") != "flai/internal/digest/" {
		t.Fatalf("item anchor: asked %q, got %+v", asked, got)
	}

	asked = ""
	onPath := thread(t, "Which shape?", pathAnchor,
		"2026-09-17T21:00:00Z claude", "Left or right?",
		"2026-09-17T21:01:00Z alex", "Left.")
	got = Answers(onPath, "alex", lookup)
	if len(got) != 1 || asked != "" {
		t.Fatalf("path anchor: asked %q, got %+v", asked, got)
	}
	data, err := json.Marshal(got[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"topics":[]`, `"paths":[]`, `"cited_by":[]`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("path anchor JSON lacks %s: %s", want, data)
		}
	}
}

func TestAnswerTitleIsCutOnAWord(t *testing.T) {
	cases := []struct{ title, answer, want string }{
		{"How should X be done?", "yes", "How should X be done: yes"},
		{"Which shape.", "1. **Left**  first.\nThen right.", "Which shape: Left first."},
		{"Which shape?", "Left? Or right.", "Which shape: Left?"},
	}
	for _, tc := range cases {
		if got := answerTitle(tc.title, tc.answer); got != tc.want {
			t.Errorf("answerTitle(%q, %q) = %q, want %q", tc.title, tc.answer, got, tc.want)
		}
	}
	long := answerTitle("Which shape?", strings.Repeat("word ", 60))
	if r := []rune(long); len(r) > titleLimit || !strings.HasSuffix(long, "word…") {
		t.Errorf("long title is %d runes: %q", len(r), long)
	}
}
