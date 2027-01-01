package preferences

import (
	"os"
	"testing"
)

// S-1139 criteria 1 and 2: this repository's record reads without a problem
// and holds the entries ADR-0433 §9 starts it with. Each may be struck since,
// so the test asks only that its number still leads to it.
func TestThisRepositorysRecord(t *testing.T) {
	data, err := os.ReadFile("../../../design/system/" + File)
	if err != nil {
		t.Fatal(err)
	}
	rec := Parse(string(data))
	for _, p := range rec.Problems {
		t.Errorf("%s: %s", File, p)
	}
	if len(rec.Secrets) != 0 {
		t.Errorf("%s holds the shape of a secret: %+v", File, rec.Secrets)
	}
	for _, id := range []string{"P-01", "P-02", "P-03", "P-04", "P-05", "P-06"} {
		if _, ok := rec.Find(id); !ok {
			t.Errorf("%s holds no %s, neither among those that apply nor among the struck", File, id)
		}
	}
}
