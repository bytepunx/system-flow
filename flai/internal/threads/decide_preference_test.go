package threads

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/preferences"
)

// preference adds an entry to the project's preferences.
func (p *decidedProject) preference(rule string) {
	p.t.Helper()
	_, err := preferences.Add(p.r, preferences.AddOptions{Rule: rule, Applies: "always", Threads: []string{"TH-0001"}, Kind: preferences.Stated, Now: p.next()})
	if err != nil {
		p.t.Fatal(err)
	}
}

func (p *decidedProject) strike(id string) {
	p.t.Helper()
	if _, err := preferences.Strike(p.r, preferences.StrikeOptions{ID: id, By: "alex", Now: p.next()}); err != nil {
		p.t.Fatal(err)
	}
}

// citing is a decision that rests on the source.
func citing(source string) DecideOptions {
	opt := anAnswer()
	path, heading, _ := strings.Cut(source, "#")
	opt.Source = Source{Path: path, Heading: heading}
	return opt
}

const preferencesPath = "design/system/operator-preferences.md"

// S-1139 criterion 4: a decision cites a preference by its number, in any
// case and padding, and it reads back as the record's path and the entry's
// heading, as one that gives those does. It stays as it was once the entry is
// struck.
func TestADecisionCitesAPreferenceByItsNumber(t *testing.T) {
	p := newDecided(t)
	p.preference("Keep a rule strict")
	p.preference("Avoid spend")
	want := Source{Path: preferencesPath, Heading: "P-02"}
	var ids []string
	for _, source := range []string{"P-02", "p-2", "P-0002", preferencesPath + "#P-02", "./design/../" + preferencesPath + "#p-2"} {
		th := p.ask()
		if e := p.decide(th.ID, citing(source)); e.Decision == nil || e.Decision.Source == nil || *e.Decision.Source != want {
			t.Errorf("%s reads back as %+v", source, e.Decision)
		}
		ids = append(ids, th.ID)
	}
	p.strike("P-02")
	for _, id := range ids {
		th, err := Get(p.r, id)
		if err != nil {
			t.Fatal(err)
		}
		es := th.Entries()
		if d := es[len(es)-1].Decision; d == nil || d.Source == nil || *d.Source != want {
			t.Errorf("%s after the strike: %+v", id, d)
		}
	}
}

// S-1139 criterion 4: a number that is unknown, struck, or on a broken entry
// is refused, and so is any in a project without the record. A problem on
// another entry refuses nothing.
func TestADecisionCitesNoPreferenceThatDoesNotApply(t *testing.T) {
	p := newDecided(t)
	th := p.ask()
	p.refused("no record", th.ID, citing("P-01"), "has no preferences", "P-01")
	p.preference("Keep a rule strict")
	p.preference("Avoid spend")
	p.strike("P-02")
	p.refused("unknown", th.ID, citing("P-09"), "have no P-09", "cite another source, or none")
	p.refused("unknown by path", th.ID, citing(preferencesPath+"#P-09"), "have no P-09")
	p.refused("struck", th.ID, citing("p-2"), "P-02 was struck", "no longer applies")
	p.refused("struck by path", th.ID, citing(preferencesPath+"#P-02"), "P-02 was struck")
	p.refused("a number with a heading", th.ID, citing("P-01#Rule"), "takes no heading")

	p.preference("Ship what is built")
	file := filepath.Join(p.r.Root, filepath.FromSlash(preferencesPath))
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(text), "- **Kind:** stated\n", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	p.refused("broken", th.ID, citing("P-01"), "P-01 cannot be cited", "has no Kind")
	if e := p.decide(th.ID, citing("P-03")); e.Decision.Source == nil || e.Decision.Source.Heading != "P-03" {
		t.Errorf("a sound entry beside a broken one: %+v", e.Decision)
	}
}

// S-1139: only the source of a decision takes a number.
func TestAReplyCitesNoPreferenceByItsNumber(t *testing.T) {
	p := newDecided(t)
	p.preference("Keep a rule strict")
	th := p.ask()
	if _, err := ReplyWith(p.r, th.ID, "orchestrator", "This.", p.next(), Marks{Recommendation: true, Source: Source{Path: "P-01"}}); err == nil || !strings.Contains(err.Error(), "P-01 does not exist") {
		t.Errorf("a recommendation citing P-01: %v", err)
	}
}

// S-1139 criterion 3: the operator answered a decision only with an answer of
// their own after it.
func TestTheOperatorAnsweredADecision(t *testing.T) {
	for _, c := range []struct {
		name string
		do   func(p *decidedProject, id string)
		want bool
	}{
		{"none", func(p *decidedProject, id string) { p.decide(id, anAnswer()) }, false},
		{"no decision", func(p *decidedProject, id string) { p.reply(id, "alex", "This.") }, false},
		{"before it", func(p *decidedProject, id string) {
			p.reply(id, "alex", "This.")
			p.reply(id, p.agent, "And then?")
			p.decide(id, anAnswer())
		}, false},
		{"after it", func(p *decidedProject, id string) {
			p.decide(id, anAnswer())
			p.reply(id, p.agent, "Done so.")
			p.reply(id, "alex", "No, this.")
		}, true},
		{"a confirmation after it", func(p *decidedProject, id string) {
			p.decide(id, anAnswer())
			p.recommend(id)
			if _, err := Confirm(p.r, id, "alex", p.next()); err != nil {
				p.t.Fatal(err)
			}
		}, true},
		{"flai serve's confirmation after it", func(p *decidedProject, id string) {
			p.decide(id, anAnswer())
			p.recommend(id)
			if _, err := ConfirmByTimeout(p.r, id, 1, p.next()); err != nil {
				p.t.Fatal(err)
			}
		}, false},
		{"others after it", func(p *decidedProject, id string) {
			p.decide(id, anAnswer())
			p.reply(id, p.agent, "Done so.")
			p.reply(id, "sam", "I would not.")
			p.recommend(id)
		}, false},
	} {
		p := newDecided(t)
		th := p.ask()
		c.do(p, th.ID)
		got, err := Get(p.r, th.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.OperatorAnsweredDecision(p.r) != c.want {
			t.Errorf("%s: answered %v, want %v", c.name, !c.want, c.want)
		}
	}
}
