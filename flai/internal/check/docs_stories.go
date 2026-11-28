package check

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// storyIDUpper is a story ID as flai writes it, S- and its digits, without
// the boundaries unstartedStoryIDs checks by hand.
var storyIDUpper = regexp.MustCompile(`S-\d{3,}`)

// docFence opens or closes a fenced code block, as topics reads one.
var docFence = regexp.MustCompile("^ {0,3}(```+|~~~+)")

// unstartedStories gives an advisory docs.unstarted-story on each line of
// path, a living design or docs file, that names a story in a state of the
// queue kind, backlog or ready on the baseline, outside fenced code and inline
// code spans: one per line and story (ADR-0324). Front matter is passed over,
// and so are archived stories and IDs no story has.
func (c *checker) unstartedStories(path, content string) {
	lines := strings.Split(content, "\n")
	start := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				start = i + 1
				break
			}
		}
	}
	rel := path
	if r, err := filepath.Rel(c.repo.Root, path); err == nil {
		rel = filepath.ToSlash(r)
	}
	fence := ""
	for i := start; i < len(lines); i++ {
		line := lines[i]
		if m := docFence.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				fence = m[1]
				continue
			case m[1][0] == fence[0] && len(m[1]) >= len(fence) && strings.TrimSpace(line[len(m[0]):]) == "":
				fence = ""
				continue
			}
		}
		if fence != "" {
			continue
		}
		seen := map[string]bool{}
		for _, id := range unstartedStoryIDs(withoutCodeSpans(line)) {
			st := c.named(id)
			if st == nil || st.Archived || st.Type != workitem.Story || seen[st.ID] || !c.inKind(st.Status, workflow.KindQueue) {
				continue
			}
			seen[st.ID] = true
			c.advise("docs.unstarted-story", path, i+1, "%s names %s, which is in %s: describe what is true now and leave a story's plan to the board, since a list of stories still to come is the line each later sibling rewrites (ADR-0324)",
				rel, st.ID, st.Status)
		}
	}
}

// unstartedStoryIDs are the story IDs on line as whole words: S- and its
// digits, with no letter, digit, underscore, or hyphen before and no letter,
// digit, or underscore after. A hyphen after is allowed, as in a story file's
// name.
func unstartedStoryIDs(line string) []string {
	var out []string
	for _, loc := range storyIDUpper.FindAllStringIndex(line, -1) {
		if loc[0] > 0 && idChar(line[loc[0]-1], true) {
			continue
		}
		if loc[1] < len(line) && idChar(line[loc[1]], false) {
			continue
		}
		out = append(out, line[loc[0]:loc[1]])
	}
	return out
}

// idChar reports whether b joins an ID to the word beside it: a letter, a
// digit, or an underscore, and, before the ID, a hyphen.
func idChar(b byte, before bool) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || before && b == '-'
}

// withoutCodeSpans is line with each inline code span blanked: a run of
// backticks up to the next run of the same length. A run that no such run
// closes is literal text.
func withoutCodeSpans(line string) string {
	if !strings.Contains(line, "`") {
		return line
	}
	b := []byte(line)
	for i := 0; i < len(b); {
		if b[i] != '`' {
			i++
			continue
		}
		n := runLength(b, i)
		end := -1
		for j := i + n; j < len(b); {
			if b[j] != '`' {
				j++
				continue
			}
			m := runLength(b, j)
			if m == n {
				end = j + m
				break
			}
			j += m
		}
		if end < 0 {
			i += n
			continue
		}
		for k := i; k < end; k++ {
			b[k] = ' '
		}
		i = end
	}
	return string(b)
}

// runLength is the length of the run of backticks in b at i.
func runLength(b []byte, i int) int {
	n := 0
	for i+n < len(b) && b[i+n] == '`' {
		n++
	}
	return n
}
