package manifest

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// settingsFixture is a manifest with comments in and around the strategic
// blocks, and keys flai manifest set does not write.
const settingsFixture = `version: 1
name: demo   # the project's name
key: d
layout:
  design: design
  docs: docs
  wip: wip
# the units of planning data
planning:                     # optional: units
  currency: EUR               # do not change
  cycle: 168h                 # a week
  agent:                      # the planner's agent
    model: claude-sonnet-5
    config:
      effort: medium
orchestration:
  policy: fifo    # the order
  release:
    policy: threshold
    count: 5      # five stories
  permissions:
    promote_to_ready: true
claims:
  shared:
    - design/adrs   # shared
`

// replaced is the fixture with old replaced by new once, failing when old is
// not in it.
func replaced(t *testing.T, old, new string) string {
	t.Helper()
	if !strings.Contains(settingsFixture, old) {
		t.Fatalf("the fixture has no %q", old)
	}
	return strings.Replace(settingsFixture, old, new, 1)
}

// S-0229: a key of each kind is written into its block, its comment kept in
// its column, and every other byte of the file is as it was.
func TestEditSettingsWritesEachKindAndKeepsTheRest(t *testing.T) {
	for _, c := range []struct {
		kind Kind
		set  Assignment
		want string
	}{
		{KindBoolean, Assignment{"orchestration.permissions.publish", "true"},
			replaced(t, "    promote_to_ready: true\n", "    promote_to_ready: true\n    publish: true\n")},
		{KindChoice, Assignment{"orchestration.policy", "wsjf"},
			replaced(t, "  policy: fifo    # the order\n", "  policy: wsjf    # the order\n")},
		{KindChoice, Assignment{"orchestration.permissions.answer_threads", "off"},
			replaced(t, "    promote_to_ready: true\n", "    promote_to_ready: true\n    answer_threads: \"off\"\n")},
		{KindNumber, Assignment{"planning.hour_rate", "95.50"},
			replaced(t, "      effort: medium\n", "      effort: medium\n  hour_rate: 95.5\n")},
		{KindNumber, Assignment{"orchestration.release.count", "12"},
			replaced(t, "    count: 5      # five stories\n", "    count: 12     # five stories\n")},
		{KindDuration, Assignment{"planning.cycle", "336h"},
			replaced(t, "  cycle: 168h                 # a week\n", "  cycle: 336h                 # a week\n")},
		{KindCron, Assignment{"analysis.schedule", "0 6 * * 1"},
			settingsFixture + "analysis:\n  schedule: \"0 6 * * 1\"\n"},
		// S-0692: analysis.formula is flai manifest set's to write
		{KindText, Assignment{"analysis.formula", "analysis-cadence"},
			settingsFixture + "analysis:\n  formula: analysis-cadence\n"},
		{KindCron, Assignment{"planning.schedule", "daily"},
			replaced(t, "      effort: medium\n", "      effort: medium\n  schedule: daily\n")},
		{KindAgent, Assignment{"planning.agent", `{"harness":"claude-code","config":{"effort":"high"}}`},
			replaced(t, "    model: claude-sonnet-5\n    config:\n      effort: medium\n", "    harness: claude-code\n    config:\n      effort: high\n")},
		{KindAgent, Assignment{"analysis.agent", `{"model":"claude-opus-5-5"}`},
			settingsFixture + "analysis:\n  agent:\n    model: claude-opus-5-5\n"},
		{KindText, Assignment{"orchestration.release.tag", "spring release"},
			replaced(t, "    count: 5      # five stories\n", "    count: 5      # five stories\n    tag: spring release\n")},
	} {
		t.Run(c.set.Key, func(t *testing.T) {
			if s, _ := SettingFor(c.set.Key); s.Kind != c.kind {
				t.Fatalf("%s is a %s, not a %s", c.set.Key, s.Kind, c.kind)
			}
			got, err := EditSettings([]byte(settingsFixture), []Assignment{c.set}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// S-0229: several keys at once, into blocks that are missing, land in the
// order given.
func TestEditSettingsAddsMissingBlocks(t *testing.T) {
	base := "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\n"
	got, err := EditSettings([]byte(base), []Assignment{
		{"orchestration.release.whole_epics", "true"},
		{"orchestration.permissions.accept_reviews", "true"},
		{"analysis.agent", `{"model":"claude-sonnet-5"}`},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := base + "orchestration:\n  release:\n    whole_epics: true\n  permissions:\n    accept_reviews: true\nanalysis:\n  agent:\n    model: claude-sonnet-5\n"
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// S-0491: orchestration.permissions.edit_subprojects is a boolean off by
// default that flai manifest set writes, Load reads back, and Errors accepts.
func TestEditSettingsWritesEditSubprojects(t *testing.T) {
	if s, ok := SettingFor("orchestration.permissions.edit_subprojects"); !ok || s.Kind != KindBoolean || s.Default != "false" || s.Risk == "" {
		t.Fatalf("orchestration.permissions.edit_subprojects in the catalog: %+v, %v", s, ok)
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"orchestration.permissions.edit_subprojects", "true"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "    edit_subprojects: true\n") {
		t.Fatalf("the key is not written:\n%s", got)
	}
	m := loaded(t, got)
	if !m.Orchestration.Permissions.Allows(PermitEditSubprojects) || len(m.Orchestration.Errors()) != 0 {
		t.Errorf("read back %+v, %v", m.Orchestration.Permissions, m.Orchestration.Errors())
	}
	if loaded(t, []byte(settingsFixture)).Orchestration.Permissions.Allows(PermitEditSubprojects) {
		t.Error("edit_subprojects is on unset")
	}
}

// S-0229: a bad value of each kind, a key outside the catalog, and a
// manifest left invalid as a whole are refused with the field and the
// reason, and the file is not written.
func TestEditSettingsRefusesWithTheFieldAndTheReason(t *testing.T) {
	for _, c := range []struct {
		name   string
		set    []Assignment
		unset  []string
		field  string
		reason string
	}{
		{"boolean", []Assignment{{"orchestration.permissions.publish", "yes"}}, nil, "orchestration.permissions.publish", `"yes" is not true or false`},
		{"choice", []Assignment{{"orchestration.policy", "fastest"}}, nil, "orchestration.policy", "is not an order policy"},
		{"choice of answers", []Assignment{{"orchestration.permissions.answer_threads", "always"}}, nil, "orchestration.permissions.answer_threads", "is not a way of answering threads"},
		{"number", []Assignment{{"orchestration.release.value", "-1"}}, nil, "orchestration.release.value", "-1 is not an amount of zero or more"},
		{"not a number", []Assignment{{"planning.hour_rate", "lots"}}, nil, "planning.hour_rate", `"lots" is not a number`},
		{"count", []Assignment{{"orchestration.release.count", "1.5"}}, nil, "orchestration.release.count", "is not a whole number"},
		{"negative count", []Assignment{{"orchestration.release.count", "-2"}}, nil, "orchestration.release.count", "-2 is not a number of zero or more"},
		{"duration", []Assignment{{"planning.cycle", "0s"}}, nil, "planning.cycle", "is not a duration longer than zero"},
		{"cron", []Assignment{{"analysis.schedule", "* * *"}}, nil, "analysis.schedule", "has 3 fields, not five"},
		{"formula's name", []Assignment{{"analysis.formula", "Analysis Cadence"}}, nil, "analysis.formula", `"Analysis Cadence" is not a formula's name such as analysis-cadence`},
		{"agent", []Assignment{{"planning.agent", `{"harness":" Bad Harness"}`}}, nil, "planning.agent", `harness " Bad Harness" starts or ends with a space: name a harness with 1 to 64 characters`},
		{"agent's harness that reads as a flag", []Assignment{{"analysis.agent", `{"harness":"-fast"}`}}, nil, "analysis.agent", `harness "-fast" starts with "-", which reads as a flag: name a harness with 1 to 64 characters, no control character, no leading or trailing space, and no leading "-", such as "Claude Code (Default)", or none for an agent that runs elsewhere`},
		{"agent's role turned off", []Assignment{{"analysis.agent", `{"roles":{"verify":{"enabled":false}}}`}}, nil, "analysis.agent", "role verify enabled is the project's agent's alone"},
		{"enabled not a boolean", []Assignment{{"agent.enabled", "off"}}, nil, "agent.enabled", `"off" is not true or false`},
		{"agent's provider, retired", []Assignment{{"planning.agent", `{"provider":"litellm"}`}}, nil, "planning.agent", `names provider "litellm", which ADR-0369 retires`},
		{"not an agent", []Assignment{{"analysis.agent", "claude"}}, nil, "analysis.agent", "is not an agent"},
		{"agent with an unknown field", []Assignment{{"analysis.agent", `{"modelname":"x"}`}}, nil, "analysis.agent", "is not an agent"},
		{"text", []Assignment{{"orchestration.release.policy", "theme"}, {"orchestration.release.epic", "epic-7"}}, nil, "orchestration.release.epic", "is not an epic ID"},
		{"empty", []Assignment{{"planning.cycle", " "}}, nil, "planning.cycle", "is empty"},
		{"acceptance mode", []Assignment{{"acceptance.mode", "remote"}}, nil, "acceptance.mode", `"remote" is not an acceptance mode; write local`},
		{"forge", []Assignment{{"acceptance.forge", "gitlab"}}, nil, "acceptance.forge", `"gitlab" is not a forge flai reaches; write github`},
		{"merge method", []Assignment{{"acceptance.merge_method", "fast-forward"}}, nil, "acceptance.merge_method", `"fast-forward" is not a merge method; write merge`},
		{"digest schedule", []Assignment{{"digest.schedule", "weekly"}}, nil, "digest.schedule", `"weekly" has 1 fields, not five`},
		{"compaction window", []Assignment{{"digest.compact_after", "a month"}}, nil, "digest.compact_after", `"a month" is not a duration; write one such as 720h`},
		{"negative compaction window", []Assignment{{"digest.compact_after", "-24h"}}, nil, "digest.compact_after", `"-24h" is negative`},
		{"batch max zero", []Assignment{{"merge_queue.batch_max", "0"}}, nil, "merge_queue.batch_max", "0 is not a number of one or more; write the most enqueued stories one batch of the merge queue holds, such as 4, or remove it for 4"},
		{"batch max negative", []Assignment{{"merge_queue.batch_max", "-3"}}, nil, "merge_queue.batch_max", "-3 is not a number of one or more"},
		{"batch max not a number", []Assignment{{"merge_queue.batch_max", "four"}}, nil, "merge_queue.batch_max", `"four" is not a whole number; write one such as 5`},
		{"batch max not whole", []Assignment{{"merge_queue.batch_max", "2.5"}}, nil, "merge_queue.batch_max", `"2.5" is not a whole number`},
		{"coalesce window", []Assignment{{"merge_queue.coalesce", "soon"}}, nil, "merge_queue.coalesce", `"soon" is not a duration; write how long the merge queue waits for a batch to fill, such as 3m`},
		{"negative coalesce window", []Assignment{{"merge_queue.coalesce", "-1m"}}, nil, "merge_queue.coalesce", `"-1m" is negative`},
		{"unknown key", []Assignment{{"planning.colour", "blue"}}, nil, "planning.colour", "is not a setting flai manifest set writes"},
		{"unknown key unset", nil, []string{"dashboard.port"}, "dashboard.port", "is not a setting flai manifest set writes"},
		{"currency", []Assignment{{"planning.currency", "GBP"}}, nil, "planning.currency", "re-denominates every amount"},
		{"twice", []Assignment{{"planning.cycle", "1h"}}, []string{"planning.cycle"}, "planning.cycle", "more than once"},
		{"whole manifest", []Assignment{{"orchestration.release.policy", "theme"}}, nil, "orchestration.release", "is a theme with neither epic nor tag"},
	} {
		t.Run(c.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), File)
			if err := os.WriteFile(file, []byte(settingsFixture), 0o644); err != nil {
				t.Fatal(err)
			}
			err := WriteSettings(file, c.set, c.unset)
			var refused *RefusedError
			if !errors.As(err, &refused) {
				t.Fatalf("want a refusal, got %v", err)
			}
			i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == c.field })
			if i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
				t.Errorf("want %s: ...%s..., got %+v", c.field, c.reason, refused.Problems)
			}
			if data, _ := os.ReadFile(file); string(data) != settingsFixture {
				t.Errorf("the file changed:\n%s", data)
			}
		})
	}
}

// S-0392: each acceptance key is written into an acceptance block added at
// the end, set again in place, read back by Load, and unset so that its
// default applies; the rest of the file is as it was.
func TestEditSettingsWritesAcceptance(t *testing.T) {
	got, err := EditSettings([]byte(settingsFixture), []Assignment{
		{"acceptance.mode", "pull-request"},
		{"acceptance.forge", "github"},
		{"acceptance.merge_method", "squash"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "acceptance:\n  mode: pull-request\n  forge: github\n  merge_method: squash\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if a := loaded(t, got).Acceptance; !a.PullRequest() || a.ForgeOrDefault() != ForgeGitHub || a.MergeMethodOrDefault() != MergeSquash {
		t.Errorf("read back %+v", a)
	}
	for _, method := range MergeMethods {
		again, err := EditSettings(got, []Assignment{{"acceptance.merge_method", method}}, nil)
		if err != nil || string(again) != strings.Replace(want, "merge_method: squash", "merge_method: "+method, 1) {
			t.Errorf("merge_method=%s: %v\n%s", method, err, again)
		}
	}
	local, err := EditSettings(got, []Assignment{{"acceptance.mode", "local"}}, nil)
	if err != nil || string(local) != strings.Replace(want, "mode: pull-request", "mode: local", 1) || loaded(t, local).Acceptance.PullRequest() {
		t.Errorf("mode=local, its forge and merge method kept: %v\n%s", err, local)
	}
	unset, err := EditSettings(got, nil, []string{"acceptance.mode", "acceptance.forge", "acceptance.merge_method"})
	if err != nil || string(unset) != settingsFixture+"acceptance:\n" {
		t.Errorf("unset: %v\n%s", err, unset)
	}
	if a := loaded(t, unset).Acceptance; a.ModeOrDefault() != AcceptLocal || a.MergeMethodOrDefault() != MergeMerge {
		t.Errorf("unset reads %+v", a)
	}
}

// S-0399: merge_queue.batch_max is written into a merge_queue block added at
// the end, set again in place, read back by Load, and unset so that its
// default, 4, applies; the rest of the file is as it was.
func TestEditSettingsWritesBatchMax(t *testing.T) {
	if s, ok := SettingFor("merge_queue.batch_max"); !ok || s.Kind != KindNumber || !s.Whole || s.Default != "4" {
		t.Fatalf("merge_queue.batch_max in the catalog: %+v, %v", s, ok)
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"merge_queue.batch_max", "6"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "merge_queue:\n  batch_max: 6\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if m := loaded(t, got); m.BatchMax() != 6 {
		t.Errorf("read back %d", m.BatchMax())
	}
	again, err := EditSettings(got, []Assignment{{"merge_queue.batch_max", "1"}}, nil)
	if err != nil || string(again) != settingsFixture+"merge_queue:\n  batch_max: 1\n" || loaded(t, again).BatchMax() != 1 {
		t.Errorf("batch_max=1: %v\n%s", err, again)
	}
	unset, err := EditSettings(got, nil, []string{"merge_queue.batch_max"})
	if err != nil || string(unset) != settingsFixture+"merge_queue:\n" || loaded(t, unset).BatchMax() != DefaultBatchMax {
		t.Errorf("unset: %v\n%s", err, unset)
	}
	var v SettingValue
	for _, sv := range loaded(t, got).SettingValues() {
		if sv.Key == "merge_queue.batch_max" {
			v = sv
		}
	}
	if !v.Set || v.Value != 6 {
		t.Errorf("its value: %+v", v)
	}
}

// S-0552: merge_queue.coalesce is written into a merge_queue block added at
// the end, 0 among its values, read back by Load, and unset so that its
// default, 3m, applies; the rest of the file is as it was.
func TestEditSettingsWritesMergeQueueCoalesce(t *testing.T) {
	if s, ok := SettingFor("merge_queue.coalesce"); !ok || s.Kind != KindDuration || s.Default != "3m" {
		t.Fatalf("merge_queue.coalesce in the catalog: %+v, %v", s, ok)
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"merge_queue.coalesce", "90s"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := settingsFixture + "merge_queue:\n  coalesce: 90s\n"; string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if d := loaded(t, got).MergeQueueCoalesce(); d != 90*time.Second {
		t.Errorf("read back %v", d)
	}
	off, err := EditSettings(got, []Assignment{{"merge_queue.coalesce", "0"}}, nil)
	if err != nil || string(off) != settingsFixture+"merge_queue:\n  coalesce: \"0\"\n" || loaded(t, off).MergeQueueCoalesce() != 0 {
		t.Errorf("coalesce=0: %v\n%s", err, off)
	}
	unset, err := EditSettings(got, nil, []string{"merge_queue.coalesce"})
	if err != nil || string(unset) != settingsFixture+"merge_queue:\n" || loaded(t, unset).MergeQueueCoalesce() != DefaultMergeQueueCoalesce {
		t.Errorf("unset: %v\n%s", err, unset)
	}
}

// ADR-0199: digest.schedule and digest.compact_after are written into a
// digest block added at the end, set again in place, 0 among them, read back
// by Load, and unset so that their defaults apply; the rest of the file is as
// it was.
func TestEditSettingsWritesTheDigestSettings(t *testing.T) {
	if s, ok := SettingFor("digest.schedule"); !ok || s.Kind != KindCron || s.Default != "" {
		t.Fatalf("digest.schedule in the catalog: %+v, %v", s, ok)
	}
	if s, ok := SettingFor("digest.compact_after"); !ok || s.Kind != KindDuration || s.Default != "720h" {
		t.Fatalf("digest.compact_after in the catalog: %+v, %v", s, ok)
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"digest.schedule", "daily"}, {"digest.compact_after", "336h"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "digest:\n  schedule: daily\n  compact_after: 336h\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if s, err := m.Digest.DigestSchedule(); err != nil || s == nil || s.String() != "daily" {
		t.Errorf("schedule read back: %v, %v", s, err)
	}
	if d, err := m.Digest.CompactAfterDuration(); err != nil || d != 336*time.Hour {
		t.Errorf("window read back: %v, %v", d, err)
	}
	values := map[string]SettingValue{}
	for _, sv := range m.SettingValues() {
		values[sv.Key] = sv
	}
	if v := values["digest.schedule"]; !v.Set || v.Value != "daily" {
		t.Errorf("digest.schedule's value: %+v", v)
	}
	if v := values["digest.compact_after"]; !v.Set || v.Value != "336h" {
		t.Errorf("digest.compact_after's value: %+v", v)
	}

	off, err := EditSettings(got, []Assignment{{"digest.schedule", "0 6 * * 1"}, {"digest.compact_after", "0"}}, nil)
	if err != nil || string(off) != settingsFixture+"digest:\n  schedule: \"0 6 * * 1\"\n  compact_after: \"0\"\n" {
		t.Fatalf("set again: %v\n%s", err, off)
	}
	if d, err := loaded(t, off).Digest.CompactAfterDuration(); err != nil || d != 0 {
		t.Errorf("0 read back: %v, %v", d, err)
	}

	unset, err := EditSettings(got, nil, []string{"digest.schedule", "digest.compact_after"})
	if err != nil || string(unset) != settingsFixture+"digest:\n" {
		t.Fatalf("unset: %v\n%s", err, unset)
	}
	m = loaded(t, unset)
	if s, err := m.Digest.DigestSchedule(); err != nil || s != nil {
		t.Errorf("unset schedule: %v, %v", s, err)
	}
	if d, err := m.Digest.CompactAfterDuration(); err != nil || d != DefaultCompactAfter {
		t.Errorf("unset window: %v, %v", d, err)
	}
}

// ADR-0205: threads.remind_after and threads.remind_every are written into a
// threads block added at the end, as flai manifest set writes them, read back
// by Load, and unset so that their defaults apply; a value flai check
// refuses is refused naming the key.
func TestEditSettingsWritesTheThreadsSettings(t *testing.T) {
	if s, ok := SettingFor("threads.remind_after"); !ok || s.Kind != KindDuration || s.Default != "" {
		t.Fatalf("threads.remind_after in the catalog: %+v, %v", s, ok)
	}
	if s, ok := SettingFor("threads.remind_every"); !ok || s.Kind != KindDuration || s.Default != "24h" {
		t.Fatalf("threads.remind_every in the catalog: %+v, %v", s, ok)
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"threads.remind_after", "4h"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := settingsFixture + "threads:\n  remind_after: 4h\n"; string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if d, err := m.Threads.RemindAfterDuration(); err != nil || d != 4*time.Hour {
		t.Errorf("remind_after read back: %v, %v", d, err)
	}
	if d, err := m.Threads.RemindEveryDuration(); err != nil || d != DefaultRemindEvery {
		t.Errorf("remind_every unset: %v, %v", d, err)
	}
	values := map[string]SettingValue{}
	for _, sv := range m.SettingValues() {
		values[sv.Key] = sv
	}
	if v := values["threads.remind_after"]; !v.Set || v.Value != "4h" {
		t.Errorf("threads.remind_after's value: %+v", v)
	}
	if v := values["threads.remind_every"]; v.Set {
		t.Errorf("threads.remind_every's value: %+v", v)
	}

	every, err := EditSettings(got, []Assignment{{"threads.remind_every", "12h"}}, nil)
	if err != nil || string(every) != settingsFixture+"threads:\n  remind_after: 4h\n  remind_every: 12h\n" {
		t.Fatalf("remind_every: %v\n%s", err, every)
	}
	if d, err := loaded(t, every).Threads.RemindEveryDuration(); err != nil || d != 12*time.Hour {
		t.Errorf("remind_every read back: %v, %v", d, err)
	}

	unset, err := EditSettings(every, nil, []string{"threads.remind_after", "threads.remind_every"})
	if err != nil || string(unset) != settingsFixture+"threads:\n" {
		t.Fatalf("unset: %v\n%s", err, unset)
	}
	m = loaded(t, unset)
	if d, err := m.Threads.RemindAfterDuration(); err != nil || d != 0 {
		t.Errorf("unset remind_after: %v, %v", d, err)
	}
	if d, err := m.Threads.RemindEveryDuration(); err != nil || d != DefaultRemindEvery {
		t.Errorf("unset remind_every: %v, %v", d, err)
	}

	for _, c := range []struct{ key, value, reason string }{
		{"threads.remind_after", "soon", "is not a duration"},
		{"threads.remind_after", "-1h", "is negative"},
		{"threads.remind_every", "0", "is not more than zero"},
	} {
		_, err := EditSettings([]byte(settingsFixture), []Assignment{{c.key, c.value}}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) {
			t.Errorf("%s=%s: want a refusal, got %v", c.key, c.value, err)
			continue
		}
		if i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == c.key }); i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
			t.Errorf("%s=%s: refusal %+v, want %q", c.key, c.value, refused.Problems, c.reason)
		}
	}
}

// ADR-0209, ADR-0378: orchestration.coalesce, orchestration.run_timeout,
// orchestration.schedule, and orchestration.quiet_hours are written into the orchestration block, read back
// by Load, and unset so that their defaults apply; a value flai check refuses
// is refused naming the key.
func TestEditSettingsWritesTheOrchestrationRunSettings(t *testing.T) {
	for key, want := range map[string]struct {
		kind Kind
		def  string
	}{
		"orchestration.coalesce":    {KindDuration, "30s"},
		"orchestration.run_timeout": {KindDuration, "20m"},
		"orchestration.schedule":    {KindInterval, ""},
		"orchestration.quiet_hours": {KindSpan, ""},
	} {
		if s, ok := SettingFor(key); !ok || s.Kind != want.kind || s.Default != want.def || s.Meaning == "" || s.Risk != "" {
			t.Errorf("%s in the catalog: %+v, %v", key, s, ok)
		}
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{
		{"orchestration.coalesce", "2m"},
		{"orchestration.run_timeout", "1h"},
		{"orchestration.schedule", "2h"},
		{"orchestration.quiet_hours", "22:00-07:00"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := replaced(t, "    promote_to_ready: true\n", "    promote_to_ready: true\n  coalesce: 2m\n  run_timeout: 1h\n  schedule: 2h\n  quiet_hours: \"22:00-07:00\"\n")
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if d, err := m.Orchestration.CoalesceDuration(); err != nil || d != 2*time.Minute {
		t.Errorf("coalesce read back: %v, %v", d, err)
	}
	if d, err := m.Orchestration.RunTimeoutDuration(); err != nil || d != time.Hour {
		t.Errorf("run_timeout read back: %v, %v", d, err)
	}
	if s, err := m.Orchestration.OrchestrationSchedule(); err != nil || s == nil || s.String() != "2h" {
		t.Errorf("schedule read back: %v, %v", s, err)
	}
	if q, err := m.Orchestration.QuietSpan(); err != nil || q.String() != "22:00-07:00" {
		t.Errorf("quiet_hours read back: %v, %v", q, err)
	}
	values := map[string]SettingValue{}
	for _, sv := range m.SettingValues() {
		values[sv.Key] = sv
	}
	for key, want := range map[string]string{"orchestration.coalesce": "2m", "orchestration.run_timeout": "1h", "orchestration.schedule": "2h", "orchestration.quiet_hours": "22:00-07:00"} {
		if v := values[key]; !v.Set || v.Value != want {
			t.Errorf("%s's value: %+v", key, v)
		}
	}
	keys := []string{"orchestration.coalesce", "orchestration.run_timeout", "orchestration.schedule", "orchestration.quiet_hours"}
	for _, v := range loaded(t, []byte(settingsFixture)).SettingValues() {
		if slices.Contains(keys, v.Key) && (v.Set || v.Value != nil) {
			t.Errorf("%s unset: %+v", v.Key, v)
		}
	}

	unset, err := EditSettings(got, nil, keys)
	if err != nil || string(unset) != settingsFixture {
		t.Fatalf("unset: %v\n%s", err, unset)
	}
	m = loaded(t, unset)
	if d, err := m.Orchestration.CoalesceDuration(); err != nil || d != DefaultCoalesce {
		t.Errorf("unset coalesce: %v, %v", d, err)
	}
	if d, err := m.Orchestration.RunTimeoutDuration(); err != nil || d != DefaultRunTimeout {
		t.Errorf("unset run_timeout: %v, %v", d, err)
	}
	if s, err := m.Orchestration.OrchestrationSchedule(); err != nil || s != nil {
		t.Errorf("unset schedule: %v, %v", s, err)
	}

	for _, c := range []struct{ key, value, reason string }{
		{"orchestration.coalesce", "soon", "is not a duration; write one such as 30s"},
		{"orchestration.coalesce", "0", "is not more than zero"},
		{"orchestration.coalesce", "-1m", "is not more than zero"},
		{"orchestration.run_timeout", "an hour", "is not a duration; write one such as 20m"},
		{"orchestration.run_timeout", "0s", "is not more than zero"},
		{"orchestration.schedule", "hourly", `"hourly" is not a frequency; write one such as 30m, 2h, 1d, or 1w`},
		{"orchestration.quiet_hours", "10pm-7am", `"10pm-7am" is not a span of the day; write one such as 22:00-07:00`},
	} {
		_, err := EditSettings([]byte(settingsFixture), []Assignment{{c.key, c.value}}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) {
			t.Errorf("%s=%s: want a refusal, got %v", c.key, c.value, err)
			continue
		}
		if i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == c.key }); i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
			t.Errorf("%s=%s: refusal %+v, want %q", c.key, c.value, refused.Problems, c.reason)
		}
	}
}

// S-0502: orchestration.permissions.confirm_after is a duration, unset by
// default, that flai manifest set writes among the permissions, Load reads
// back, and unset turns off; a value flai check refuses is refused naming the
// key (ADR-0206).
func TestEditSettingsWritesConfirmAfter(t *testing.T) {
	const key = "orchestration.permissions.confirm_after"
	s, ok := SettingFor(key)
	if !ok || s.Kind != KindDuration || s.Default != "" || len(s.Values) != 0 || s.Meaning == "" || s.Risk == "" {
		t.Fatalf("%s in the catalog: %+v, %v", key, s, ok)
	}
	keys := settingKeys()
	if i := slices.Index(keys, key); i < 1 || keys[i-1] != "orchestration.permissions.answer_threads" {
		t.Errorf("%s is not listed after answer_threads: %v", key, keys)
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{key, "48h"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := replaced(t, "    promote_to_ready: true\n", "    promote_to_ready: true\n    confirm_after: 48h\n"); string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if d, err := m.Orchestration.Permissions.ConfirmAfterDuration(); err != nil || d != 48*time.Hour || !m.Orchestration.Permissions.Allows(PermitConfirmAfter) {
		t.Errorf("confirm_after read back: %v, %v, allowed %v", d, err, m.Orchestration.Permissions.Allows(PermitConfirmAfter))
	}
	values := map[string]SettingValue{}
	for _, sv := range m.SettingValues() {
		values[sv.Key] = sv
	}
	if v := values[key]; !v.Set || v.Value != "48h" {
		t.Errorf("%s's value: %+v", key, v)
	}
	for _, v := range loaded(t, []byte(settingsFixture)).SettingValues() {
		if v.Key == key && (v.Set || v.Value != nil) {
			t.Errorf("%s unset: %+v", key, v)
		}
	}

	unset, err := EditSettings(got, nil, []string{key})
	if err != nil || string(unset) != settingsFixture {
		t.Fatalf("unset: %v\n%s", err, unset)
	}
	if loaded(t, unset).Orchestration.Permissions.Allows(PermitConfirmAfter) {
		t.Error("confirm_after is on unset")
	}

	for _, c := range []struct{ value, reason string }{
		{"soon", "is not a duration; write one such as 48h"},
		{"-1h", "is negative; write a duration such as 48h"},
	} {
		_, err := EditSettings([]byte(settingsFixture), []Assignment{{key, c.value}}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) {
			t.Errorf("%s=%s: want a refusal, got %v", key, c.value, err)
			continue
		}
		if i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == key }); i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
			t.Errorf("%s=%s: refusal %+v, want %q", key, c.value, refused.Problems, c.reason)
		}
	}
}

// S-0229: a block written on one line is refused rather than rewritten.
func TestEditSettingsRefusesAFlowBlock(t *testing.T) {
	data := "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\norchestration: {policy: fifo}\n"
	_, err := EditSettings([]byte(data), []Assignment{{"orchestration.policy", "cod"}}, nil)
	var refused *RefusedError
	if !errors.As(err, &refused) || len(refused.Problems) != 1 || refused.Problems[0].Field != "orchestration" || !strings.Contains(refused.Problems[0].Reason, "written on one line") {
		t.Errorf("want orchestration refused as written on one line, got %v", err)
	}
}

// S-0229: unsetting a key removes it and its value, so its default applies;
// unsetting one that is not there changes nothing; an agent that sets
// nothing is an unset.
func TestEditSettingsUnsets(t *testing.T) {
	got, err := EditSettings([]byte(settingsFixture), nil, []string{"planning.cycle", "orchestration.permissions.promote_to_ready", "planning.agent", "planning.schedule"})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer(
		"  cycle: 168h                 # a week\n", "",
		"  agent:                      # the planner's agent\n    model: claude-sonnet-5\n    config:\n      effort: medium\n", "",
		"    promote_to_ready: true\n", "",
	).Replace(settingsFixture)
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if m.Orchestration.Permissions.Allows(PermitPromoteToReady) || m.Planning.Agent != nil || m.Planning.Cycle != "" {
		t.Errorf("unset keys still read: %+v", m)
	}
	got, err = EditSettings([]byte(settingsFixture), []Assignment{{"planning.agent", "{}"}}, nil)
	if err != nil || strings.Contains(string(got), "claude-sonnet-5") {
		t.Errorf("an empty agent unsets it: %v\n%s", err, got)
	}
}

// S-0417: roles.<name>.agent, for a role's kebab-case name, is written into a
// roles block added at the end, read back as the role's agent merged over the
// project's, set again in place, and unset; a name not in kebab-case is no
// setting, and a built-in role's, or an agent flai check refuses, is refused
// naming the key.
func TestEditSettingsWritesARolesAgent(t *testing.T) {
	const key = "roles.code-reviewer.agent"
	if s, ok := SettingFor(key); !ok || s.Key != key || s.Kind != KindAgent || s.Default != "" || !strings.Contains(s.Meaning, "code-reviewer") {
		t.Fatalf("%s: %+v, %v", key, s, ok)
	}
	for _, k := range []string{"roles.Reviewer.agent", "roles..agent", "roles.a.b.agent", "roles.reviewer.permissions", "roles.reviewer"} {
		if _, ok := SettingFor(k); ok {
			t.Errorf("%s is a setting", k)
		}
	}
	if keys := settingKeys(); !strings.HasPrefix(keys[len(keys)-2], "roles.<name>.agent") {
		t.Errorf("roles.<name>.agent is not listed before roles.<name>.schedule, last: %v", keys)
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{key, `{"model":"claude-sonnet-5","config":{"effort":"low"}}`}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "roles:\n  code-reviewer:\n    agent:\n      model: claude-sonnet-5\n      config:\n        effort: low\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if a := m.RoleAgent("code-reviewer"); a.Model != "claude-sonnet-5" || a.Config["effort"] != "low" {
		t.Errorf("read back: %v", a)
	}

	again, err := EditSettings(got, []Assignment{{key, `{"harness":"claude-code"}`}}, nil)
	if err != nil || string(again) != settingsFixture+"roles:\n  code-reviewer:\n    agent:\n      harness: claude-code\n" {
		t.Fatalf("set again: %v\n%s", err, again)
	}
	unset, err := EditSettings(got, nil, []string{key})
	if err != nil || string(unset) != settingsFixture+"roles:\n  code-reviewer:\n" {
		t.Fatalf("unset: %v\n%s", err, unset)
	}
	if a := loaded(t, unset).Roles["code-reviewer"].Agent; a != nil {
		t.Errorf("unset agent still reads: %v", a)
	}

	for _, c := range []struct{ set, field, reason string }{
		{`roles.Reviewer.agent={"model":"x"}`, "roles.Reviewer.agent", "is not a setting flai manifest set writes"},
		{`roles.planner.agent={"model":"claude-sonnet-5"}`, "roles.planner.agent", "is not read: the planner's agent is planning.agent; set that instead"},
		{`roles.code-reviewer.agent={"harness":"Bad Harness "}`, "roles.code-reviewer.agent", `harness "Bad Harness " starts or ends with a space`},
		{`roles.code-reviewer.agent=claude`, "roles.code-reviewer.agent", "is not an agent"},
	} {
		k, v, _ := strings.Cut(c.set, "=")
		_, err := EditSettings([]byte(settingsFixture), []Assignment{{k, v}}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) {
			t.Errorf("%s: want a refusal, got %v", c.set, err)
			continue
		}
		i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == c.field })
		if i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
			t.Errorf("%s: want %s: ...%s..., got %+v", c.set, c.field, c.reason, refused.Problems)
		}
	}
}

// agentFixture is settingsFixture with an agent of each depth, commented
// everywhere a comment goes.
const agentFixture = settingsFixture + `analysis: # monthly
  # the analyzer's own
  agent: # opus reads best
    # started by flai serve
    harness: claude-code # on this host

    model: claude-opus-5-5   # not sonnet
    # what it may spend
    config: # per run
      effort: high # it reasons
      # raised from 20
      max_turns: 40
    roles:
      verify: # its checker
        model: claude-sonnet-5 # cheaper
        config:
          effort: medium # enough
  # - focus: risk
  schedule: daily
`

// S-0939: setting an agent keeps the comments of each key still in it, at
// any depth, with that key, and those of a key no longer in it where they
// were; the value it has leaves the manifest as it was.
func TestEditSettingsKeepsTheCommentsOfAnAgent(t *testing.T) {
	for _, c := range []struct {
		name     string
		edit     func(a *Agent)
		old, new string // what changes in the fixture
	}{
		{"the same agent", func(*Agent) {}, "", ""},
		{"a value changed, its comment after it", func(a *Agent) { a.Model = "claude-sonnet-5" },
			"    model: claude-opus-5-5   # not sonnet\n", "    model: claude-sonnet-5   # not sonnet\n"},
		{"a value inside changed", func(a *Agent) { a.Config["max_turns"] = "60" },
			"      max_turns: 40\n", "      max_turns: \"60\"\n"},
		{"a role's value changed", func(a *Agent) {
			a.Roles["verify"] = Role{Model: "claude-haiku-5-5", Config: a.Roles["verify"].Config}
		}, "        model: claude-sonnet-5 # cheaper\n", "        model: claude-haiku-5-5 # cheaper\n"},
		{"a key inside added", func(a *Agent) { a.Config["speed"] = "fast" },
			"      max_turns: 40\n", "      max_turns: 40\n      speed: fast\n"},
		{"a key inside removed", func(a *Agent) { delete(a.Config, "effort") },
			"      effort: high # it reasons\n", "      # it reasons\n"},
		{"config removed", func(a *Agent) { a.Config = nil },
			"    config: # per run\n      effort: high # it reasons\n      # raised from 20\n      max_turns: 40\n",
			"    # per run\n    # it reasons\n    # raised from 20\n"},
		{"the last key removed", func(a *Agent) { a.Roles = nil },
			"    roles:\n      verify: # its checker\n        model: claude-sonnet-5 # cheaper\n        config:\n          effort: medium # enough\n",
			"    # its checker\n    # cheaper\n    # enough\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := loaded(t, []byte(agentFixture)).Analysis.Agent
			c.edit(a)
			value, err := json.Marshal(a)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(agentFixture, c.old) {
				t.Fatalf("the fixture has no %q", c.old)
			}
			set := []Assignment{{"analysis.agent", string(value)}}
			got, err := EditSettings([]byte(agentFixture), set, nil)
			if err != nil {
				t.Fatal(err)
			}
			if want := strings.Replace(agentFixture, c.old, c.new, 1); string(got) != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			if back := loaded(t, got).Analysis.Agent; !back.Same(a) {
				t.Errorf("reads back as %+v, want %+v", back, a)
			}
			if again, err := EditSettings(got, set, nil); err != nil || string(again) != string(got) {
				t.Errorf("set again: %v\ngot:\n%s\nwant:\n%s", err, again, got)
			}
		})
	}
}

// S-0939: each agent key keeps its block's comments, and a block laid out in
// another way than flai writes it, its keys in another order, further in, or
// on one line, is left as it was by the value it has.
func TestEditSettingsKeepsAnAgentLaidOutOtherwise(t *testing.T) {
	const value = `{"model":"claude-opus-5-5","harness":"claude-code","config":{"max_turns":"40","effort":"high"}}`
	for _, c := range []struct{ name, key, data string }{
		{"the digest's", "digest.agent", "digest:\n  agent:\n    harness: claude-code # here\n    model: claude-opus-5-5\n    config:\n      effort: high # it reasons\n      max_turns: 40\n"},
		{"a role's", "roles.reviewer.agent", "roles:\n  reviewer:\n    agent: # its own\n      harness: claude-code\n      # the best\n      model: claude-opus-5-5\n      config:\n        effort: high\n        max_turns: \"40\" # text\n"},
		{"its keys in another order", "digest.agent", "digest:\n  agent:\n    # the model first\n    model: claude-opus-5-5\n    harness: claude-code\n    config:\n      max_turns: 40 # most\n      effort: high\n"},
		{"further in", "digest.agent", "digest:\n  agent:\n      harness: claude-code   \n      model: claude-opus-5-5 # best\n  \n      config:\n          effort: high\n          max_turns: 40\n"},
		{"on one line", "digest.agent", "digest:\n  agent: {harness: claude-code, model: claude-opus-5-5, config: {effort: high, max_turns: \"40\"}} # one\n"},
		{"over lines in braces", "digest.agent", "digest:\n  agent: { # one\n      harness: claude-code, # here\n      model: claude-opus-5-5,\n      config: {effort: high, max_turns: \"40\"}\n    }\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := settingsFixture + c.data + "flai:\n  minimum: 1.27.0\n"
			got, err := EditSettings([]byte(data), []Assignment{{c.key, value}}, nil)
			if err != nil || string(got) != data {
				t.Errorf("%v\ngot:\n%s\nwant:\n%s", err, got, data)
			}
		})
	}
	for _, c := range []struct{ name, data, want string }{
		{"on one line", "digest:\n  agent: {harness: claude-code, model: claude-opus-5-5} # one\n", "digest:\n  agent: # one\n    model: claude-sonnet-5\n"},
		{"over lines in braces", "digest:\n  agent: { # one\n      harness: claude-code, # here\n      model: claude-opus-5-5 # best\n    }\n", "digest:\n  # here\n  # best\n  agent: # one\n    model: claude-sonnet-5\n"},
		{"further in, config in braces", "digest:\n  agent:\n      # the best\n      model: claude-opus-5-5 # yet\n      config: {effort: high} # it reasons\n", "digest:\n  agent:\n    # the best\n    model: claude-sonnet-5 # yet\n    # it reasons\n"},
	} {
		t.Run(c.name+", changed", func(t *testing.T) {
			const foot = "flai:\n  minimum: 1.27.0\n"
			got, err := EditSettings([]byte(settingsFixture+c.data+foot), []Assignment{{"digest.agent", `{"model":"claude-sonnet-5"}`}}, nil)
			if want := settingsFixture + c.want + foot; err != nil || string(got) != want {
				t.Errorf("%v\ngot:\n%s\nwant:\n%s", err, got, want)
			}
		})
	}
}

// S-0418: roles.<name>.schedule, for a role's kebab-case name, is a cron
// setting written into a roles block, read back as the role's schedule, and
// unset; it is listed last, and a value flai check refuses, as one that
// never comes round or a built-in role's, is refused naming the key.
func TestEditSettingsWritesARolesSchedule(t *testing.T) {
	const key = "roles.code-reviewer.schedule"
	if s, ok := SettingFor(key); !ok || s.Key != key || s.Kind != KindCron || !strings.Contains(s.Meaning, "code-reviewer") {
		t.Fatalf("%s: %+v, %v", key, s, ok)
	}
	for _, k := range []string{"roles.Reviewer.schedule", "roles..schedule", "roles.a.b.schedule"} {
		if _, ok := SettingFor(k); ok {
			t.Errorf("%s is a setting", k)
		}
	}
	if keys := settingKeys(); keys[len(keys)-1] != "roles.<name>.schedule" {
		t.Errorf("roles.<name>.schedule is not listed last: %v", keys)
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{key, "0 6 * * 1"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if sched, err := loaded(t, got).RoleSchedule("code-reviewer"); err != nil || sched == nil || sched.String() != "0 6 * * 1" {
		t.Errorf("read back: %v, %v\n%s", sched, err, got)
	}
	unset, err := EditSettings(got, nil, []string{key})
	if err != nil {
		t.Fatal(err)
	}
	if v := loaded(t, unset).Roles["code-reviewer"].Schedule; v != "" {
		t.Errorf("unset schedule still reads: %q", v)
	}
	for _, c := range []struct{ set, reason string }{
		{"roles.code-reviewer.schedule=0 0 31 2 *", "never comes round"},
		{"roles.planner.schedule=daily", "is not read"},
	} {
		k, v, _ := strings.Cut(c.set, "=")
		_, err := EditSettings([]byte(settingsFixture), []Assignment{{k, v}}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) {
			t.Errorf("%s: want a refusal, got %v", c.set, err)
			continue
		}
		if i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == k }); i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
			t.Errorf("%s: want %s: ...%s..., got %+v", c.set, k, c.reason, refused.Problems)
		}
	}
}

// ADR-0433: roles.delegate.after is written into the delegate's block, read
// back as its wait, and unset for its default, as its schedule is; a value
// flai check refuses, and after on another role, is refused naming the key,
// and the manifest file is left as it was.
func TestEditSettingsWritesTheDelegatesTimes(t *testing.T) {
	const after, schedule = "roles.delegate.after", "roles.delegate.schedule"
	if s, ok := SettingFor(after); !ok || s.Key != after || s.Kind != KindDuration || s.Default != "30m" || !strings.Contains(s.Meaning, "0 means no wait") {
		t.Errorf("%s: %+v, %v", after, s, ok)
	}
	if s, ok := SettingFor(schedule); !ok || s.Kind != KindCron || s.Default != "0 * * * *" || !strings.Contains(s.Meaning, "every hour") {
		t.Errorf("%s: %+v, %v", schedule, s, ok)
	}
	if s, ok := SettingFor("roles.reviewer.schedule"); !ok || s.Default != "" {
		t.Errorf("another role's schedule has a default: %+v, %v", s, ok)
	}
	if !slices.Contains(settingKeys(), after) {
		t.Errorf("%s is not among the keys a refusal lists: %v", after, settingKeys())
	}

	file := filepath.Join(t.TempDir(), File)
	if err := os.WriteFile(file, []byte(settingsFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	read := func() (string, time.Duration, string) {
		t.Helper()
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		m := loaded(t, data)
		d, err := m.DelegateAfter()
		if err != nil {
			t.Fatal(err)
		}
		s, err := m.RoleSchedule(DelegateRole)
		if err != nil {
			t.Fatal(err)
		}
		return string(data), d, s.String()
	}
	for _, c := range []struct {
		set      []Assignment
		unset    []string
		after    time.Duration
		schedule string
	}{
		{[]Assignment{{after, "45m"}, {schedule, "*/20 * * * *"}}, nil, 45 * time.Minute, "*/20 * * * *"},
		{[]Assignment{{after, "0"}}, nil, 0, "*/20 * * * *"},
		{nil, []string{after, schedule}, 30 * time.Minute, "0 * * * *"},
		{[]Assignment{{after, "2h"}}, nil, 2 * time.Hour, "0 * * * *"},
	} {
		if err := WriteSettings(file, c.set, c.unset); err != nil {
			t.Fatalf("set %v, unset %v: %v", c.set, c.unset, err)
		}
		if data, d, s := read(); d != c.after || s != c.schedule {
			t.Errorf("set %v, unset %v: after %v, schedule %q; want %v, %q\n%s", c.set, c.unset, d, s, c.after, c.schedule, data)
		}
	}

	before, _, _ := read()
	for _, c := range []struct{ key, value, reason string }{
		{after, "soon", "is not a duration"},
		{after, "-5m", "is negative"},
		{after, "", "is empty"},
		{schedule, "hourly", "has 1 fields, not five"},
		{"roles.reviewer.after", "30m", "is for the delegate alone; set roles.delegate.after instead"},
		{"roles.planner.after", "30m", "is for the delegate alone; set roles.delegate.after instead"},
		{"roles.Bad_Name.after", "30m", "is not a setting flai manifest set writes"},
	} {
		err := WriteSettings(file, []Assignment{{c.key, c.value}}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) {
			t.Errorf("%s=%s: want a refusal, got %v", c.key, c.value, err)
		} else if p := refused.Problems; len(p) != 1 || p[0].Field != c.key || !strings.Contains(p[0].Reason, c.reason) {
			t.Errorf("%s=%s: want %s: ...%s..., got %+v", c.key, c.value, c.key, c.reason, p)
		}
		if data, _, _ := read(); data != before {
			t.Errorf("%s=%s was refused but changed the manifest:\n%s", c.key, c.value, data)
		}
	}
}

// S-0420: roles.<name>.permissions.<p>, for a role's kebab-case name and a
// permission a role file may declare, is a boolean, or answer_threads a
// choice, written into the role's permissions block and read back as the
// role's permission; an answer mode flai check refuses, the orchestrator's,
// and confirm_after are refused naming the key, and a permission that is none
// is no setting. It is listed before roles.<name>.agent.
func TestEditSettingsWritesARolesPermission(t *testing.T) {
	const key = "roles.code-reviewer.permissions.publish"
	if s, ok := SettingFor(key); !ok || s.Key != key || s.Kind != KindBoolean || s.Default != "false" || !strings.Contains(s.Meaning, "code-reviewer") {
		t.Fatalf("%s: %+v, %v", key, s, ok)
	}
	if s, ok := SettingFor("roles.code-reviewer.permissions.answer_threads"); !ok || s.Kind != KindChoice || !slices.Equal(s.Values, AnswerModes) || s.Default != AnswerOff {
		t.Errorf("answer_threads: %+v, %v", s, ok)
	}
	for _, k := range []string{"roles.code-reviewer.permissions.fly", "roles.Reviewer.permissions.publish", "roles..permissions.publish", "roles.code-reviewer.permissions."} {
		if _, ok := SettingFor(k); ok {
			t.Errorf("%s is a setting", k)
		}
	}
	if keys := settingKeys(); !strings.HasPrefix(keys[len(keys)-3], "roles.<name>.permissions.<p>") {
		t.Errorf("roles.<name>.permissions.<p> is not listed before roles.<name>.agent: %v", keys)
	}
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{key, "true"}, {"roles.code-reviewer.permissions.answer_threads", "recommend"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m := loaded(t, got)
	if p := m.Roles["code-reviewer"].Permissions; !p.Allows(PermitPublish) || p.AnswerMode() != AnswerRecommend || p.Allows(PermitAcceptReviews) {
		t.Errorf("read back: %+v\n%s", p, got)
	}
	unset, err := EditSettings(got, nil, []string{key})
	if err != nil {
		t.Fatal(err)
	}
	if loaded(t, unset).Roles["code-reviewer"].Permissions.Allows(PermitPublish) {
		t.Errorf("unset permission still reads:\n%s", unset)
	}
	for _, c := range []struct{ set, reason string }{
		{"roles.code-reviewer.permissions.answer_threads=always", "is not a way of answering threads"},
		{"roles.orchestrator.permissions.publish=true", "set orchestration.permissions.publish instead"},
		{"roles.code-reviewer.permissions.confirm_after=1h", "confirms only the orchestrator's recommendations"},
		{"roles.code-reviewer.permissions.publish=yes", "is not true or false"},
	} {
		k, v, _ := strings.Cut(c.set, "=")
		_, err := EditSettings([]byte(settingsFixture), []Assignment{{k, v}}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) {
			t.Errorf("%s: want a refusal, got %v", c.set, err)
			continue
		}
		if i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return strings.HasPrefix(p.Field, k) }); i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
			t.Errorf("%s: want %s: ...%s..., got %+v", c.set, k, c.reason, refused.Problems)
		}
	}
}

// S-0420: a defined role's settings are its agent, the schedules its
// triggers name, and the permissions its file declares, each with its value
// in the manifest, a key named twice once; a built-in role has none here.
func TestRoleSettingValues(t *testing.T) {
	m := Manifest{Roles: map[string]RoleSettings{"reviewer": {Schedule: "daily", Permissions: Permissions{Publish: true}}},
		Analysis: Analysis{Schedule: "0 6 * * *"}}
	got := m.RoleSettingValues("reviewer", []string{"roles.reviewer.schedule", "analysis.schedule", "roles.reviewer.schedule"}, []string{PermitPublish, PermitAnswerThreads, "fly"})
	var keys []string
	for _, v := range got {
		keys = append(keys, fmt.Sprintf("%s=%v/%v", v.Key, v.Value, v.Set))
	}
	want := []string{"roles.reviewer.agent=<nil>/false", "roles.reviewer.schedule=daily/true", "analysis.schedule=0 6 * * */true",
		"roles.reviewer.permissions.publish=true/true", "roles.reviewer.permissions.answer_threads=<nil>/false"}
	if !slices.Equal(keys, want) {
		t.Errorf("got %v\nwant %v", keys, want)
	}
	if got := m.RoleSettingValues("planner", []string{"planning.schedule"}, nil); got != nil {
		t.Errorf("a built-in role's: %v", got)
	}
}

// ADR-0433: the delegate's settings list its wait right after its schedule,
// then its classes and no permission its file declares, each with its default
// and its value in the manifest, and no other role's list them.
func TestRoleSettingValuesOfTheDelegate(t *testing.T) {
	list := func(m Manifest, name string) []string {
		var out []string
		for _, v := range m.RoleSettingValues(name, []string{"roles." + name + ".schedule"}, []string{PermitPublish}) {
			out = append(out, fmt.Sprintf("%s=%v/%v default %q", v.Key, v.Value, v.Set, v.Default))
		}
		return out
	}
	set := Manifest{Roles: map[string]RoleSettings{"delegate": {Schedule: "daily", After: "1h"}}}
	var classes []string
	for _, class := range nineClasses {
		classes = append(classes, "roles.delegate.permissions."+class+`=<nil>/false default "true"`)
	}
	for _, c := range []struct {
		name string
		m    Manifest
		role string
		want []string
	}{
		{"unset", Manifest{}, "delegate", slices.Concat([]string{`roles.delegate.agent=<nil>/false default ""`, `roles.delegate.schedule=<nil>/false default "0 * * * *"`,
			`roles.delegate.after=<nil>/false default "30m"`}, classes)},
		{"set", set, "delegate", slices.Concat([]string{`roles.delegate.agent=<nil>/false default ""`, `roles.delegate.schedule=daily/true default "0 * * * *"`,
			`roles.delegate.after=1h/true default "30m"`}, classes)},
		{"another role", set, "reviewer", []string{`roles.reviewer.agent=<nil>/false default ""`, `roles.reviewer.schedule=<nil>/false default ""`,
			`roles.reviewer.permissions.publish=<nil>/false default "false"`}},
	} {
		if got := list(c.m, c.role); !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// S-0229: every value the catalog lists for a choice or a boolean, and every
// default, is one flai check accepts, and a value outside the list is one it
// refuses: the catalog and the validation cannot disagree.
func TestSettingsCatalogAgreesWithTheValidation(t *testing.T) {
	base := "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\n"
	// what a release policy needs beside it to be valid
	with := map[string][]Assignment{
		ReleaseThreshold: {{"orchestration.release.count", "1"}},
		ReleaseTheme:     {{"orchestration.release.epic", "E-0001"}},
	}
	seen := map[string]bool{}
	for _, s := range Settings() {
		if seen[s.Key] {
			t.Errorf("%s is in the catalog twice", s.Key)
		}
		seen[s.Key] = true
		if s.Meaning == "" {
			t.Errorf("%s has no meaning", s.Key)
		}
		if (strings.HasPrefix(s.Key, "orchestration.permissions.") || strings.HasPrefix(s.Key, "roles.assistant.permissions.")) != (s.Risk != "") {
			t.Errorf("%s: a permission, and only one, has a risk: %q", s.Key, s.Risk)
		}
		values := slices.Clone(s.Values)
		if s.Default != "" {
			values = append(values, s.Default)
		}
		for _, v := range values {
			set := append([]Assignment{{s.Key, v}}, with[v]...)
			if strings.HasPrefix(s.Key, "kluster.") && s.Key != "kluster.config" {
				// a kluster: block needs its config beside any other key
				set = append(set, Assignment{"kluster.config", "kluster.yaml"})
			}
			if _, err := EditSettings([]byte(base), set, nil); err != nil {
				t.Errorf("%s=%s is listed but refused: %v", s.Key, v, err)
			}
		}
		if s.Kind == KindChoice {
			if _, err := EditSettings([]byte(base), []Assignment{{s.Key, "none-of-these"}}, nil); err == nil {
				t.Errorf("%s=none-of-these is not listed but accepted", s.Key)
			}
		}
	}
	for _, name := range PermissionNames {
		if !seen["orchestration.permissions."+name] {
			t.Errorf("the permission %s is not in the catalog", name)
		}
	}
	// S-0970: the assistant's permissions are listed, and no other role's
	for _, name := range AssistantPermissions {
		if !seen[AssistantPermissionKey(name)] {
			t.Errorf("the assistant's permission %s is not in the catalog", name)
		}
	}
	if seen["planning.currency"] {
		t.Error("planning.currency is in the catalog")
	}
}

// S-0229: each setting's value in a manifest, and whether it is set.
func TestSettingValues(t *testing.T) {
	m := loaded(t, []byte(settingsFixture))
	got := map[string]SettingValue{}
	for _, v := range m.SettingValues() {
		got[v.Key] = v
	}
	if len(got) != len(Settings()) {
		t.Fatalf("%d values for %d settings", len(got), len(Settings()))
	}
	for key, want := range map[string]any{
		"planning.cycle":                             "168h",
		"orchestration.release.count":                5,
		"orchestration.permissions.promote_to_ready": true,
		"orchestration.policy":                       OrderFIFO,
	} {
		if v := got[key]; !v.Set || v.Value != want {
			t.Errorf("%s = %v (set %v), want %v", key, v.Value, v.Set, want)
		}
	}
	if a, ok := got["planning.agent"].Value.(*Agent); !ok || a.Model != "claude-sonnet-5" {
		t.Errorf("planning.agent = %v", got["planning.agent"].Value)
	}
	for _, key := range []string{"orchestration.permissions.publish", "planning.hour_rate", "analysis.schedule", "analysis.formula", "analysis.agent", "digest.schedule", "digest.compact_after", "acceptance.mode", "acceptance.forge", "acceptance.merge_method", "merge_queue.batch_max", "merge_queue.coalesce"} {
		if v := got[key]; v.Set || v.Value != nil {
			t.Errorf("%s is unset, got %v", key, v.Value)
		}
	}
	if d := got["planning.cycle"].Default; d != "168h" {
		t.Errorf("planning.cycle's default = %q, want 168h", d)
	}
	if d := got["planning.default_duration"].Default; d != "1h" {
		t.Errorf("planning.default_duration's default = %q, want 1h", d)
	}
	for key, want := range map[string]string{"digest.compact_after": "720h", "acceptance.mode": AcceptLocal, "acceptance.forge": ForgeGitHub, "acceptance.merge_method": MergeMerge, "merge_queue.batch_max": "4", "merge_queue.coalesce": "3m"} {
		if d := got[key].Default; d != want {
			t.Errorf("%s's default = %q, want %q", key, d, want)
		}
	}
}

// loaded is the manifest data as Load reads it.
func loaded(t *testing.T, data []byte) Manifest {
	t.Helper()
	file := filepath.Join(t.TempDir(), File)
	if err := os.WriteFile(file, data, 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// S-0273: tests is written from JSON as a block, one tier an item, read back
// as given, replaced whole where it is with its key's comment kept, and
// removed whole; [] writes a list of none.
func TestEditSettingsWritesTests(t *testing.T) {
	value := `[{"name":"unit","command":["go","test","-json","{packages}"],"dir":"flai","paths":["flai/**","!flai/testdata/**"],"format":"go-test-json","all_command":["go","test","-json","./..."]},{"name":"smoke","command":["scripts/smoke.sh"],"all_only":true}]`
	block := "tests:\n" +
		"  - name: unit\n" +
		"    command: [go, test, \"-json\", \"{packages}\"]\n" +
		"    dir: flai\n" +
		"    paths: [\"flai/**\", \"!flai/testdata/**\"]\n" +
		"    format: go-test-json\n" +
		"    all_command: [go, test, \"-json\", \"./...\"]\n" +
		"  - name: smoke\n" +
		"    command: [scripts/smoke.sh]\n" +
		"    all_only: true\n"
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"tests", value}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := settingsFixture + block; string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if len(m.Tests) != 2 || m.Tests[0].Format != FormatGoTestJSON || !m.Tests[1].AllOnly || m.Tests[0].Paths[1] != "!flai/testdata/**" {
		t.Errorf("reads back: %+v", m.Tests)
	}
	v := m.SettingValues()[slices.IndexFunc(m.SettingValues(), func(v SettingValue) bool { return v.Key == "tests" })]
	if tiers, ok := v.Value.([]TestTier); !v.Set || !ok || !sameTiers(tiers, m.Tests) {
		t.Errorf("tests' setting value = %+v", v)
	}

	// a list written with its items at the key's indent, and a comment, is
	// replaced whole, and the keys after it are kept
	before := settingsFixture + "tests: # cheapest first\n- name: old\n  command: [make, test]\n  paths: [src]\nflai:\n  minimum: 1.27.0\n"
	got, err = EditSettings([]byte(before), []Assignment{{"tests", `[{"name":"all","command":["make","check"],"all_only":true}]`}}, nil)
	want := settingsFixture + "tests: # cheapest first\n  - name: all\n    command: [make, check]\n    all_only: true\nflai:\n  minimum: 1.27.0\n"
	if err != nil || string(got) != want {
		t.Errorf("replace: %v\ngot:\n%s\nwant:\n%s", err, got, want)
	}

	got, err = EditSettings([]byte(before), []Assignment{{"tests", "[]"}}, nil)
	if want := settingsFixture + "tests: [] # cheapest first\nflai:\n  minimum: 1.27.0\n"; err != nil || string(got) != want {
		t.Errorf("none: %v\ngot:\n%s\nwant:\n%s", err, got, want)
	}
	if m := loaded(t, got); m.Tests == nil || len(m.Tests) != 0 {
		t.Errorf("tests: [] reads back as %#v", m.Tests)
	}

	got, err = EditSettings([]byte(before), nil, []string{"tests"})
	if want := settingsFixture + "flai:\n  minimum: 1.27.0\n"; err != nil || string(got) != want {
		t.Errorf("unset: %v\ngot:\n%s\nwant:\n%s", err, got, want)
	}
}

// tiersFixture is a manifest whose tests block holds comments of every kind:
// heading the list, after a value, inside a list over several lines, on a line
// of its own inside a tier and between tiers, and a field commented out at the
// end of a tier, the last one's included.
const tiersFixture = settingsFixture + `tests: # cheapest first
  # every tier runs from the root

  # formatting first
  - name: gofmt # fast
    command: [gofmt, "-l"]
    paths:
      - "src/**" # the code
      # the rest is generated
      - "!src/gen/**"
    # parallel: true
  # needs go.work
  - name: unit
    # -short, as the integration tier runs the rest
    command: [go, test, "-short"]   # seconds
    paths: ["go.work", "**/*.go"]
    format: plain # not json yet
    # parallel: true

  # last, since it is slow
  - name: smoke # minutes
    command: [scripts/smoke.sh]
    all_only: true
    # manual: true

  # - name: later
  #   command: [scripts/later.sh]
# the flai this needs
flai:
  minimum: 1.27.0
`

// S-0931: setting tests keeps the comments of each tier whose name is still in
// the list, with that tier, and those that head and end the list; a removed
// tier's go with it. The manifest reads back as the value given.
func TestEditSettingsKeepsTheCommentsOfTests(t *testing.T) {
	const (
		head = "tests: # cheapest first\n" +
			"  # every tier runs from the root\n" +
			"\n"
		gofmt = "  # formatting first\n" +
			"  - name: gofmt # fast\n" +
			"    command: [gofmt, \"-l\"]\n" +
			"    paths:\n" +
			"      - \"src/**\" # the code\n" +
			"      # the rest is generated\n" +
			"      - \"!src/gen/**\"\n" +
			"    # parallel: true\n"
		unit = "  # needs go.work\n" +
			"  - name: unit\n" +
			"    # -short, as the integration tier runs the rest\n" +
			"    command: [go, test, \"-short\"]   # seconds\n" +
			"    paths: [\"go.work\", \"**/*.go\"]\n" +
			"    format: plain # not json yet\n" +
			"    # parallel: true\n"
		smoke = "\n" +
			"  # last, since it is slow\n" +
			"  - name: smoke # minutes\n" +
			"    command: [scripts/smoke.sh]\n" +
			"    all_only: true\n" +
			"    # manual: true\n"
		tail = "\n" +
			"  # - name: later\n" +
			"  #   command: [scripts/later.sh]\n"
		rest = "# the flai this needs\nflai:\n  minimum: 1.27.0\n"
		foot = tail + rest
	)
	if settingsFixture+head+gofmt+unit+smoke+foot != tiersFixture {
		t.Fatal("the parts are not the fixture")
	}
	// swapped is s with old made new, which must be in it.
	swapped := func(s, old, new string) string {
		if !strings.Contains(s, old) {
			t.Fatalf("no %q in %q", old, s)
		}
		return strings.Replace(s, old, new, 1)
	}
	for _, c := range []struct {
		name string
		edit func(tiers []TestTier) []TestTier
		want string // the manifest's lines below the settings fixture
	}{
		{"the same tiers", func(tiers []TestTier) []TestTier { return tiers }, head + gofmt + unit + smoke + foot},
		{"a field changed, its comment after it", func(tiers []TestTier) []TestTier {
			tiers[1].Command = []string{"go", "test"}
			return tiers
		}, head + gofmt + swapped(unit, `[go, test, "-short"]   # seconds`, `[go, test]             # seconds`) + smoke + foot},
		{"a field of the dash's line changed and one added", func(tiers []TestTier) []TestTier {
			tiers[2].Suite = "slow"
			tiers[2].Manual = true
			return tiers
		}, head + gofmt + unit + swapped(smoke, "    all_only: true\n", "    suite: slow\n    all_only: true\n    manual: true\n") + foot},
		{"a list over several lines changed, its comments above it", func(tiers []TestTier) []TestTier {
			tiers[0].Paths = []string{"src/**"}
			return tiers
		}, head + swapped(gofmt, "    paths:\n      - \"src/**\" # the code\n      # the rest is generated\n      - \"!src/gen/**\"\n",
			"    # the code\n    # the rest is generated\n    paths: [\"src/**\"]\n") + unit + smoke + foot},
		{"a field removed, its comment left", func(tiers []TestTier) []TestTier {
			tiers[1].Format = ""
			return tiers
		}, head + gofmt + swapped(unit, "    format: plain # not json yet\n", "    # not json yet\n") + smoke + foot},
		{"a tier added between", func(tiers []TestTier) []TestTier {
			return slices.Insert(tiers, 1, TestTier{Name: "vet", Command: []string{"go", "vet"}, Paths: []string{"src"}})
		}, head + gofmt + "  - name: vet\n    command: [go, vet]\n    paths: [src]\n" + unit + smoke + foot},
		{"a tier added at the end", func(tiers []TestTier) []TestTier {
			return append(tiers, TestTier{Name: "vet", Command: []string{"go", "vet"}, Paths: []string{"src"}})
		}, head + gofmt + unit + smoke + "  - name: vet\n    command: [go, vet]\n    paths: [src]\n" + foot},
		{"the tiers reordered", func(tiers []TestTier) []TestTier {
			slices.Reverse(tiers)
			return tiers
		}, head + smoke + unit + gofmt + foot},
		{"the first tier removed", func(tiers []TestTier) []TestTier { return tiers[1:] }, head + unit + smoke + foot},
		{"a tier between removed", func(tiers []TestTier) []TestTier { return slices.Delete(tiers, 1, 2) }, head + gofmt + smoke + foot},
		{"the last tier removed", func(tiers []TestTier) []TestTier { return tiers[:2] }, head + gofmt + unit + foot},
		{"every tier removed", func([]TestTier) []TestTier { return []TestTier{} }, "tests: [] # cheapest first\n  # every tier runs from the root\n" + strings.TrimPrefix(foot, "\n")},
	} {
		t.Run(c.name, func(t *testing.T) {
			tiers := c.edit(loaded(t, []byte(tiersFixture)).Tests)
			value, err := json.Marshal(tiers)
			if err != nil {
				t.Fatal(err)
			}
			got, err := EditSettings([]byte(tiersFixture), []Assignment{{"tests", string(value)}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if want := settingsFixture + c.want; string(got) != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			if m := loaded(t, got); !sameTiers(m.Tests, tiers) {
				t.Errorf("reads back as %+v, want %+v", m.Tests, tiers)
			}
			if again, err := EditSettings(got, []Assignment{{"tests", string(value)}}, nil); err != nil || string(again) != string(got) {
				t.Errorf("set again: %v\ngot:\n%s\nwant:\n%s", err, again, got)
			}
		})
	}

	if got, err := EditSettings([]byte(tiersFixture), nil, []string{"tests"}); err != nil || string(got) != settingsFixture+rest {
		t.Errorf("unset: %v\n%s", err, got)
	}
}

// S-0931: a tests list laid out in another way than flai writes it keeps its
// comments too: its items at the key's indent, a dash alone on its line, a
// tier on one line, or the whole list in brackets.
func TestEditSettingsKeepsTheCommentsOfTestsLaidOutOtherwise(t *testing.T) {
	const value = `[{"name":"a","command":["x"],"paths":["p"]},{"name":"b","command":["y"],"all_only":true}]`
	for _, c := range []struct{ name, was, want string }{
		{
			"items at the key's indent",
			"tests:\n# of a\n- name: a # one\n  command: [x]\n  paths: [p]\n  # below a\n# of b\n- name: b\n  command: [y]\n  all_only: true\n  # below b\n# of flai\n",
			"tests:\n  # of a\n  - name: a # one\n    command: [x]\n    paths: [p]\n    # below a\n  # of b\n  - name: b\n    command: [y]\n    all_only: true\n    # below b\n# of flai\n",
		},
		{
			"a dash alone",
			"tests:\n  -\n    # of the command\n    command: [x]\n    name: a # one\n    paths: [p]\n  - # of b\n    name: b\n    command: [y]\n    all_only: true\n",
			"tests:\n  - name: a # one\n    # of the command\n    command: [x]\n    paths: [p]\n  # of b\n  - name: b\n    command: [y]\n    all_only: true\n",
		},
		{
			"a tier on one line",
			"tests:\n  # of a\n  - {name: a, command: [x], paths: [p]} # one\n  - {name: b, command: [y], all_only: true}\n",
			"tests:\n  # of a\n  - name: a\n    command: [x]\n    paths: [p]\n    # one\n  - name: b\n    command: [y]\n    all_only: true\n",
		},
		{
			"a list in brackets",
			"tests: [ # both\n    {name: a, command: [x], paths: [p]}, # one\n    {name: b, command: [y], all_only: true}\n  ]\n",
			"tests: # both\n  # one\n\n  - name: a\n    command: [x]\n    paths: [p]\n  - name: b\n    command: [y]\n    all_only: true\n",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			const foot = "flai:\n  minimum: 1.27.0\n"
			got, err := EditSettings([]byte(settingsFixture+c.was+foot), []Assignment{{"tests", value}}, nil)
			if want := settingsFixture + c.want + foot; err != nil || string(got) != want {
				t.Errorf("%v\ngot:\n%s\nwant:\n%s", err, got, want)
			}
		})
	}
}

// S-0342: a tier's covers is written as a list on one line and read back as
// given, and a list of tiers that differs only in it is not the same.
func TestEditSettingsWritesCovers(t *testing.T) {
	value := `[{"name":"short","command":["go","test","-short"],"paths":["**"]},{"name":"full","command":["go","test"],"paths":["**"],"covers":["short"]}]`
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"tests", value}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "tests:\n" +
		"  - name: short\n" +
		"    command: [go, test, \"-short\"]\n" +
		"    paths: [\"**\"]\n" +
		"  - name: full\n" +
		"    command: [go, test]\n" +
		"    paths: [\"**\"]\n" +
		"    covers: [short]\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if len(m.Tests) != 2 || m.Tests[0].Covers != nil || !slices.Equal(m.Tests[1].Covers, []string{"short"}) {
		t.Errorf("reads back: %+v", m.Tests)
	}
	uncovered := slices.Clone(m.Tests)
	uncovered[1].Covers = nil
	if sameTiers(m.Tests, uncovered) {
		t.Error("tiers that differ in covers are the same")
	}
}

// S-0405: a tier's queue is written, read back, and makes two tiers differ.
func TestEditSettingsWritesQueue(t *testing.T) {
	value := `[{"name":"smoke","command":["scripts/smoke.sh"],"paths":["**"],"all_only":true,"queue":true}]`
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"tests", value}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "tests:\n" +
		"  - name: smoke\n" +
		"    command: [scripts/smoke.sh]\n" +
		"    paths: [\"**\"]\n" +
		"    all_only: true\n" +
		"    queue: true\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if len(m.Tests) != 1 || !m.Tests[0].Queue {
		t.Errorf("reads back: %+v", m.Tests)
	}
	unqueued := slices.Clone(m.Tests)
	unqueued[0].Queue = false
	if sameTiers(m.Tests, unqueued) {
		t.Error("tiers that differ in queue are the same")
	}
}

// S-0548: a tier's manual is written, read back, and makes two tiers differ,
// and a manual tier needs no paths.
func TestEditSettingsWritesManual(t *testing.T) {
	value := `[{"name":"gateway","command":["scripts/gateway-smoke.sh"],"manual":true}]`
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"tests", value}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "tests:\n" +
		"  - name: gateway\n" +
		"    command: [scripts/gateway-smoke.sh]\n" +
		"    manual: true\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if len(m.Tests) != 1 || !m.Tests[0].Manual {
		t.Errorf("reads back: %+v", m.Tests)
	}
	automatic := slices.Clone(m.Tests)
	automatic[0].Manual = false
	if sameTiers(m.Tests, automatic) {
		t.Error("tiers that differ in manual are the same")
	}
}

// S-0610: a tier's parallel is written, read back, and makes two tiers
// differ.
func TestEditSettingsWritesParallel(t *testing.T) {
	value := `[{"name":"integration","command":["scripts/integration.sh"],"all_only":true,"parallel":true}]`
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"tests", value}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "tests:\n" +
		"  - name: integration\n" +
		"    command: [scripts/integration.sh]\n" +
		"    all_only: true\n" +
		"    parallel: true\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if len(m.Tests) != 1 || !m.Tests[0].Parallel {
		t.Errorf("reads back: %+v", m.Tests)
	}
	serial := slices.Clone(m.Tests)
	serial[0].Parallel = false
	if sameTiers(m.Tests, serial) {
		t.Error("tiers that differ in parallel are the same")
	}
}

// ADR-0312: a tier's suite is written, read back, and makes two tiers
// differ.
func TestEditSettingsWritesSuite(t *testing.T) {
	value := `[{"name":"go-test","command":["scripts/flai-test.sh"],"paths":["flai/**"],"format":"go-test-json","suite":"behavior"}]`
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"tests", value}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "tests:\n" +
		"  - name: go-test\n" +
		"    command: [scripts/flai-test.sh]\n" +
		"    paths: [\"flai/**\"]\n" +
		"    format: go-test-json\n" +
		"    suite: behavior\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if len(m.Tests) != 1 || m.Tests[0].Suite != "behavior" {
		t.Errorf("reads back: %+v", m.Tests)
	}
	unsuited := slices.Clone(m.Tests)
	unsuited[0].Suite = ""
	if sameTiers(m.Tests, unsuited) {
		t.Error("tiers that differ in suite are the same")
	}
}

// S-0273: a value that is not a list of tiers, and a tier the manifest's
// validation refuses, are refused with the field and the reason, and nothing
// is written.
func TestEditSettingsRefusesBadTests(t *testing.T) {
	for _, c := range []struct {
		name, value, field, reason string
	}{
		{"not a list", `{"name":"unit"}`, "tests", "is not a list of test tiers; write one as JSON"},
		{"not JSON", `[unit]`, "tests", "is not a list of test tiers"},
		{"an unknown field", `[{"name":"unit","command":["x"],"paths":["**"],"timeout":5}]`, "tests", "is not a list of test tiers"},
		{"a bad format", `[{"name":"unit","command":["x"],"paths":["**"],"format":"junit"}]`, "tests[0].format", `(tier "unit") "junit" is not a format flai reads`},
		{"no paths", `[{"name":"unit","command":["x"]}]`, "tests[0].paths", "is empty"},
		{"a name twice", `[{"name":"a","command":["x"],"paths":["**"]},{"name":"a","command":["y"],"paths":["**"]}]`, "tests[1].name", "is tests[0]'s name too"},
		// S-0547: when only beside queue.
		{"when without queue", `[{"name":"unit","command":["x"],"paths":["**"],"when":["flai/**"]}]`, "tests[0].when", `(tier "unit") is set on a tier without queue: true`},
	} {
		t.Run(c.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), File)
			if err := os.WriteFile(file, []byte(settingsFixture), 0o644); err != nil {
				t.Fatal(err)
			}
			err := WriteSettings(file, []Assignment{{"tests", c.value}}, nil)
			var refused *RefusedError
			if !errors.As(err, &refused) {
				t.Fatalf("want a refusal, got %v", err)
			}
			i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == c.field })
			if i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
				t.Errorf("want %s: ...%s..., got %+v", c.field, c.reason, refused.Problems)
			}
			if data, _ := os.ReadFile(file); string(data) != settingsFixture {
				t.Errorf("the file changed:\n%s", data)
			}
		})
	}
}

// componentsFixture is a manifest with comments and blank lines around its
// sub-projects, one of each kind the components key concerns.
const componentsFixture = `version: 1
name: demo
layout:
  design: design
  docs: docs
  wip: wip
projects:                 # the releasable components
  - name: api
    path: api
    kind: go
    tags: [cli]
  # the app
  - name: web             # the dashboard
    path: web
    kind: sveltekit
    tags: [dashboard]   # its tag

  - name: ui
    path: packages/ui
    kind: svelte
dashboard:
  port: 4242
`

// componentsFiles are the files the fixture's setup modules name.
var componentsFiles = fstest.MapFS{
	"web/src/app.css":         {Data: []byte("@import 'tailwindcss';\n")},
	"web/src/theme.css":       {Data: nil},
	"packages/ui/src/ui.css":  {Data: nil},
	"packages/ui/src/lib/x.y": {Data: nil},
}

// S-0437: EditComponents adds a sub-project's components key after its last
// line, replaces it whole keeping its comment, and removes it, and every
// other line, the order of the keys, and the comments stay as they were.
func TestEditComponents(t *testing.T) {
	webBlock := "    components:\n      include: [\"src/lib/**/*.svelte\", \"src/stories/*.svelte\"]\n      exclude: [\"src/lib/internal/**\"]\n      setup: src/app.css\n"
	withWeb := strings.Replace(componentsFixture, "    tags: [dashboard]   # its tag\n", "    tags: [dashboard]   # its tag\n"+webBlock, 1)
	commented := strings.Replace(withWeb, "    components:\n", "    components:           # the catalogue\n", 1)
	for _, c := range []struct {
		name, data, project string
		set                 *Components
		want                string
	}{
		{"added to a sub-project in the middle", componentsFixture, "web",
			&Components{Include: []string{"src/lib/**/*.svelte", "src/stories/*.svelte"}, Exclude: []string{"src/lib/internal/**"}, Setup: "src/app.css"},
			withWeb},
		{"added to the last sub-project", componentsFixture, "ui", &Components{Setup: "src/ui.css"},
			strings.Replace(componentsFixture, "    kind: svelte\n", "    kind: svelte\n    components:\n      setup: src/ui.css\n", 1)},
		{"replaced whole, its comment kept", commented, "web", &Components{Exclude: []string{"src/lib/x.svelte"}},
			strings.Replace(commented, webBlock[len("    components:\n"):], "      exclude: [src/lib/x.svelte]\n", 1)},
		{"removed", commented, "web", nil, componentsFixture},
		{"removed where there is none", componentsFixture, "ui", nil, componentsFixture},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := EditComponents([]byte(c.data), componentsFiles, c.project, c.set)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", out, c.want)
			}
			m := loaded(t, out)
			i := slices.IndexFunc(m.Projects, func(p Project) bool { return p.Name == c.project })
			if !sameComponents(m.Projects[i].Components, c.set) {
				t.Errorf("reads back as %+v, want %+v", m.Projects[i].Components, c.set)
			}
		})
	}
}

// S-0939: a sub-project's components keeps the comments of each field still
// in it, and is left as it was by the value it has, through EditComponents
// and EditProjects alike; so is its install key.
func TestEditComponentsKeepsItsComments(t *testing.T) {
	const (
		components = "    components:           # the catalogue\n" +
			"      # what it shows\n" +
			"      include: # globs\n" +
			"        - \"src/lib/**/*.svelte\" # ours\n" +
			"      exclude: [\"src/lib/internal/**\"]   # not shown\n" +
			"\n" +
			"      # its stylesheet\n" +
			"      setup: src/app.css # tailwind\n"
		install = "    install: # offline\n" +
			"      # as CI does\n" +
			"      command: [pnpm, install] # frozen\n" +
			"      paths: [package.json] # the lockfile too\n"
	)
	at := "    tags: [dashboard]   # its tag\n"
	with := func(keys string) string { return strings.Replace(componentsFixture, at, at+keys, 1) }
	include, exclude := []string{"src/lib/**/*.svelte"}, []string{"src/lib/internal/**"}
	for _, c := range []struct {
		name, data string
		set        *Components
		want       string
	}{
		{"the same", components, &Components{Include: include, Exclude: exclude, Setup: "src/app.css"}, components},
		{"a field changed", components, &Components{Include: include, Exclude: []string{"src/x.svelte"}, Setup: "src/app.css"},
			strings.Replace(components, "[\"src/lib/internal/**\"]   # not", "[src/x.svelte]            # not", 1)},
		{"a list over several lines changed", components, &Components{Include: []string{"src/*.svelte"}, Exclude: exclude, Setup: "src/app.css"},
			strings.Replace(components, "      include: # globs\n        - \"src/lib/**/*.svelte\" # ours\n", "      # ours\n      include: [\"src/*.svelte\"] # globs\n", 1)},
		{"a field removed", components, &Components{Include: include, Setup: "src/app.css"},
			strings.Replace(components, "      exclude: [\"src/lib/internal/**\"]   # not shown\n", "      # not shown\n", 1)},
		{"on one line, the same", "    components: {setup: src/app.css} # one\n", &Components{Setup: "src/app.css"}, "    components: {setup: src/app.css} # one\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := EditComponents([]byte(with(c.data)), componentsFiles, "web", c.set)
			if err != nil || string(out) != with(c.want) {
				t.Errorf("%v\ngot:\n%s\nwant:\n%s", err, out, with(c.want))
			}
			p := Project{Name: "web", Path: "web", Kind: "sveltekit", Tags: []string{"dashboard"}, Components: c.set}
			out, err = EditProjects([]byte(with(c.data)), nil, ProjectOp{Action: ProjectSet}, p)
			if err != nil || string(out) != with(c.want) {
				t.Errorf("through EditProjects: %v\ngot:\n%s\nwant:\n%s", err, out, with(c.want))
			}
		})
	}

	p := Project{Name: "web", Path: "web", Kind: "sveltekit", Tags: []string{"dashboard"}, Install: &Install{Command: []string{"pnpm", "install"}, Paths: []string{"package.json"}}}
	out, err := EditProjects([]byte(with(install)), nil, ProjectOp{Action: ProjectSet}, p)
	if err != nil || string(out) != with(install) {
		t.Errorf("the same install: %v\n%s", err, out)
	}
	p.Install.Command = []string{"npm", "ci"}
	out, err = EditProjects([]byte(with(install)), nil, ProjectOp{Action: ProjectSet}, p)
	if want := strings.Replace(install, "[pnpm, install] # frozen", "[npm, ci]       # frozen", 1); err != nil || string(out) != with(want) {
		t.Errorf("install changed: %v\n%s", err, out)
	}
}

// S-0939: a sub-project whose entry begins with another one-line key keeps
// its dash when the key is set to what it was.
func TestEditProjectsSetsAnEntryThatBeginsWithAnotherKey(t *testing.T) {
	data := "version: 1\nname: demo\nprojects:\n  - components: {setup: src/app.css} # one\n    name: web\n    path: web\n    kind: sveltekit\n"
	p := Project{Name: "web", Path: "site", Kind: "sveltekit", Components: &Components{Setup: "src/app.css"}}
	out, err := EditProjects([]byte(data), nil, ProjectOp{Action: ProjectSet}, p)
	if want := strings.Replace(data, "path: web", "path: site", 1); err != nil || string(out) != want {
		t.Errorf("%v\n%s", err, out)
	}
}

// S-0437: a sub-project's entry whose keys are written after a lone dash, or
// further in than two spaces, is edited at its own indent.
func TestEditComponentsKeepsTheEntrysIndent(t *testing.T) {
	data := "version: 1\nname: demo\nprojects:\n-   name: web\n    path: web\n    kind: sveltekit\n-\n  name: ui\n  path: ui\n  kind: svelte\n"
	out, err := EditComponents([]byte(data), nil, "ui", &Components{Include: []string{"lib/*.svelte"}})
	want := strings.Replace(data, "  kind: svelte\n", "  kind: svelte\n  components:\n    include: [\"lib/*.svelte\"]\n", 1)
	if err != nil || string(out) != want {
		t.Errorf("after a lone dash: %v\n%s", err, out)
	}
	out, err = EditComponents([]byte(data), nil, "web", &Components{Setup: "src/app.css"})
	want = strings.Replace(data, "    kind: sveltekit\n", "    kind: sveltekit\n    components:\n      setup: src/app.css\n", 1)
	if err != nil || string(out) != want {
		t.Errorf("further in: %v\n%s", err, out)
	}
}

// S-0437: EditComponents refuses what ComponentErrors finds in the manifest
// as it would be, with the field and the reason, an unknown sub-project, a
// key that sets nothing, and an entry it cannot edit, and SetComponents then
// writes nothing.
func TestEditComponentsRefuses(t *testing.T) {
	for _, c := range []struct {
		name, project string
		set           *Components
		field, reason string
	}{
		{"a glob that does not parse", "web", &Components{Include: []string{"src/[ab.svelte"}}, "projects[1].components.include", `(sub-project "web") pattern "src/[ab.svelte" is not a valid glob`},
		{"a setup that names no file", "web", &Components{Setup: "src/missing.css"}, "projects[1].components.setup", `(sub-project "web") "src/missing.css" names no file under web`},
		{"a setup under another sub-project", "ui", &Components{Setup: "../../web/src/app.css"}, "projects[2].components.setup", "leaves the sub-project"},
		{"an unsupported kind", "api", &Components{Setup: "main.go"}, "projects[0].components", `(sub-project "api") is set on a sub-project of kind "go"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := EditComponents([]byte(componentsFixture), componentsFiles, c.project, c.set)
			var refused *RefusedError
			if !errors.As(err, &refused) {
				t.Fatalf("want a refusal, got %v", err)
			}
			i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == c.field })
			if i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
				t.Errorf("want %s: ...%s..., got %+v", c.field, c.reason, refused.Problems)
			}
		})
	}
	for _, c := range []struct {
		name, data, project string
		set                 *Components
		want                string
	}{
		{"an unknown sub-project", componentsFixture, "nope", &Components{Setup: "x.css"}, `system-flow.yaml has no sub-project "nope"; name one of api, web, ui`},
		{"no sub-projects", "version: 1\nname: demo\n", "web", nil, `system-flow.yaml has no sub-project "web", and names none under projects`},
		{"nothing to set", componentsFixture, "web", &Components{}, `nothing to set for sub-project "web"'s components`},
		{"an entry on one line", "version: 1\nname: demo\nprojects:\n  - {name: web, path: web, kind: sveltekit}\n", "web", &Components{Setup: "x.css"}, "its entry under projects is written on one line"},
		{"projects on one line", "version: 1\nname: demo\nprojects: [{name: web, path: web, kind: sveltekit}]\n", "web", &Components{Setup: "x.css"}, "projects is written on one line"},
		{"an entry that begins with components", "version: 1\nname: demo\nprojects:\n  - components: {setup: x.css}\n    name: web\n    path: web\n    kind: sveltekit\n", "web", nil, "begins with components"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := EditComponents([]byte(c.data), nil, c.project, c.set); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("want ...%s..., got %v", c.want, err)
			}
		})
	}
	root := t.TempDir()
	file := filepath.Join(root, File)
	if err := os.WriteFile(file, []byte(componentsFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SetComponents(file, "web", &Components{Setup: "src/app.css"}); err == nil {
		t.Error("SetComponents wrote a setup that names no file under the manifest's folder")
	}
	if data, _ := os.ReadFile(file); string(data) != componentsFixture {
		t.Errorf("the file changed on a refusal:\n%s", data)
	}
	if err := os.MkdirAll(filepath.Join(root, "web", "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "web", "src", "app.css"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SetComponents(file, "web", &Components{Setup: "src/app.css"}); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(componentsFixture, "    tags: [dashboard]   # its tag\n", "    tags: [dashboard]   # its tag\n    components:\n      setup: src/app.css\n", 1)
	if data, _ := os.ReadFile(file); string(data) != want {
		t.Errorf("SetComponents wrote:\n%s", data)
	}
}

// S-0547: a queue tier's when is written after queue, read back, and makes
// two tiers differ.
func TestEditSettingsWritesWhen(t *testing.T) {
	value := `[{"name":"integration","command":["scripts/integration.sh"],"all_only":true,"queue":true,"when":["flai/internal/serve/**","!flai/internal/serve/testdata/**"]}]`
	got, err := EditSettings([]byte(settingsFixture), []Assignment{{"tests", value}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := settingsFixture + "tests:\n" +
		"  - name: integration\n" +
		"    command: [scripts/integration.sh]\n" +
		"    all_only: true\n" +
		"    queue: true\n" +
		"    when: [\"flai/internal/serve/**\", \"!flai/internal/serve/testdata/**\"]\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if len(m.Tests) != 1 || !slices.Equal(m.Tests[0].When, []string{"flai/internal/serve/**", "!flai/internal/serve/testdata/**"}) {
		t.Errorf("reads back: %+v", m.Tests)
	}
	again, err := EditSettings(got, []Assignment{{"tests", value}}, nil)
	if err != nil || string(again) != want {
		t.Errorf("setting the same tiers again: %v\n%s", err, again)
	}
	unwhen := slices.Clone(m.Tests)
	unwhen[0].When = []string{"flai/internal/serve/**"}
	if sameTiers(m.Tests, unwhen) {
		t.Error("tiers that differ in when are the same")
	}
}

// klusterFixture is a manifest with a kluster: block written by hand, with
// comments, and keys around it.
const klusterFixture = `version: 1
name: demo   # the project's name
key: d
layout:
  design: design
  docs: docs
  wip: wip
kluster:                          # the project's cluster
  config: integration/kluster.yaml   # its config
  timeout: 45m
claims:
  shared:
    - design/adrs   # shared
`

// S-0586: each key of the kluster: block is written, a command as a flow
// list, its comment kept, and every other byte of the file as it was; []
// unsets a command.
func TestEditSettingsWritesTheKlusterBlock(t *testing.T) {
	out, err := EditSettings([]byte(klusterFixture), []Assignment{
		{"kluster.deploy", `["scripts/kluster-deploy.sh", "--wait", "two words"]`},
		{"kluster.build", `["scripts/kluster-build.sh"]`},
		{"kluster.teardown", `["scripts/kluster-teardown.sh"]`},
		{"kluster.namespace", "shop"},
		{"kluster.timeout", "1h"},
		{"kluster.config", "kluster.yaml"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer(
		"  config: integration/kluster.yaml   # its config\n  timeout: 45m\n",
		"  config: kluster.yaml               # its config\n  timeout: 1h\n  deploy: [scripts/kluster-deploy.sh, \"--wait\", \"two words\"]\n  build: [scripts/kluster-build.sh]\n  teardown: [scripts/kluster-teardown.sh]\n  namespace: shop\n",
	).Replace(klusterFixture)
	if got, want := strings.Split(string(out), "\n"), strings.Split(want, "\n"); !slices.Equal(got, want) {
		for i := range max(len(got), len(want)) {
			if i >= len(got) || i >= len(want) || got[i] != want[i] {
				t.Fatalf("line %d differs:\ngot  %q\nwant %q\nwhole:\n%s", i+1, got[min(i, len(got)-1)], want[min(i, len(want)-1)], out)
			}
		}
	}
	path := filepath.Join(t.TempDir(), File)
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if k := m.Kluster; k == nil || !slices.Equal(k.Deploy, []string{"scripts/kluster-deploy.sh", "--wait", "two words"}) || k.Namespace != "shop" || k.Timeout != "1h" || k.Config != "kluster.yaml" {
		t.Errorf("reads back as %+v", m.Kluster)
	}

	unset, err := EditSettings(out, []Assignment{{"kluster.deploy", "[]"}}, []string{"kluster.build"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(unset), "deploy:") || strings.Contains(string(unset), "build:") || !strings.Contains(string(unset), "teardown: [scripts/kluster-teardown.sh]") {
		t.Errorf("[] and --unset remove the commands:\n%s", unset)
	}
}

// S-0939: a command keeps the layout it has, a block list an argument a line
// with the comments of each argument still in it, or a list on one line; the
// value it has leaves the manifest as it was.
func TestEditSettingsKeepsACommandsLayoutAndComments(t *testing.T) {
	const (
		key   = "kluster.deploy"
		block = "  deploy: # to the namespace\n" +
			"    # the script\n" +
			"    - scripts/kluster-deploy.sh # ours\n" +
			"    # its options\n" +
			"    - \"--wait\" # until ready\n" +
			"      # at most\n" +
			"    - --timeout\n" +
			"    - \"600\" # seconds\n"
		rest  = "  # then torn down\n  teardown: [scripts/kluster-teardown.sh]\n"
		value = `["scripts/kluster-deploy.sh","--wait","--timeout","600"]`
	)
	for _, c := range []struct{ name, was, value, want string }{
		{"the same block", block, value, block},
		{"an argument changed", block, `["scripts/kluster-deploy.sh","--wait","--timeout","900"]`,
			"  # seconds\n" + strings.Replace(block, "    - \"600\" # seconds\n", "    - \"900\"\n", 1)},
		{"an argument added", block, `["scripts/kluster-deploy.sh","-v","--wait","--timeout","600"]`,
			strings.Replace(block, "    # its options\n", "    - \"-v\"\n    # its options\n", 1)},
		{"arguments moved and removed", block, `["--wait","scripts/kluster-deploy.sh"]`,
			"  # seconds\n  deploy: # to the namespace\n    # its options\n    - \"--wait\" # until ready\n      # at most\n    # the script\n    - scripts/kluster-deploy.sh # ours\n"},
		{"every argument changed", block, `["x"]`,
			"  # the script\n  # ours\n  # its options\n  # until ready\n  # at most\n  # seconds\n  deploy: # to the namespace\n    - x\n"},
		{"an argument given twice", "  deploy:\n    - a # first\n    - b\n    - a # last\n", `["a","a","b"]`,
			"  deploy:\n    - a # first\n    - a # last\n    - b\n"},
		{"a block at the key's indent", "  deploy:\n  # all of it\n\n  - x # one\n  -   y\n", `["x","z"]`,
			"  deploy:\n  # all of it\n\n  - x # one\n  - z\n"},
		{"the same flow list", "  deploy: [ 'x',   y ]   # both\n", `["x","y"]`, "  deploy: [ 'x',   y ]   # both\n"},
		{"a flow list changed", "  deploy: [x, y]   # both\n", `["x","z"]`, "  deploy: [x, z]   # both\n"},
		{"the same flow list over lines", "  deploy: [ # both\n      x, # one\n      y]\n", `["x","y"]`, "  deploy: [ # both\n      x, # one\n      y]\n"},
		{"a flow list over lines changed", "  deploy: [ # both\n      x, # one\n      y]\n", `["x","z"]`, "  # one\n  deploy: [x, z] # both\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			at := "  timeout: 45m\n"
			with := func(deploy string) string { return strings.Replace(klusterFixture, at, at+deploy+rest, 1) }
			set := []Assignment{{key, c.value}}
			got, err := EditSettings([]byte(with(c.was)), set, nil)
			if err != nil || string(got) != with(c.want) {
				t.Fatalf("%v\ngot:\n%s\nwant:\n%s", err, got, with(c.want))
			}
			if again, err := EditSettings(got, set, nil); err != nil || string(again) != string(got) {
				t.Errorf("set again: %v\ngot:\n%s\nwant:\n%s", err, again, got)
			}
		})
	}
}

// S-0660, ADR-0292 §4: kluster.agent_namespaces is a whole number in the
// catalog with its default 2, written into the block, 0 included, read back
// as set, and unset to the block as it was.
func TestEditSettingsWritesKlusterAgentNamespaces(t *testing.T) {
	if s, ok := SettingFor("kluster.agent_namespaces"); !ok || s.Kind != KindNumber || !s.Whole || s.Default != "2" {
		t.Fatalf("kluster.agent_namespaces in the catalog: %+v, %v", s, ok)
	}
	value := func(m Manifest) SettingValue {
		t.Helper()
		for _, v := range m.SettingValues() {
			if v.Key == "kluster.agent_namespaces" {
				return v
			}
		}
		t.Fatal("kluster.agent_namespaces has no value")
		return SettingValue{}
	}
	if v := value(loaded(t, []byte(klusterFixture))); v.Set || v.Value != nil {
		t.Errorf("absent: %+v", v)
	}
	for _, n := range []string{"3", "0"} {
		out, err := EditSettings([]byte(klusterFixture), []Assignment{{"kluster.agent_namespaces", n}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if want := strings.Replace(klusterFixture, "  timeout: 45m\n", "  timeout: 45m\n  agent_namespaces: "+n+"\n", 1); string(out) != want {
			t.Fatalf("set %s:\n%s\nwant:\n%s", n, out, want)
		}
		m := loaded(t, out)
		if got := strconv.Itoa(m.KlusterAgentNamespaces()); got != n {
			t.Errorf("set %s reads %s", n, got)
		}
		if v := value(m); !v.Set || v.Value != m.KlusterAgentNamespaces() {
			t.Errorf("set %s: %+v", n, v)
		}
		unset, err := EditSettings(out, nil, []string{"kluster.agent_namespaces"})
		if err != nil {
			t.Fatal(err)
		}
		if string(unset) != klusterFixture {
			t.Errorf("unset %s:\n%s", n, unset)
		}
	}
}

// S-0595, ADR-0263: kluster.components is written as a block list, one
// component an item with its name and its build, reads back as given, and []
// removes it; a component that is not of its kind, or that the block's
// validation faults, is refused naming its field.
func TestEditSettingsWritesKlusterComponents(t *testing.T) {
	out, err := EditSettings([]byte(klusterFixture), []Assignment{
		{"kluster.components", `[{"name":"api","build":["scripts/build.sh","api"]},{"name":"web","build":["scripts/build.sh","two words"]}]`},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(klusterFixture, "  timeout: 45m\n",
		"  timeout: 45m\n  components:\n    - name: api\n      build: [scripts/build.sh, api]\n    - name: web\n      build: [scripts/build.sh, \"two words\"]\n", 1)
	if string(out) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
	path := filepath.Join(t.TempDir(), File)
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	wantList := []KlusterComponent{{Name: "api", Build: []string{"scripts/build.sh", "api"}}, {Name: "web", Build: []string{"scripts/build.sh", "two words"}}}
	if m.Kluster == nil || !sameComponentList(m.Kluster.Components, wantList) {
		t.Errorf("reads back as %+v", m.Kluster)
	}

	again, err := EditSettings(out, []Assignment{{"kluster.components", `[{"name":"api","build":["scripts/build.sh"]}]`}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(klusterFixture, "  timeout: 45m\n", "  timeout: 45m\n  components:\n    - name: api\n      build: [scripts/build.sh]\n", 1); string(again) != want {
		t.Errorf("a second write replaces the list:\n%s", again)
	}

	unset, err := EditSettings(out, []Assignment{{"kluster.components", "[]"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(unset) != klusterFixture {
		t.Errorf("[] removes the list:\n%s", unset)
	}

	for _, c := range []struct {
		name, value, field, want string
	}{
		{"not a list", `{"name":"api"}`, "kluster.components", "is not a list of components"},
		{"unknown key", `[{"name":"api","build":["b.sh"],"image":"x"}]`, "kluster.components", "is not a list of components"},
		{"build not a list", `[{"name":"api","build":"b.sh"}]`, "kluster.components", "is not a list of components"},
		{"name not a label", `[{"name":"API","build":["b.sh"]}]`, "kluster.components[1].name", "is not a DNS label"},
		{"no build", `[{"name":"api"}]`, "kluster.components[1].build", "is required"},
		{"repeated name", `[{"name":"api","build":["b.sh"]},{"name":"api","build":["c.sh"]}]`, "kluster.components[2].name", "is the name of kluster.components[1] too"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := EditSettings([]byte(klusterFixture), []Assignment{{"kluster.components", c.value}}, nil)
			var r *RefusedError
			if !errors.As(err, &r) {
				t.Fatalf("err = %v, want a refusal", err)
			}
			if !slices.ContainsFunc(r.Problems, func(p Problem) bool { return p.Field == c.field && strings.Contains(p.Reason, c.want) }) {
				t.Errorf("problems = %+v, want %s with %q", r.Problems, c.field, c.want)
			}
		})
	}
	withBuild := strings.Replace(klusterFixture, "  timeout: 45m\n", "  timeout: 45m\n  build: [scripts/build.sh]\n", 1)
	_, err = EditSettings([]byte(withBuild), []Assignment{{"kluster.components", `[{"name":"api","build":["b.sh"]}]`}}, nil)
	var r *RefusedError
	both := func(p Problem) bool {
		return p.Field == "kluster.components" && strings.Contains(p.Reason, "kluster.build are both set")
	}
	if !errors.As(err, &r) || !slices.ContainsFunc(r.Problems, both) {
		t.Errorf("components beside build: %v", err)
	}
	if _, err := EditSettings([]byte(withBuild), []Assignment{{"kluster.components", `[{"name":"api","build":["b.sh"]}]`}}, []string{"kluster.build"}); err != nil {
		t.Errorf("components with build unset in the same edit: %v", err)
	}
}

// S-0931: setting kluster.components keeps the comments of each component
// whose name is still in the list, as tests does its tiers'.
func TestEditSettingsKeepsTheCommentsOfKlusterComponents(t *testing.T) {
	const (
		head = "  components: # built in order\n"
		api  = "    # the API first\n" +
			"    - name: api # Go\n" +
			"      build: [scripts/build.sh, \"api\"] # slow\n" +
			"      # build: [make]\n"
		web = "    # needs the API's client\n" +
			"    - name: web\n" +
			"      build: [scripts/build.sh, web]\n" +
			"      # the last one's own\n"
		foot = "  # how long a job may take\n  timeout: 45m\n"
	)
	manifest := func(block string) string {
		return strings.Replace(klusterFixture, "  timeout: 45m\n", block+foot, 1)
	}
	for _, c := range []struct{ name, value, want string }{
		{"the same components", `[{"name":"api","build":["scripts/build.sh","api"]},{"name":"web","build":["scripts/build.sh","web"]}]`, head + api + web},
		{"a build changed", `[{"name":"api","build":["b.sh"]},{"name":"web","build":["scripts/build.sh","web"]}]`,
			head + strings.Replace(api, `[scripts/build.sh, "api"] # slow`, `[b.sh]                    # slow`, 1) + web},
		{"reordered", `[{"name":"web","build":["scripts/build.sh","web"]},{"name":"api","build":["scripts/build.sh","api"]}]`, head + web + api},
		{"one removed", `[{"name":"api","build":["scripts/build.sh","api"]}]`, head + api},
		{"none", `[]`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := EditSettings([]byte(manifest(head+api+web)), []Assignment{{"kluster.components", c.value}}, nil)
			if want := manifest(c.want); err != nil || string(got) != want {
				t.Errorf("%v\ngot:\n%s\nwant:\n%s", err, got, want)
			}
		})
	}
}

// S-0586: setting kluster.config on a manifest with no block adds one at the
// end, the rest of the file byte for byte as it was.
func TestEditSettingsAddsTheKlusterBlock(t *testing.T) {
	out, err := EditSettings([]byte(settingsFixture), []Assignment{{"kluster.config", "kluster.yaml"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := settingsFixture + "kluster:\n  config: kluster.yaml\n"; string(out) != want {
		t.Errorf("got:\n%s\nwant:\n%s", out, want)
	}
}

// S-0586: a kluster value of the wrong kind, or one the block's validation
// faults, is refused naming its field, and nothing is written.
func TestEditSettingsRefusesBadKlusterValues(t *testing.T) {
	for _, c := range []struct {
		name  string
		data  string
		set   []Assignment
		field string
		want  string
	}{
		{"command not a list", klusterFixture, []Assignment{{"kluster.deploy", "scripts/kluster-deploy.sh"}}, "kluster.deploy", "is not an argument list"},
		{"command not text", klusterFixture, []Assignment{{"kluster.deploy", `[{"a": 1}]`}}, "kluster.deploy", "is not an argument list"},
		{"command with no program", klusterFixture, []Assignment{{"kluster.build", `["", "--all"]`}}, "kluster.build", "has no program first"},
		{"namespace not a label", klusterFixture, []Assignment{{"kluster.namespace", "Auth_Star"}}, "kluster.namespace", "is not a DNS label"},
		{"namespace story form", klusterFixture, []Assignment{{"kluster.namespace", "s-0042"}}, "kluster.namespace", "has a story namespace's form"},
		{"timeout", klusterFixture, []Assignment{{"kluster.timeout", "soon"}}, "kluster.timeout", "is not a duration"},
		{"agent namespaces negative", klusterFixture, []Assignment{{"kluster.agent_namespaces", "-1"}}, "kluster.agent_namespaces", "-1 is not a whole number of 0 or more"},
		{"agent namespaces fraction", klusterFixture, []Assignment{{"kluster.agent_namespaces", "1.5"}}, "kluster.agent_namespaces", `"1.5" is not a whole number`},
		{"agent namespaces text", klusterFixture, []Assignment{{"kluster.agent_namespaces", "two"}}, "kluster.agent_namespaces", `"two" is not a whole number`},
		{"config outside", klusterFixture, []Assignment{{"kluster.config", "../kluster.yaml"}}, "kluster.config", "leaves the repository"},
		{"deploy with no block", settingsFixture, []Assignment{{"kluster.deploy", `["scripts/kluster-deploy.sh"]`}}, "kluster.config", "is required"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := EditSettings([]byte(c.data), c.set, nil)
			var r *RefusedError
			if !errors.As(err, &r) {
				t.Fatalf("err = %v, want a refusal", err)
			}
			if !slices.ContainsFunc(r.Problems, func(p Problem) bool { return p.Field == c.field && strings.Contains(p.Reason, c.want) }) {
				t.Errorf("problems = %+v, want %s with %q", r.Problems, c.field, c.want)
			}
		})
	}
}

// imageFixture is a manifest whose project agent names a layer and two build
// arguments, with comments on the agent's and the image's lines.
const imageFixture = `version: 1
name: demo
layout:
  design: d
  docs: docs
  wip: wip
agent:
  harness: claude-code   # the agents' harness
  image:                 # the project's layer
    layer: images/agent/Dockerfile
    args:
      PNPM_VERSION: "10.34.5"   # pinned for the dashboard
      GO_VERSION: 1.26.0
planning:
  cycle: 168h
`

// imageAgentOnly is imageFixture with an agent that names no image.
const imageAgentOnly = "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\nagent:\n  harness: claude-code   # the agents' harness\nplanning:\n  cycle: 168h\n"

// editedImage is EditSettings' output for data, failing the test on an error.
func editedImage(t *testing.T, data string, set []Assignment, unset []string) string {
	t.Helper()
	out, err := EditSettings([]byte(data), set, unset)
	if err != nil {
		t.Fatalf("set %v, unset %v: %v", set, unset, err)
	}
	return string(out)
}

// S-0839, I-0364: agent.image.layer and agent.image.args.<NAME> are text
// settings flai manifest set writes, resolved by pattern, and listed in a
// refusal before the roles' patterns; a name that could not be one key of
// agent.image.args is no setting.
func TestAgentImageSettingsResolve(t *testing.T) {
	for _, key := range []string{"agent.image.layer", "agent.image.args.GO_VERSION", "agent.image.args.go-version"} {
		if s, ok := SettingFor(key); !ok || s.Key != key || s.Kind != KindText || s.Meaning == "" {
			t.Errorf("%s: %+v, %v", key, s, ok)
		}
	}
	for _, key := range []string{"agent.image", "agent.image.args", "agent.image.args.", "agent.image.args.A.B", "agent.image.args.A:B", "agent.image.layers"} {
		if _, ok := SettingFor(key); ok {
			t.Errorf("%s is a setting", key)
		}
	}
	keys := settingKeys()
	layer, args := slices.Index(keys, "agent.image.layer"), slices.IndexFunc(keys, func(k string) bool { return strings.HasPrefix(k, "agent.image.args.<NAME>") })
	if layer < 0 || args != layer+1 || args >= len(keys)-3 {
		t.Errorf("the image keys are not listed before the roles' patterns: %v", keys)
	}
	_, err := EditSettings([]byte(imageFixture), []Assignment{{"agent.image.args.A.B", "1"}}, nil)
	var refused *RefusedError
	if !errors.As(err, &refused) || len(refused.Problems) != 1 || refused.Problems[0].Field != "agent.image.args.A.B" ||
		!strings.Contains(refused.Problems[0].Reason, "is not a setting flai manifest set writes") || !strings.Contains(refused.Problems[0].Reason, "agent.image.args.<NAME>") {
		t.Errorf("want agent.image.args.A.B refused naming the image keys, got %v", err)
	}
}

// S-0839, I-0364: an arg is written into args where they are, the others,
// their order, and the comments kept; into an image with a layer and no args;
// and, beside its layer, into an agent with no image or a manifest with no
// agent. Load reads each back.
func TestEditSettingsWritesAnImageArg(t *testing.T) {
	got := editedImage(t, imageFixture, []Assignment{{"agent.image.args.GO_VERSION", "1.27.0"}, {"agent.image.args.SHELLCHECK_VERSION", "v0.10.0"}}, nil)
	want := strings.Replace(imageFixture, "      GO_VERSION: 1.26.0\n", "      GO_VERSION: 1.27.0\n      SHELLCHECK_VERSION: v0.10.0\n", 1)
	if got != want {
		t.Errorf("into args:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if a := loaded(t, []byte(got)).Agent.Image.Args; a["GO_VERSION"] != "1.27.0" || a["SHELLCHECK_VERSION"] != "v0.10.0" || a["PNPM_VERSION"] != "10.34.5" || len(a) != 3 {
		t.Errorf("read back: %v", a)
	}

	layerOnly := strings.Replace(imageAgentOnly, "planning:", "  image:\n    layer: images/agent/Dockerfile   # the layer\nplanning:", 1)
	got = editedImage(t, layerOnly, []Assignment{{"agent.image.args.GO_VERSION", "1.26.0"}}, nil)
	want = strings.Replace(layerOnly, "# the layer\n", "# the layer\n    args:\n      GO_VERSION: 1.26.0\n", 1)
	if got != want {
		t.Errorf("into an image with no args:\ngot:\n%s\nwant:\n%s", got, want)
	}

	block := "  image:\n    layer: images/agent/Dockerfile\n    args:\n      GO_VERSION: 1.26.0\n"
	set := []Assignment{{"agent.image.layer", "images/agent/Dockerfile"}, {"agent.image.args.GO_VERSION", "1.26.0"}}
	if got = editedImage(t, imageAgentOnly, set, nil); got != strings.Replace(imageAgentOnly, "planning:", block+"planning:", 1) {
		t.Errorf("into an agent with no image:\n%s", got)
	}
	noAgent := strings.Replace(imageAgentOnly, "agent:\n  harness: claude-code   # the agents' harness\n", "", 1)
	if got = editedImage(t, noAgent, set, nil); got != noAgent+"agent:\n"+block {
		t.Errorf("into a manifest with no agent:\n%s", got)
	}
	if i := loaded(t, []byte(got)).Agent.Image; i == nil || i.Layer != "images/agent/Dockerfile" || i.Args["GO_VERSION"] != "1.26.0" {
		t.Errorf("read back: %+v", i)
	}
}

// S-0839: the layer is written in place, or into an agent with no image.
func TestEditSettingsWritesTheImageLayer(t *testing.T) {
	got := editedImage(t, imageFixture, []Assignment{{"agent.image.layer", "build/agent.Dockerfile"}}, nil)
	if want := strings.Replace(imageFixture, "    layer: images/agent/Dockerfile\n", "    layer: build/agent.Dockerfile\n", 1); got != want {
		t.Errorf("in place:\ngot:\n%s\nwant:\n%s", got, want)
	}
	got = editedImage(t, imageAgentOnly, []Assignment{{"agent.image.layer", "images/agent/Dockerfile"}}, nil)
	if want := strings.Replace(imageAgentOnly, "planning:", "  image:\n    layer: images/agent/Dockerfile\nplanning:", 1); got != want {
		t.Errorf("into an agent with no image:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if l := loaded(t, []byte(got)).Agent.Image.Layer; l != "images/agent/Dockerfile" {
		t.Errorf("read back: %q", l)
	}
}

// S-0839: unsetting an arg removes its line alone; the last arg takes args:
// with it, and the layer with no args left takes image:, so that what is
// left is valid; the layer while args remain is refused.
func TestEditSettingsUnsetsTheImage(t *testing.T) {
	got := editedImage(t, imageFixture, nil, []string{"agent.image.args.PNPM_VERSION"})
	if want := strings.Replace(imageFixture, "      PNPM_VERSION: \"10.34.5\"   # pinned for the dashboard\n", "", 1); got != want {
		t.Errorf("one arg:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if a := loaded(t, []byte(got)).Agent.Image.Args; len(a) != 1 || a["GO_VERSION"] != "1.26.0" {
		t.Errorf("read back: %v", a)
	}
	both := []string{"agent.image.args.PNPM_VERSION", "agent.image.args.GO_VERSION"}
	got = editedImage(t, imageFixture, nil, both)
	if want := strings.Replace(imageFixture, "    args:\n      PNPM_VERSION: \"10.34.5\"   # pinned for the dashboard\n      GO_VERSION: 1.26.0\n", "", 1); got != want {
		t.Errorf("every arg:\ngot:\n%s\nwant:\n%s", got, want)
	}
	got = editedImage(t, imageFixture, nil, append([]string{"agent.image.layer"}, both...))
	if got != imageAgentOnly {
		t.Errorf("the whole image:\ngot:\n%s\nwant:\n%s", got, imageAgentOnly)
	}
	if loaded(t, []byte(got)).Agent.Image != nil {
		t.Errorf("an image is left:\n%s", got)
	}
	if got := editedImage(t, imageAgentOnly, nil, []string{"agent.image.layer", "agent.image.args.GO_VERSION"}); got != imageAgentOnly {
		t.Errorf("unsetting what is not there changed the file:\n%s", got)
	}

	_, err := EditSettings([]byte(imageFixture), nil, []string{"agent.image.layer"})
	var refused *RefusedError
	if !errors.As(err, &refused) || !slices.ContainsFunc(refused.Problems, func(p Problem) bool {
		return p.Field == "agent" && strings.Contains(p.Reason, "image args name no layer to build; name its Dockerfile with agent.image.layer")
	}) {
		t.Errorf("want the layer's unset refused while args remain, got %v", err)
	}
}

// S-0839: what AgentImage's validation faults is refused naming the field and
// its reason, as is a value of more than one line, and nothing is written.
func TestEditSettingsRefusesBadImageValues(t *testing.T) {
	for _, c := range []struct {
		name  string
		data  string
		set   Assignment
		field string
		want  string
	}{
		{"BASE", imageFixture, Assignment{"agent.image.args.BASE", "alpine"}, "agent", "image args set BASE, which flai sets to the harness image it builds the layer over"},
		{"a name with a hyphen", imageFixture, Assignment{"agent.image.args.go-version", "1.26.0"}, "agent", `image args name "go-version" is not a Dockerfile ARG name such as GO_VERSION`},
		{"a name beginning with a digit", imageFixture, Assignment{"agent.image.args.1GO", "1.26.0"}, "agent", `image args name "1GO" is not a Dockerfile ARG name`},
		{"an arg with no layer", imageAgentOnly, Assignment{"agent.image.args.GO_VERSION", "1.26.0"}, "agent", "image args name no layer to build"},
		{"a value over lines", imageFixture, Assignment{"agent.image.args.GO_VERSION", "1.26.0\n1.27.0"}, "agent.image.args.GO_VERSION", "spans lines"},
		{"an empty value", imageFixture, Assignment{"agent.image.args.GO_VERSION", " "}, "agent.image.args.GO_VERSION", "is empty"},
		{"a layer outside", imageFixture, Assignment{"agent.image.layer", "../Dockerfile"}, "agent", `image layer "../Dockerfile" leaves the repository`},
		{"a layer not clean", imageFixture, Assignment{"agent.image.layer", "images//Dockerfile"}, "agent", `image layer "images//Dockerfile" is not a clean path`},
		{"an absolute layer", imageFixture, Assignment{"agent.image.layer", "/images/Dockerfile"}, "agent", "is an absolute path"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := EditSettings([]byte(c.data), []Assignment{c.set}, nil)
			var r *RefusedError
			if !errors.As(err, &r) || out != nil {
				t.Fatalf("err = %v, want a refusal and nothing written, got:\n%s", err, out)
			}
			if !slices.ContainsFunc(r.Problems, func(p Problem) bool { return p.Field == c.field && strings.Contains(p.Reason, c.want) }) {
				t.Errorf("problems = %+v, want %s with %q", r.Problems, c.field, c.want)
			}
		})
	}
}

// S-0839: a value YAML would read as a number is written quoted, so that it
// reads back as the string given; a version YAML reads as a string is plain.
func TestEditSettingsQuotesAnImageArgThatReadsAsANumber(t *testing.T) {
	for _, c := range []struct{ value, line string }{
		{"1.20", `      GO_VERSION: "1.20"`},
		{"10", `      GO_VERSION: "10"`},
		{"1.26.0", "      GO_VERSION: 1.26.0"},
	} {
		got := editedImage(t, imageFixture, []Assignment{{"agent.image.args.GO_VERSION", c.value}}, nil)
		if !strings.Contains(got, "\n"+c.line+"\n") {
			t.Errorf("%s: no line %q in:\n%s", c.value, c.line, got)
		}
		if v := loaded(t, []byte(got)).Agent.Image.Args["GO_VERSION"]; v != c.value {
			t.Errorf("%s: read back %q", c.value, v)
		}
	}
}

// ADR-0368: agent.auto_restarts is a whole number in the catalog that flai
// manifest set writes into the project's agent, beside what it names or into
// a new agent block, reads back, and unsets, removing the agent block it
// leaves empty.
func TestEditSettingsWritesAgentAutoRestarts(t *testing.T) {
	s, ok := SettingFor(AutoRestartsKey)
	if !ok || s.Kind != KindNumber || !s.Whole || s.Default != "" {
		t.Fatalf("agent.auto_restarts in the catalog: %+v, %v", s, ok)
	}
	if !slices.Contains(settingKeys(), AutoRestartsKey) {
		t.Errorf("a refusal does not list agent.auto_restarts: %v", settingKeys())
	}
	got := editedImage(t, imageAgentOnly, []Assignment{{AutoRestartsKey, "3"}}, nil)
	if want := strings.Replace(imageAgentOnly, "planning:", "  auto_restarts: 3\nplanning:", 1); got != want {
		t.Errorf("beside the harness:\ngot:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, []byte(got))
	if n := m.AutoRestarts(); n == nil || *n != 3 || m.Agent.Harness != "claude-code" {
		t.Errorf("read back: %+v", m.Agent)
	}
	i := slices.IndexFunc(m.SettingValues(), func(v SettingValue) bool { return v.Key == AutoRestartsKey })
	if i < 0 || !m.SettingValues()[i].Set || m.SettingValues()[i].Value != 3 {
		t.Errorf("its value: %+v", m.SettingValues())
	}
	got = editedImage(t, got, []Assignment{{AutoRestartsKey, "0"}}, nil)
	if n := loaded(t, []byte(got)).AutoRestarts(); n == nil || *n != 0 {
		t.Errorf("0 does not read back as 0, set:\n%s", got)
	}
	if got := editedImage(t, got, nil, []string{AutoRestartsKey}); got != imageAgentOnly {
		t.Errorf("unset:\ngot:\n%s\nwant:\n%s", got, imageAgentOnly)
	}

	bare := "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\n"
	got = editedImage(t, bare, []Assignment{{AutoRestartsKey, "1"}}, nil)
	if want := bare + "agent:\n  auto_restarts: 1\n"; got != want {
		t.Errorf("into a manifest with no agent:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if got := editedImage(t, got, nil, []string{AutoRestartsKey}); got != bare {
		t.Errorf("unset from an agent of only it:\ngot:\n%s\nwant:\n%s", got, bare)
	}
}

// ADR-0368: a negative agent.auto_restarts, a fraction, and a word are
// refused naming the key, and nothing is written.
func TestEditSettingsRefusesBadAgentAutoRestarts(t *testing.T) {
	for _, c := range []struct{ value, field, want string }{
		{"-1", "agent.auto_restarts", "-1 is not a whole number of 0 or more"},
		{"1.5", "agent.auto_restarts", `"1.5" is not a whole number`},
		{"two", "agent.auto_restarts", `"two" is not a whole number`},
	} {
		out, err := EditSettings([]byte(imageAgentOnly), []Assignment{{AutoRestartsKey, c.value}}, nil)
		var r *RefusedError
		if !errors.As(err, &r) || out != nil {
			t.Fatalf("%s: err = %v, want a refusal and nothing written, got:\n%s", c.value, err, out)
		}
		if !slices.ContainsFunc(r.Problems, func(p Problem) bool { return p.Field == c.field && strings.Contains(p.Reason, c.want) }) {
			t.Errorf("%s: problems = %+v, want %s with %q", c.value, r.Problems, c.field, c.want)
		}
	}
}

// ADR-0372 § 1: an agent naming a harness by a name with spaces and capitals
// is saved, written quoted, and reads back; so is a well-formed name flai
// has no adapter of, since which names a project has is the host's.
func TestEditSettingsSavesAHarnessName(t *testing.T) {
	for _, h := range []string{"Claude Code (Default)", "meclod"} {
		got := editedImage(t, settingsFixture, []Assignment{{"analysis.agent", `{"harness":"` + h + `"}`}}, nil)
		if m := loaded(t, []byte(got)); m.Analysis.Agent == nil || m.Analysis.Agent.Harness != h {
			t.Errorf("%s does not read back from:\n%s", h, got)
		}
	}
}

// ADR-0372 § 4: each agent block's enabled is a boolean of the catalog, on
// by default. false is written into its block, adding the blocks it needs,
// and reads back; true, or unset, removes it, and the blocks it alone kept,
// so nothing is written for on. roles.<name>.agent.enabled resolves by
// pattern, is listed in a refusal, and a
// built-in role's is refused as its roles.<name>.agent is.
func TestEditSettingsWritesAgentEnabled(t *testing.T) {
	bare := "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\n"
	// left is what turning it on again leaves: the blocks above the agent's,
	// which other keys of theirs may still need
	for _, c := range []struct{ key, written, left string }{
		{"agent.enabled", "agent:\n  enabled: false\n", ""},
		{"agent.roles.explore.enabled", "agent:\n  roles:\n    explore:\n      enabled: false\n", ""},
		{"agent.roles.verify.enabled", "agent:\n  roles:\n    verify:\n      enabled: false\n", ""},
		{"planning.agent.enabled", "planning:\n  agent:\n    enabled: false\n", "planning:\n"},
		{"orchestration.agent.enabled", "orchestration:\n  agent:\n    enabled: false\n", "orchestration:\n"},
		{"analysis.agent.enabled", "analysis:\n  agent:\n    enabled: false\n", "analysis:\n"},
		{"digest.agent.enabled", "digest:\n  agent:\n    enabled: false\n", "digest:\n"},
		{"assistant.agent.enabled", "assistant:\n  agent:\n    enabled: false\n", "assistant:\n"},
		{"roles.code-reviewer.agent.enabled", "roles:\n  code-reviewer:\n    agent:\n      enabled: false\n", "roles:\n  code-reviewer:\n"},
	} {
		s, ok := SettingFor(c.key)
		if !ok || s.Kind != KindBoolean || s.Default != "true" || !slices.Equal(s.Values, []string{"true", "false"}) || s.Meaning == "" {
			t.Errorf("%s in the catalog: %+v, %v", c.key, s, ok)
			continue
		}
		got := editedImage(t, bare, []Assignment{{c.key, "false"}}, nil)
		if got != bare+c.written {
			t.Errorf("%s=false:\ngot:\n%s\nwant:\n%s", c.key, got, bare+c.written)
		}
		m := loaded(t, []byte(got))
		var v SettingValue
		if strings.HasPrefix(c.key, "roles.") {
			v = m.valueOf(s)
		} else {
			v = m.SettingValues()[slices.IndexFunc(m.SettingValues(), func(v SettingValue) bool { return v.Key == c.key })]
		}
		if !v.Set || v.Value != false {
			t.Errorf("%s reads back as %+v", c.key, v)
		}
		parent, _ := strings.CutSuffix(c.key, ".enabled")
		var off bool
		switch {
		case strings.HasPrefix(c.key, "agent.roles."):
			role := strings.TrimPrefix(parent, "agent.roles.")
			off = !m.Agent.Roles[role].IsEnabled()
		default:
			off = slices.ContainsFunc(m.KeyedAgents(), func(k KeyedAgent) bool { return k.Key == parent && !k.Agent.IsEnabled() })
		}
		if !off {
			t.Errorf("%s=false: the block is on: %+v", c.key, m.KeyedAgents())
		}
		if back := editedImage(t, got, []Assignment{{c.key, "true"}}, nil); back != bare+c.left {
			t.Errorf("%s=true:\ngot:\n%s\nwant:\n%s", c.key, back, bare+c.left)
		}
		if back := editedImage(t, got, nil, []string{c.key}); back != bare+c.left {
			t.Errorf("%s unset:\ngot:\n%s\nwant:\n%s", c.key, back, bare+c.left)
		}
		if back := editedImage(t, bare, []Assignment{{c.key, "true"}}, nil); back != bare {
			t.Errorf("%s=true into a manifest without it writes:\n%s", c.key, back)
		}
	}

	// beside what the block says, true removes the key alone
	with := imageAgentOnly
	got := editedImage(t, with, []Assignment{{"agent.enabled", "false"}, {"agent.roles.verify.enabled", "false"}}, nil)
	want := strings.Replace(imageAgentOnly, "planning:", "  enabled: false\n  roles:\n    verify:\n      enabled: false\nplanning:", 1)
	if got != want {
		t.Errorf("beside the harness:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if back := editedImage(t, got, []Assignment{{"agent.enabled", "true"}}, []string{"agent.roles.verify.enabled"}); back != imageAgentOnly {
		t.Errorf("turned on beside the harness:\ngot:\n%s\nwant:\n%s", back, imageAgentOnly)
	}

	if !slices.Contains(settingKeys(), "roles.<name>.agent.enabled") {
		t.Errorf("a refusal does not list roles.<name>.agent.enabled: %v", settingKeys())
	}
	for _, k := range []string{"roles.Reviewer.agent.enabled", "roles..agent.enabled", "roles.reviewer.enabled"} {
		if _, ok := SettingFor(k); ok {
			t.Errorf("%s is a setting", k)
		}
	}
	_, err := EditSettings([]byte(bare), []Assignment{{"roles.planner.agent.enabled", "false"}}, nil)
	var refused *RefusedError
	if !errors.As(err, &refused) || !slices.ContainsFunc(refused.Problems, func(p Problem) bool {
		return p.Field == "roles.planner.agent" && strings.Contains(p.Reason, "is not read: the planner's agent is planning.agent")
	}) {
		t.Errorf("a built-in role's: %v", err)
	}
}

// ADR-0373 § 2: flai manifest set writes assistant.agent, which reads back
// as the assistant's agent over the project's, is listed with the project's
// agents, and is the agent RoleAgent gives the built-in role assistant; it
// refuses one that is not valid with the field and the reason. The
// assistant has no schedule: roles.assistant.schedule and
// roles.assistant.agent are refused, naming why.
func TestAssistantAgentSetting(t *testing.T) {
	base := "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\nagent:\n  harness: Fast\n  model: claude-opus-5\n"
	got, err := EditSettings([]byte(base), []Assignment{{"assistant.agent", `{"model":"claude-sonnet-5"}`}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got = []byte(editedImage(t, string(got), []Assignment{{"assistant.agent.enabled", "false"}}, nil))
	if want := base + "assistant:\n  agent:\n    model: claude-sonnet-5\n    enabled: false\n"; string(got) != want {
		t.Errorf("written:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if a := m.AssistantAgent(); a == nil || a.Model != "claude-sonnet-5" || a.Harness != "Fast" {
		t.Errorf("read back over the project's agent: %+v", a)
	}
	if a := m.RoleAgent("assistant"); a == nil || a.Model != "claude-sonnet-5" {
		t.Errorf("RoleAgent(assistant) = %+v", a)
	}
	if !BuiltinRole("assistant") {
		t.Error("the assistant is not a built-in role")
	}
	values := map[string]SettingValue{}
	for _, v := range m.SettingValues() {
		values[v.Key] = v
	}
	if a, ok := values["assistant.agent"].Value.(*Agent); !values["assistant.agent"].Set || !ok || a.Model != "claude-sonnet-5" {
		t.Errorf("assistant.agent = %+v", values["assistant.agent"])
	}
	if v := values["assistant.agent.enabled"]; !v.Set || v.Value != false {
		t.Errorf("assistant.agent.enabled = %+v", v)
	}
	if _, ok := SettingFor("assistant.schedule"); ok {
		t.Error("assistant.schedule is a setting; the assistant has no schedule")
	}
	i := slices.IndexFunc(m.KeyedAgents(), func(k KeyedAgent) bool { return k.Key == "assistant.agent" })
	if i < 0 || m.KeyedAgents()[i].Agent.IsEnabled() {
		t.Errorf("assistant.agent off among the project's agents: %+v", m.KeyedAgents())
	}
	if errs := m.settingsProblems(); len(errs) != 0 {
		t.Errorf("a valid assistant.agent: %v", errs)
	}

	_, err = EditSettings([]byte(base), []Assignment{{"assistant.agent", `{"harness":" Bad Harness"}`}}, nil)
	var refused *RefusedError
	if !errors.As(err, &refused) {
		t.Fatalf("want a refusal, got %v", err)
	}
	if i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == "assistant.agent" }); i < 0 || !strings.Contains(refused.Problems[i].Reason, "starts or ends with a space") {
		t.Errorf("refusal %+v", refused.Problems)
	}

	roles := Manifest{Roles: map[string]RoleSettings{"assistant": {Agent: &Agent{Model: "x"}, Schedule: "daily"}}}.RoleErrors()
	if len(roles) != 2 || !strings.Contains(roles[0], "roles.assistant.agent is not read: the assistant's agent is assistant.agent") ||
		!strings.Contains(roles[1], "roles.assistant.schedule is not read: the assistant has no schedule") {
		t.Errorf("a built-in assistant's roles.assistant settings: %q", roles)
	}
}

// ADR-0391 § 1: test_schedules.<tier> writes a manual tier's schedule into a
// test_schedules block added at the end, which reads back; a second entry
// joins it, and an empty value, as --unset, removes one entry and then the
// block it leaves empty. A schedule that does not parse, a tier that is not
// manual, and one tests does not have are refused naming the key, and a name
// that could not be one key of the block is no setting.
func TestEditSettingsWritesATestSchedule(t *testing.T) {
	const fixture = settingsFixture + `tests:
  - name: unit
    command: [scripts/test.sh]
    paths: ["**"]
  - name: gateway
    command: [scripts/gateway-smoke.sh]
    manual: true
  - name: race
    command: [go, test, -race, ./...]
    manual: true
`
	const key = "test_schedules.gateway"
	if s, ok := SettingFor(key); !ok || s.Key != key || s.Kind != KindCron || s.Default != "" || !strings.Contains(s.Meaning, "manual tier gateway") {
		t.Fatalf("%s: %+v, %v", key, s, ok)
	}
	for _, k := range []string{"test_schedules", "test_schedules.", "test_schedules.a.b", "test_schedules.go test"} {
		if _, ok := SettingFor(k); ok {
			t.Errorf("%s is a setting", k)
		}
	}
	if keys := settingKeys(); !slices.ContainsFunc(keys, func(k string) bool { return strings.HasPrefix(k, "test_schedules.<tier>") }) {
		t.Errorf("test_schedules.<tier> is not listed: %v", keys)
	}
	got, err := EditSettings([]byte(fixture), []Assignment{{key, "0 6 * * 1"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := fixture + "test_schedules:\n  gateway: \"0 6 * * 1\"\n"; string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	m := loaded(t, got)
	if v := m.TestSchedules["gateway"]; v != "0 6 * * 1" {
		t.Errorf("read back: %q", v)
	}
	if s, err := m.ManualSchedules(); err != nil || len(s) != 1 {
		t.Errorf("ManualSchedules read back: %v, %v", s, err)
	}

	both, err := EditSettings(got, []Assignment{{"test_schedules.race", "daily"}}, nil)
	if err != nil || string(both) != fixture+"test_schedules:\n  gateway: \"0 6 * * 1\"\n  race: daily\n" {
		t.Fatalf("a second entry: %v\n%s", err, both)
	}
	one, err := EditSettings(both, []Assignment{{key, ""}}, nil)
	if err != nil || string(one) != fixture+"test_schedules:\n  race: daily\n" {
		t.Fatalf("an empty value removes the entry: %v\n%s", err, one)
	}
	if _, ok := loaded(t, one).TestSchedules["gateway"]; ok {
		t.Error("the removed entry still reads")
	}
	none, err := EditSettings(one, nil, []string{"test_schedules.race"})
	if err != nil || string(none) != fixture {
		t.Fatalf("the last entry removed leaves the block out: %v\n%s", err, none)
	}

	for _, c := range []struct{ set, field, reason string }{
		{"test_schedules.gateway=0 6 * *", "test_schedules.gateway", "has 4 fields, not five"},
		{"test_schedules.unit=daily", "test_schedules.unit", "which is not manual"},
		{"test_schedules.lint=daily", "test_schedules.lint", "names no tier of tests"},
		{"test_schedules.a.b=daily", "test_schedules.a.b", "is not a setting flai manifest set writes"},
	} {
		k, v, _ := strings.Cut(c.set, "=")
		_, err := EditSettings([]byte(fixture), []Assignment{{k, v}}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) {
			t.Errorf("%s: want a refusal, got %v", c.set, err)
			continue
		}
		i := slices.IndexFunc(refused.Problems, func(p Problem) bool { return p.Field == c.field })
		if i < 0 || !strings.Contains(refused.Problems[i].Reason, c.reason) {
			t.Errorf("%s: want %s: ...%s..., got %+v", c.set, c.field, c.reason, refused.Problems)
		}
	}
}
