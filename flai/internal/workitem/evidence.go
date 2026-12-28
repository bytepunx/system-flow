package workitem

import (
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// Evidence is what showed a ticked criterion met (S-1064, ADR-0404): the
// commit, the files that meet it, and the test or check that shows it, or for
// a formula's instance the step's task. It names the criterion by its words,
// as a Waiver does, so that rewording the criterion ends it, and lives in the
// story's front matter, which no edit of the body reaches.
type Evidence struct {
	// Criterion is the words after the criterion's box.
	Criterion string `yaml:"criterion" json:"criterion"`
	// Commit is the commit's full hash, Files the paths from the repository
	// root that meet it, and Test the test or check that shows it, one line.
	Commit string   `yaml:"commit" json:"commit"`
	Files  []string `yaml:"files" json:"files"`
	Test   string   `yaml:"test" json:"test"`
	// Task is a task of a formula's instance that stands in place of Commit,
	// Files, and Test (ADR-0404 §5).
	Task string `yaml:"task" json:"task,omitempty"`
	// By and At are who ticked it and when.
	By string `yaml:"by" json:"by"`
	At string `yaml:"at" json:"at"`
}

// EvidenceOf is the evidence of the criterion with these words, nil when it
// has none.
func EvidenceOf(ev []Evidence, criterion string) *Evidence {
	i := slices.IndexFunc(ev, func(e Evidence) bool { return e.Criterion == criterion })
	if i < 0 {
		return nil
	}
	e := ev[i]
	e.Files = slices.Clone(e.Files)
	return &e
}

// LiveEvidence is ev without the entries whose words no ticked criterion of
// body has any more, so that unticking or rewording a criterion ends its
// evidence.
func LiveEvidence(ev []Evidence, body string) []Evidence {
	boxes := Boxes(body)
	var out []Evidence
	for _, e := range ev {
		if slices.ContainsFunc(boxes, func(b Box) bool { return b.Ticked && b.Text == e.Criterion }) {
			out = append(out, e)
		}
	}
	return out
}

// cloneEvidence copies ev and each entry's files.
func cloneEvidence(ev []Evidence) []Evidence {
	out := slices.Clone(ev)
	for i := range out {
		out[i].Files = slices.Clone(out[i].Files)
	}
	return out
}

// evidenceBlock is a story's evidence as front matter, "" without any.
func evidenceBlock(ev []Evidence) string {
	if len(ev) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("evidence:\n")
	for _, e := range ev {
		fmt.Fprintf(&b, "  - criterion: %s\n", Scalar(e.Criterion))
		writeString(&b, "    commit", e.Commit)
		if len(e.Files) > 0 {
			fmt.Fprintf(&b, "    files: %s\n", filesList(e.Files))
		}
		writeString(&b, "    test", e.Test)
		writeString(&b, "    task", e.Task)
		writeString(&b, "    by", e.By)
		writeTime(&b, "    at", e.At)
	}
	return b.String()
}

// filesList is files as a flow list, quoting a path with a comma, which a
// plain scalar of a flow list would end at.
func filesList(files []string) string {
	parts := make([]string, len(files))
	for i, f := range files {
		parts[i] = Scalar(f)
		if strings.Contains(f, ",") {
			parts[i] = strconv.Quote(f)
		}
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

var taskIDPattern = regexp.MustCompile(`^T-\d{3,}$`)

// EvidenceProblems are what is wrong with one entry, each phrase starting
// with key; formula says whether the story is a formula's instance, the only
// story whose entry may name a task.
func EvidenceProblems(key string, e Evidence, formula bool) []string {
	var errs []string
	if strings.TrimSpace(e.Criterion) == "" {
		errs = append(errs, key+".criterion is required: the words of the criterion ticked")
	}
	switch {
	case e.Task != "":
		if !taskIDPattern.MatchString(e.Task) {
			errs = append(errs, fmt.Sprintf("%s.task %q is not a task's ID like T-0001", key, e.Task))
		}
		if !formula {
			errs = append(errs, key+".task is only for a story with formula: name the commit, the files, and the test instead")
		}
		if e.Commit != "" || len(e.Files) > 0 || e.Test != "" {
			errs = append(errs, key+".task stands in place of the commit, the files, and the test: give the task or those, not both")
		}
	default:
		if strings.TrimSpace(e.Commit) == "" {
			errs = append(errs, key+".commit is required: the commit that meets the criterion")
		}
		if len(e.Files) == 0 {
			errs = append(errs, key+".files is required: the changed files that meet the criterion")
		}
		if strings.TrimSpace(e.Test) == "" {
			errs = append(errs, key+".test is required: the test or check that shows the criterion met")
		}
	}
	if strings.ContainsAny(e.Commit, " \t\r\n") {
		errs = append(errs, fmt.Sprintf("%s.commit %q is not one revision", key, e.Commit))
	}
	if strings.ContainsAny(e.Test, "\r\n") {
		errs = append(errs, key+".test is more than one line: write it as one")
	}
	for j, f := range e.Files {
		if p := filepath.ToSlash(f); strings.TrimSpace(f) == "" || path.IsAbs(p) || filepath.IsAbs(f) || slices.Contains(strings.Split(p, "/"), "..") {
			errs = append(errs, fmt.Sprintf("%s.files[%d] %q is not a path from the repository root", key, j, f))
		}
	}
	return append(errs, setByErrors(key, e.By, e.At)...)
}

// evidenceErrors are what is wrong with an item's evidence.
func evidenceErrors(it *Item) []string {
	if len(it.Evidence) == 0 {
		return nil
	}
	var errs []string
	if !Carries(it.Type, "evidence") {
		errs = append(errs, "evidence is for stories, and this is "+articled(it.Type))
	}
	for i, e := range it.Evidence {
		errs = append(errs, EvidenceProblems(fmt.Sprintf("evidence[%d]", i), e, it.Formula != "")...)
	}
	return errs
}

// TaskEvidenceRefusal is why a tick of story may not keep the entries, by
// criterion number, that name a task, "" when each names one of the story's
// tasks among items that is done or cancelled in wf (ADR-0404 §5), as the
// move holds it. The first criterion's in number order is named.
func TaskEvidenceRefusal(wf workflow.Workflow, items []*Item, story string, entries map[int]Evidence) string {
	tasks := Children(items, story)
	for _, n := range slices.Sorted(maps.Keys(entries)) {
		task := entries[n].Task
		if task == "" {
			continue
		}
		i := slices.IndexFunc(tasks, func(t *Item) bool { return t.ID == task })
		if i < 0 {
			return fmt.Sprintf("criterion %d's evidence names task %s, which is not one of %s's tasks: name the task of the criterion's step", n, task, story)
		}
		if k := wf.Kind(tasks[i].Status); k != workflow.KindAccepted && k != workflow.KindCancelled {
			return fmt.Sprintf("criterion %d's evidence names task %s, which is %s, not done or cancelled: tick the criterion once its step's task is done", n, task, tasks[i].Status)
		}
	}
	return ""
}

// NamesTask says whether any of entries names a task.
func NamesTask(entries map[int]Evidence) bool {
	for _, e := range entries {
		if e.Task != "" {
			return true
		}
	}
	return false
}
