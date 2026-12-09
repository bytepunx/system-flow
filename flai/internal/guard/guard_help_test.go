package guard

import (
	"strings"
	"testing"
)

// I-0442, S-0919, ADR-0361: the guard passed over any flai command that held
// the word -h or --help as a request for help, so a sub-agent ran flai block
// T-1 --reason -h, which blocks the task, and a served agent named another
// author beside a -h given as a flag's value. A command asks for help only
// where -h or --help stands as a flag: not as the value of a flag that takes
// one, nor after --.
func TestASubAgentAsksForHelpOnlyWithAFlag(t *testing.T) {
	for _, c := range []string{
		"flai block --help",
		"flai -h move",
		"flai move T-1 done --help",
		"flai block T-1 --json -h",
		"flai --config c.json -h move S-1 done",
		"flai block T-1 --reason x -h",
	} {
		if why := g.Check(bash("verifier", c)); why != "" {
			t.Errorf("%q refused: %s", c, why)
		}
	}
	for _, c := range []string{
		"flai block T-1 --reason -h",
		"flai block T-1 --reason --help",
		"flai move S-1 done --by -h",
		"flai --by -h move S-1 done",
		"flai move S-1 done -- -h",
		"scripts/flai.sh block T-1 --reason -h",
	} {
		why := g.Check(bash("verifier", c))
		if !strings.Contains(why, "a sub-agent (verifier) cannot run") || !strings.Contains(why, "ADR-0060") {
			t.Errorf("%q: %q", c, why)
		}
	}
}

// ADR-0143's own-name rule passes over a request for help the same way.
func TestAServedAgentNamesAnotherBesideAHelpFlagsValue(t *testing.T) {
	for _, c := range []string{
		"flai thread reply TH-0001 allow --by alex -h",
		"flai -h thread reply TH-0001 allow --by alex",
		"flai thread reply TH-0001 allow --help --by alex",
	} {
		if why := storysAgent.Check(bash("", c)); why != "" {
			t.Errorf("%q refused: %s", c, why)
		}
	}
	for _, c := range []string{
		"flai thread reply TH-0001 allow --by alex --reason -h",
		"flai thread reply TH-0001 allow --by alex -- -h",
		"flai move S-0001 review --by alex --reason --help",
	} {
		if why := storysAgent.Check(bash("", c)); !strings.Contains(why, "ADR-0143") {
			t.Errorf("%q: %q", c, why)
		}
	}
}
