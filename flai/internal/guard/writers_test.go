package guard

import (
	"slices"
	"strings"
	"testing"
)

// I-0479, ADR-0414 § 4: writes finds the files of the programs that write by
// a flag, an operand's place, or default, each flag read as the program reads
// it, apart, glued, in a cluster, or written shorter; a form that only reads
// writes none, and a flag whose value is missing is read without a panic.
func TestWritesFindsWhatAProgramWritesByAFlag(t *testing.T) {
	gr := withScripts(g, map[string]string{"w.sed": "/x/w out\n", "r.sed": "s/a/b/\n"})
	gr.Tracked = func(name string) bool { return name == "sub/Makefile" || name == "ci.mk" }
	for _, c := range []struct {
		line string
		want []string
	}{
		{"curl -sS https://x/a | jq .", nil},
		{"curl -o f https://x", []string{"f"}},
		{"curl -sSLof https://x", []string{"f"}},
		{"curl --output=f https://x", []string{"f"}},
		{"curl --outp f https://x", []string{"f"}},
		{"curl -o - https://x", nil},
		{"curl -O https://x/f", []string{"."}},
		{"curl -sLO --output-dir d https://x/f", []string{"d"}},
		{"curl --remote-name-all --output-dir /tmp/d -o f https://x/f", []string{"/tmp/d/f", "/tmp/d"}},
		{"curl -D h -c jar --trace t --trace-ascii a --stderr e https://x", []string{"h", "jar", "t", "a", "e"}},
		{"curl -D - --trace % https://x", nil},
		{"curl -K conf", []string{configNames}},
		{"curl -w '%{http_code}' https://x", nil},
		{"curl -w '%output{f}x' https://x", []string{urlNames}},
		{"curl -H 'a: -o' -d '-O' https://x", nil},
		{"curl -o", nil},
		{"wget https://x/f", []string{"."}},
		{"wget -qO- https://x", nil},
		{"wget -O - https://x", nil},
		{"wget -O f https://x", []string{"f"}},
		{"wget -P d https://x", []string{"d"}},
		{"wget -nv --directory-prefix=d -o log https://x", []string{"log", "d"}},
		{"wget --spider https://x", nil},
		{"wget -e robots=off --spider https://x", []string{configNames}},
		{"wget --version", nil},
		{"tar czf a.tgz d", []string{"a.tgz"}},
		{"tar -czf a.tgz d", []string{"a.tgz"}},
		{"tar -c -f a.tgz -C /x d", []string{"a.tgz"}},
		{"tar --create --file=a.tgz d", []string{"a.tgz"}},
		{"tar rf a.tar d", []string{"a.tar"}},
		{"tar -cf - d", nil},
		{"tar xzf a.tgz", []string{"."}},
		{"tar -xzf a.tgz -C /tmp/x", []string{"/tmp/x"}},
		{"tar xzfC a.tgz /tmp/x", []string{"/tmp/x"}},
		{"tar -xf a.tgz -C /tmp/x -C y", []string{"/tmp/x", "/tmp/x/y"}},
		{"tar -xOf a.tgz f", nil},
		{"tar -xPf a.tgz -C /tmp/x", []string{"the files the archive names", "/tmp/x"}},
		{"tar -xf a.tgz -C /tmp/x --to-command=sh", []string{"/tmp/x", commandNames}},
		{"tar -tzf x.tgz", nil},
		{"tar tf x.tgz", nil},
		{"tar -czf /tmp/a.tgz --remove-files d", []string{"/tmp/a.tgz", "the files it archives"}},
		{"tar xf", []string{"."}},
		{"tar", nil},
		{"unzip a.zip", []string{"."}},
		{"unzip -q a.zip -d /tmp/x", []string{"/tmp/x"}},
		{"unzip -l a.zip", nil},
		{"unzip -p a.zip f", nil},
		{"zip -r a.zip d", []string{"a.zip"}},
		{"zip -m a.zip d", []string{"a.zip", "d"}},
		{"zip -r - d", nil},
		{"gzip f", []string{"f"}},
		{"gzip -dc x.gz", nil},
		{"gzip -9k f", []string{"f"}},
		{"gunzip f.gz", []string{"f.gz"}},
		{"gzip -t f.gz", nil},
		{"xz -T0 f", []string{"f"}},
		{"bzip2 --stdout f", nil},
		{"zstd -d f.zst -o out", []string{"out"}},
		{"gzip", nil},
		{"rsync -a --exclude .git src/ dst/", []string{"dst/"}},
		{"rsync -an src/ dst/", nil},
		{"rsync -a src/ host:dst/", nil},
		{"rsync -a --remove-source-files src/ /tmp/x", []string{"src/", "/tmp/x"}},
		{"rsync src/", nil},
		{"scp -P 22 host:f .", []string{"."}},
		{"scp f host:g", nil},
		{"split -l 5 f", []string{"."}},
		{"split -b1M f /tmp/part-", []string{"/tmp/part-"}},
		{"split --filter='cat > f' x", []string{commandNames}},
		{"csplit f /x/", []string{"."}},
		{"csplit -f /tmp/p f /x/", []string{"/tmp/p"}},
		{"sort x", nil},
		{"sort -k1,1 -t, x", nil},
		{"sort -uo f x", []string{"f"}},
		{"sort --output=f x", []string{"f"}},
		{"uniq -c x", nil},
		{"uniq -f 1 x out", []string{"out"}},
		{"yq '.a' f", nil},
		{"yq -i '.a=1' f", []string{"f"}},
		{"yq eval -i '.a=1' f", []string{"f"}},
		{"ruby -i.bak -pe 'x' f", []string{"f"}},
		{"ruby -ne 'print' f", nil},
		{"gawk -i inplace '{print}' f", []string{"f"}},
		{"gawk -i lib '{print}' f", nil},
		{"vim -es -c wq f", []string{"f", editorNames}},
		{"ed -s f", []string{"f"}},
		{"ex", []string{editorNames}},
		{"vim --version", nil},
		{"grep x f | sponge f", []string{"f"}},
		{"shred -n 3 f", []string{"f"}},
		{"unlink f", []string{"f"}},
		{"mkfifo -m 600 p", []string{"p"}},
		{"link a b", []string{"a", "b"}},
		{"git diff --output=d.patch", []string{"d.patch"}},
		{"git -C x log --output d.patch", []string{"d.patch"}},
		{"git diff --stat", nil},
		{"find . -name x -delete", []string{"."}},
		{"find -L a b -type f -delete", []string{"a", "b"}},
		{"find /tmp/x -fprint out", []string{"out"}},
		{"find . -name '*.go'", nil},
		{"/usr/bin/time -o t ls", []string{"t"}},
		{"find . | xargs rm -f", []string{xargsNames}},
		{"ls | xargs -n 1 sed -i s/a/b/", []string{xargsNames}},
		{"ls | xargs cp -t /tmp/x", []string{"/tmp/x"}},
		{"ls | xargs -I{} cp {} /tmp/x/", []string{"/tmp/x/"}},
		{"ls | xargs wc -l", nil},
		{"rm $(cat list)", []string{madeName}},
		{`sed -i s/a/b/ "$(cat list)"`, []string{madeName}},
		{"cp a $(cat to)", []string{madeName}},
		{"echo x > $(cat to)", []string{madeName}},
		{`tee "$(cat to)"`, []string{madeName}},
		{"cat a > `cat to`", []string{madeName}},
		{"mkdir -p /tmp/x-$(date +%s)", []string{"/tmp/x-"}},
		{"grep x $(git ls-files)", nil},
		{"make test", nil},
		{"make -C sub test", nil},
		{"make -f ci.mk", nil},
		{"make -f /tmp/m", []string{"the files the makefile /tmp/m, which git does not track, may write"}},
		{"make -C /tmp/d", []string{"the files the makefile in /tmp/d, which git does not track, may write"}},
		{"make --eval 'x: ; rm y'", []string{"the files the rules --eval gives it may write"}},
		{"sed -f r.sed x", nil},
		{"sed -f w.sed x", []string{"out"}},
		{"sed -f no.sed x", []string{"the files the sed script no.sed, which the guard cannot read, may write"}},
		{"sed --sandbox 'w f' x", nil},
	} {
		var got []string
		for _, s := range parse(c.line) {
			got = append(got, gr.writes(s)...)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q writes %q, want %q", c.line, got, c.want)
		}
	}
}

// ADR-0414 § 4: every program writers reads takes any flag last, with no
// value, without a panic.
func TestWritersReadAFlagWithNoValue(t *testing.T) {
	for name, reads := range writers {
		for _, rest := range [][]string{nil, {"-"}, {"--"}, {""}, {"-o"}, {"-f"}, {"-C"}, {"--output"}, {"--file"}, {"--out="}, {"-d", "x"}} {
			_ = reads(rest)
			_ = g.writes(simple{args: append([]string{name}, rest...)})
		}
	}
	for _, name := range []string{"sed", "make", "gawk", "git", "find"} {
		for _, flag := range []string{"-e", "-f", "-C", "-i", "-fprint", "-delete", "--output", "-exec"} {
			_ = g.writes(simple{args: []string{name, flag}})
		}
	}
}

// I-0479, ADR-0414 § 4: a sed script's w and W commands and its s commands' w
// flags name files, and e runs a command; the same letters in a pattern, a
// replacement, a label, or text are none, and what cannot be read on is a
// command only when such a letter is left.
func TestSedWritesReadsTheScript(t *testing.T) {
	for _, c := range []struct {
		script string
		files  []string
		runs   bool
	}{
		{"/w/p", nil, false},
		{"s/w/e/g", nil, false},
		{"s/a/b/w out", []string{"out"}, false},
		{"s/a/b/gpw out\np", []string{"out"}, false},
		{"s|a/b|w x|", nil, false},
		{"s/[/w]/w/;p", nil, false},
		{"s/[]/]w x/y/", nil, false},
		{`s/a\/w b/c/`, nil, false},
		{"w out", []string{"out"}, false},
		{"/x/,/y/ w out", []string{"out"}, false},
		{"$!W out", []string{"out"}, false},
		{"1~2w /dev/stdout", []string{"/dev/stdout"}, false},
		{`\,x,Iw out`, []string{"out"}, false},
		{"{p;w out\n}", []string{"out"}, false},
		{"/a/{s/b/c/;d}", nil, false},
		{"s/a/date/e", nil, true},
		{"1e date", nil, true},
		{"y/we/ab/", nil, false},
		{"a\\\nwrite e\\\nw x\np", nil, false},
		{"i we", nil, false},
		{":we;n;bwe", nil, false},
		{"# w out\np", nil, false},
		{"r wfile", nil, false},
		{"10q", nil, false},
		{"2,+3p;5,~4d", nil, false},
		{"${line}p", nil, false},
		{"$((line+1)),5p", nil, false},
		{"s/${we}/$new/", nil, false},
		{"s/a/b", nil, false},
		{"s/a/we", nil, false},
		{"%w out", nil, true},
		{"y", nil, false},
		{"s", nil, false},
		{"/x", nil, false},
		{`s/a\`, nil, false},
		{`/a\`, nil, false},
		{`y/a\`, nil, false},
		{"s/[[:space:]/]+/_new_/g", nil, false},
		{"s/[^][.w.]/]/e/w out", []string{"out"}, false},
		{"s/[a/w x", nil, false},
		{"", nil, false},
	} {
		files, runs := sedWrites(c.script)
		if !slices.Equal(files, c.files) || runs != c.runs {
			t.Errorf("%q: %q, %v, want %q, %v", c.script, files, runs, c.files, c.runs)
		}
	}
}

// I-0479, ADR-0414 § 4, § 5: a role is refused a program that writes outside
// the temporary folder by a flag, and one whose files the guard cannot tell,
// and reads with the same programs, or writes under the temporary folder.
func TestARoleReadsWithAProgramThatWritesByAFlag(t *testing.T) {
	gr := withScripts(planGuard, nil)
	gr.Tracked = func(string) bool { return false }
	for line, names := range map[string]string{
		"curl -o design/x.md https://x": "design/x.md", "curl -K x": configNames, `curl -o "$f" https://x`: "$f", "tar xzf /tmp/a.tgz": ".", "sed 's/a/b/w x' f": "x",
		"make -f /tmp/m": "the files the makefile /tmp/m", "git diff --output=x": "x", "ls | xargs rm": xargsNames, "wget https://x/f": ".", "sort -o x x": "x",
	} {
		if why := gr.Check(bash("", line)); !strings.Contains(why, "this writes "+names) {
			t.Errorf("%q: %q, want %q in it", line, why, names)
		}
	}
	for _, line := range []string{
		"curl -sS https://x | jq .", "curl -o /tmp/x https://x", "tar -tzf x.tgz", "tar -xzf a.tgz -C /tmp/x", "sort x", "gzip -dc x.gz", "sed -n '/w/p' x", "sed -n '1,80p' x.go",
		"make -n test", "unzip -p a.zip f | head", "find . -name '*.go' | xargs grep -l x", "ls | xargs -I{} sed -n 1p {}",
	} {
		if why := gr.Check(bash("", line)); why != "" {
			t.Errorf("%q refused: %s", line, why)
		}
	}
}
