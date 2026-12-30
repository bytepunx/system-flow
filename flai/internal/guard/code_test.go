package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// The two kinds of code judged cannot tell the file or the command of, as a
// test's table names them.
const (
	hidden = "hidden"
	runs   = "runs"
)

// I-0479, ADR-0414 § 3: judged finds what code in each language writes: the
// files it names in literal paths, a write whose path it computes, hidden, and
// a program it starts or text it runs, runs; and nothing in code that reads.
func TestJudgedFindsWhatCodeWrites(t *testing.T) {
	for lang, cases := range map[string][]struct {
		code string
		want string
	}{
		langPython: {
			{"open('x', 'w').write('a')", "x"},
			{"with open(\"x\", mode='a') as f: pass", "x"},
			{"open(file='x', mode='r+')", "x"},
			{"open(r'x', 'xb')", "x"},
			{"open('''x''', 'w')", "x"},
			{"open(f'x', 'w'); open('y', m)", "x y"},
			{"io.open('x', 'w'); gzip.open('y', 'wb'); tarfile.open('z', 'w:gz')", "x y z"},
			{"json.dump(d, open(\n  'x',\n  'w',\n))", "x"},
			{"print(open('a').read(), file=open('x', 'w'))", "x"},
			{"open(p, 'w')", hidden},
			{"open(f'{p}/x', 'w')", hidden},
			{"open('a' + p, 'w')", hidden},
			{"open('a\\tb', 'w')", hidden},
			{"open(os.path.join('a', 'b'), 'w')", hidden},
			{"open('x', 'w'", hidden},
			{"os.open('x', os.O_WRONLY | os.O_CREAT)", "x"},
			{"os.remove('x'); os.rename('a', 'b'); os.removedirs('c')", "x c a b"},
			{"os.makedirs(name='x', exist_ok=True)", "x"},
			{"os.remove(p)", hidden},
			{"shutil.rmtree('x'); shutil.copy('a', 'b'); shutil.move('c', dst='d')", "x b c d"},
			{"shutil.copy(a, b)", hidden},
			{"from pathlib import Path\nPath('x').write_text('a')\npathlib.Path(\"y\").mkdir()", "x y"},
			{"Path('x').open('w')", "x"},
			{"Path('x').rename('y')", "x y"},
			{"p.write_text('a')", hidden},
			{"(Path('/tmp') / 'x').write_text('a')", hidden},
			{"p.open('w')", hidden},
			{"p.unlink()", hidden},
			{"Path('x').replace('y'); Path.open(Path('z'), 'a'); Path.unlink(Path('u'))", "x y z u"},
			{"Path('x').open(m)", hidden},
			{"p.open(mode=m)", hidden},
			{"import zipfile\nzipfile.ZipFile('a').extractall()", "."},
			{"import tarfile\ntarfile.open('a').extractall('x')", "x"},
			{"import zipfile\nz.extract('m', path='x')", "x"},
			{"zipfile.ZipFile('x', 'w')", "x"},
			{"urllib.request.urlretrieve(u, 'x')", "x"},
			{"sqlite3.connect('x')", "x"},
			{"shelve.open('x')", "x"},
			{"tempfile.mkstemp(dir='x')", "x"},
			{"import os as o\no.remove('x')", hidden},
			{"from os import path, remove", hidden},
			{"from shutil import *", hidden},
			{"o = open\no('x', 'w')", hidden},
			{"for l in fileinput.input(f, inplace=True): pass", hidden},
			{"import subprocess\nsubprocess.run(['ls'])", runs},
			{"from subprocess import run", runs},
			{"import os; os.system('ls')", runs},
			{"os.execvp('ls', [])", runs},
			{"eval('1')", runs},
			{"exec(open('x').read())", runs},
			{"__import__('os').remove('x')", runs},
			{"importlib.import_module('x')", runs},
			// reads
			{"import json,sys\nd = json.load(sys.stdin)\nprint(len(d['a']))", ""},
			{"print(open('x').read())", ""},
			{"open(p, encoding='utf-8')\nopen(p, 'rb')\nopen(p, mode='r')", ""},
			{"open(1, 'w').write('a')", ""},
			{"os.open('x', os.O_RDONLY)", ""},
			{"tarfile.open('x', 'r|gz').getnames()", ""},
			{"z.open('data').read()", ""},
			{"re.compile('a').sub('b', s).replace('a', 'b'); t.replace(tzinfo=None); df.replace({1: 2})", ""},
			{"Path('x').open(encoding='utf-8'); Path(p).open('rb'); z.open(name)", ""},
			{"cursor.execute('select 1')", ""},
			{"df.rename(columns={'a': 'b'}); df.str.extractall('x')", ""},
			{"for p in Path('.').rglob('*.md'): print(p.read_text())", ""},
			{"sqlite3.connect('file:x?mode=ro', uri=True)", ""},
			{"from os import path, environ, listdir", ""},
			{"ast.literal_eval(s)", ""},
			{"def reopen(a): pass", ""},
			{"", ""},
		},
		langNode: {
			{"require('fs').writeFileSync('x', 'a')", "x"},
			{"const fs = require('fs'); fs.appendFile(\"x\", d, () => {})", "x"},
			{"import {writeFileSync} from 'node:fs'; writeFileSync(`x`, 'a')", "x"},
			{"await fs.promises.rm('x', {recursive: true}); fs.renameSync('a', 'b'); fs.cpSync('c', 'd')", "x a b d"},
			{"fs.createWriteStream('x')", "x"},
			{"fs.openSync('x', 'w'); fs.openSync('y', 'r'); fs.open('z', (e, fd) => {})", "x"},
			{"fs.writeFileSync(p, 'a')", hidden},
			{"fs.writeFileSync(`${d}/x`, 'a')", hidden},
			{"fs.writeFileSync(path.join('a', 'b'), 'a')", hidden},
			{"Bun.write('x', 'a')", "x"},
			{"Bun.write(Bun.file('x'), 'a')", "x"},
			{"Bun.file('x').writer()", hidden},
			{"const w = require('fs').writeFileSync; w('x', 'a')", hidden},
			{"const {rmSync: r} = require('fs'); r('x')", hidden},
			{"import {writeFileSync as w} from 'fs'; w('x', 'a')", hidden},
			{"promisify(fs.writeFile)('x', 'a')", hidden},
			{"fs.writeFileSync.call(null, 'x', 'a')", hidden},
			{"fs['writeFileSync']('x', 'a')", hidden},
			{"Deno.writeTextFileSync('x', 'a'); Deno.copyFile('a', 'b')", "x b"},
			{"Deno.open('x', {write: true}); Deno.open('y', { read: true })", "x"},
			{"require('child_process').execSync('ls')", runs},
			{"import {spawn} from 'node:child_process'", runs},
			{"eval('1')", runs},
			{"new Function('return 1')()", runs},
			{"require('vm').runInThisContext(s)", runs},
			{"Bun.spawn(['ls']); new Deno.Command('ls')", runs},
			// reads
			{"const d = JSON.parse(require('fs').readFileSync(0, 'utf8')); console.log(d.a)", ""},
			{"process.stdin.on('data', c => b += c); process.stdout.write(b)", ""},
			{"fs.writeFileSync(1, 'a'); fs.writeSync(process.stdout.fd, 'a')", ""},
			{"/a/.exec(s); m.link('a', 'b')", ""},
			{"Bun.file('x').text(); Deno.readTextFile('x')", ""},
			{"console.log(require('./package.json').version)", ""},
			{"const o = {open: 1, link: 2, rename: 'x'}; console.log(o.open, o.link)", ""},
		},
		langAwk: {
			{`{print > "x"}`, "x"},
			{`{ printf "%s\n", $1 >> "x"; print $2 }`, "x"},
			{`{print($1, $2) > "x"}`, "x"},
			{`{print a,
 b > "x"}`, "x"},
			{`/a/ { print > "/dev/stderr" }`, "/dev/stderr"},
			{`{ i++ / 1; print > "x" }`, "x"},
			{`{ i-- /1; print > "x"; n = a[1]++/2 }`, "x"},
			{`{print > $1}`, hidden},
			{`{print > $1 ".txt"}`, hidden},
			{`{print > "x" n}`, hidden},
			{`{print | "sort"}`, runs},
			{`BEGIN{"date" | getline d}`, runs},
			{`BEGIN{system("ls")}`, runs},
			{`BEGIN{print |& "cat"}`, runs},
			// reads
			{`$2 > 5`, ""},
			{`{print $1, ($2 > 3)}`, ""},
			{`$2 > 5 { print } # print > "x"`, ""},
			{`{ if ($2 > 5) print $1; else print $2 }`, ""},
			{`{ x = $2 > 5; print x }`, ""},
			{`{print} $3 > 1`, ""},
			{`{print
}
$3 > 1`, ""},
			{`/a>b|c/ {print "> | x"}`, ""},
			{`{print /a>b/}`, ""},
			{`{print $1/2; n = a / b; if (/[/>]/) print "a\">"}`, ""},
			{`a || b {print a[1 > 0]}`, ""},
			{`{print /[[:space:]/]>/, /[\]/]>/, /[^]/]>/}`, ""},
			{`BEGIN{while ((getline l < "x") > 0) print l}`, ""},
			{`{ system_time = 1 }`, ""},
			{`{print "x`, ""},
			{`/a`, ""},
			{``, ""},
		},
		langPerl: {
			{`open(my $f, '>', 'x') or die; print $f "a"`, "x"},
			{`open(F, ">>x")`, "x"},
			{`open F, "> x" or die`, "x"},
			{`open(my $f, '>:utf8', "x")`, "x"},
			{`open(my $f, '+<', 'x')`, "x"},
			{`unlink "x"; mkdir('y'); rename 'a', 'b'`, "x y a b"},
			{`use File::Copy; copy('a', 'b'); move("c", "d")`, "b c d"},
			{`open(my $f, '>', $p)`, hidden},
			{`open(F, ">$p")`, hidden},
			{`open(my $f, $m, 'x')`, hidden},
			{`unlink $_ for @a`, hidden},
			{`unlink glob("*.o")`, hidden},
			{`unlink;`, hidden},
			{`if(1){unlink "x"} 1&&unlink "y"; CORE::unlink("z")`, "x y z"},
			{`if(1){open F,">x"} open(fh, ">y"); open fh, ">z"`, "x y z"},
			{`use File::Copy; File::Copy::copy("a", "b")`, "b"},
			{`unlink qw(a b)`, hidden},
			{`unlink shift`, hidden},
			{`$x or unlink map { "$_.o" } @a`, hidden},
			{`unlink if -e "x"`, hidden},
			{`IO::File->new("x", "w")`, hidden},
			{`path("x")->spew("a")`, hidden},
			{`open(F, "ls |")`, runs},
			{`open(my $f, '-|', 'ls')`, runs},
			{"print `ls`", runs},
			{`system "ls"`, runs},
			{`exec('ls')`, runs},
			{"$x and 1;\n`ls`", runs},
			{"$x && `ls`", runs},
			{`print qx{ls}`, runs},
			{`eval "1"`, runs},
			{`eval $x`, runs},
			{`do 'x.pl'`, runs},
			{`if(1){system("ls")}`, runs},
			{`system { $a[0] } @a`, runs},
			{`system join(" ", @a)`, runs},
			{`$r = system shift`, runs},
			{`eval <STDIN>`, runs},
			{`eval shift`, runs},
			{`eval q{1}`, runs},
			{"my @a = (`ls`); for (`ls`) { print }", runs},
			// reads
			{`print if /system-flow/`, ""},
			{`s/a/b/; print`, ""},
			{"s{a}{b (`wip/x.md`) and `y`}", ""},
			{`open(my $f, '<', $p) or die; while (<$f>) { print }`, ""},
			{`open(F, "<$p"); open(G, 'x')`, ""},
			{`$h{link}++; $o->unlink("x"); eval { die }; print "open the file"`, ""},
			{`print "$1\n" if /unlink|exec/`, ""},
			{`%h = (open => 1, link => 2); print $h{open}, $h{system}; $h{$1}{link}++`, ""},
			{`print "to open files, link them" # unlink them`, ""},
			{`print "x" if $c eq "unlink" or $c eq "system"; print "the file system", 'exec'`, ""},
			{`unlink"x"; $a||unlink'y'`, "x y"},
			{`system"ls"`, runs},
		},
		langRuby: {
			{`File.write('x', 'a')`, "x"},
			{`File.open("x", "w") { |f| f.puts 1 }`, "x"},
			{`File.open "x", "a" do |f| f.puts 1 end`, "x"},
			{`open('x', mode: 'w')`, "x"},
			{`File.delete "x" if true`, "x"},
			{`FileUtils.rm_rf('x'); FileUtils.cp('a', 'b'); FileUtils.mv 'c', 'd'`, "x b c d"},
			{`Dir.mkdir('x')`, "x"},
			{`File.write(p, 'a')`, hidden},
			{`File.write("#{d}/x", 'a')`, hidden},
			{`Pathname.new(p).write('a')`, hidden},
			{`include FileUtils`, hidden},
			{`::File.write('x', 1); File::write('y', 1); Kernel.open('z', 'w')`, "z x y"},
			{`File.write p, "a"`, hidden},
			{`File.delete ARGV[0]`, hidden},
			{`FileUtils.rm_rf dir`, hidden},
			{`FileUtils.rm ["a", "b"]`, hidden},
			{`open path, "w"`, hidden},
			{"puts `ls`", runs},
			{"x = 1\n`ls`", runs},
			{"['a'].each { |f| `rm #{f}` }; x || `ls`", runs},
			{`system('ls')`, runs},
			{`exec "ls"`, runs},
			{`puts %x(ls)`, runs},
			{`IO.popen('ls')`, runs},
			{`open('|ls')`, runs},
			{`eval("1")`, runs},
			{`Open3.capture2('ls')`, runs},
			{`system cmd`, runs},
			{`puts system *ARGV`, runs},
			{`system $cmd`, runs},
			{`x = eval code`, runs},
			// reads
			{`require 'json'; puts JSON.parse(STDIN.read)['a']`, ""},
			{`puts File.read('x'); File.open('x') { |f| f.gets }; File.open(p, 'r')`, ""},
			{`$stdout.write('a'); a.delete('x')`, ""},
			{`load = 3; puts load + 1, "the system load", "system", "a system's", {open: 1, exec: 2}; File.open path do |f| end`, ""},
		},
		langPHP: {
			{`file_put_contents('x', 'a');`, "x"},
			{`$f = fopen('x', 'w'); fopen($p, 'r');`, "x"},
			{`unlink('x'); rename('a', 'b'); copy('c', 'd');`, "x a b d"},
			{`file_put_contents("$d/x", 'a');`, hidden},
			{`file_put_contents('php://stdout', 'a');`, ""},
			{`exec('ls');`, runs},
			{`eval('1');`, runs},
			{`$a ? 0 :system('ls');`, runs},
			{`$a ? 0 :unlink('x');`, "x"},
			{"echo `ls`;", runs},
			{`echo json_decode(file_get_contents('php://stdin'))->a; $pdo->exec('select 1'); curl_exec($c);`, ""},
		},
		langLua: {
			{`io.open("x", "w"):write("a")`, "x"},
			{`io.output("x"); os.remove("y"); os.rename("a", "b")`, "x y a b"},
			{`io.open(p, "a")`, hidden},
			{`local o = io.open; o("x", "w")`, hidden},
			{`os.execute("ls")`, runs},
			{`io.popen("ls")`, runs},
			{`dofile("x")`, runs},
			{`for l in io.lines("x") do print(l) end; io.open("x"):read("*a"); io.open("x", "rb")`, ""},
		},
		langR: {
			{`writeLines("a", "x")`, "x"},
			{`write.csv(d, file = "x"); saveRDS(d, "y")`, "x y"},
			{`cat("a", file="x", append=TRUE)`, "x"},
			{`file.remove("x"); file.copy("a", "b"); dir.create("c")`, "x c b"},
			{`f <- file("x", "w")`, "x"},
			{`sink("x"); sink()`, "x"},
			{`write(d)`, "."},
			{`png(); plot(1)`, "."},
			{`write.csv(d, p)`, hidden},
			{`system("ls")`, runs},
			{`source("x.R")`, runs},
			{`writeLines("a"); cat("a\n"); write.csv(d); d <- read.csv(file("stdin")); print(readLines("x"))`, ""},
			{`writeLines("a", stdout())`, ""},
			{`unzip("a.zip", list=TRUE)`, ""},
		},
		langTcl: {
			{`set f [open x w]; puts $f a`, "x"},
			{`file delete -force x y`, "x y"},
			{`open $p a`, hidden},
			{`exec ls`, runs},
			{`set f [open "|ls"]`, runs},
			{`set f [open x]; puts [read $f]; puts [open y r]`, ""},
		},
	} {
		for _, c := range cases {
			w := judged(code{text: c.code, lang: lang})
			got := strings.Join(w.files, " ")
			switch {
			case strings.Contains(w.unread, "names in no literal path"):
				got = hidden
			case strings.Contains(w.unread, "starts a program"):
				got = runs
			case w.unread != "":
				got = w.unread
			}
			if got != c.want {
				t.Errorf("%s, %s: got %q, want %q", lang, c.code, got, c.want)
			}
		}
	}
}

// ADR-0414 § 3, § 4: code cut off anywhere, or ending in a backslash, is read
// to its end, in every language and in sed's scripts.
func TestCodeCutOffAnywhereIsRead(t *testing.T) {
	for _, text := range []string{
		`s/[^][:space:]/\]*/a\/b/gw x`, `/a[/]\/b/,\,c,I{y/a\/b/cde/;w x`, "a\\\nb\\\nw x",
		`{ i++ / /[^]\/[:alpha:]]/ "a\"b"; printf("%s", $1) >> "x" } # y`,
		`open(my $f, ">:utf8", "x") or die; unlink qw(a b); eval { \'a\' }`,
		`File.open "x", "w" do |f| end; FileUtils.rm_rf ["a", 'b']`,
		"with open('''x''', mode='w') as f: Path(\"y\").replace(Path('z')); Path.replace(p, ); Path.open(, )",
		"fs.writeFileSync(`x${y}`, 'a'); fs.open(\"z\", {read: true})",
		`set f [open {a b} w]; file rename "x" {y}`,
	} {
		for end := range len(text) + 1 {
			for _, cut := range []string{text[:end], text[:end] + `\`, text[:end] + `[`} {
				sedWrites(cut)
				for _, lang := range []string{langAwk, langLua, langNode, langPerl, langPHP, langPython, langR, langRuby, langTcl} {
					judged(code{lang: lang, text: cut})
				}
			}
		}
	}
}

// ADR-0414 § 3: the refusal of code names the call, on one short line, and
// what to write instead.
func TestJudgedSaysWhatToWriteInstead(t *testing.T) {
	for _, c := range []struct {
		k    code
		want string
	}{
		{code{lang: langPython, text: "import os\nos.remove(p)\n"}, `its Python code writes a file it names in no literal path, at "os.remove(p)", so the guard cannot tell which (ADR-0414); write the path out as one literal, or print the result and send it to a file with >`},
		{code{lang: langNode, text: "eval(" + strings.Repeat("a", 60) + ")"}, `its JavaScript code starts a program or runs text as code, at "eval(` + strings.Repeat("a", 35) + `…", which the guard cannot read (ADR-0414); run the program on the line and pipe its output in`},
		{code{lang: langAwk, unread: "its script, x.awk, does not exist"}, `its script, x.awk, does not exist, so the guard cannot read it (ADR-0414); give the code on the line, in a heredoc with a quoted delimiter such as <<'EOF', or, for a file, write it in one call and run it in the next`},
		{code{lang: "Forth", text: "x"}, ""},
	} {
		if got := judged(c.k).unread; got != c.want {
			t.Errorf("%+v: got %q, want %q", c.k, got, c.want)
		}
	}
}

// writesIn is code in each language that writes the file %s, as a line gives
// it, and readsIn code that reads.
var (
	writesIn = []string{
		`python3 -c "open('%s','w').write('a')"`, "python3 - <<'E'\nfrom pathlib import Path\nPath('%s').write_text('a')\nE", `node -e "require('fs').writeFileSync('%s','a')"`,
		`awk '{print > "%s"}' x`, `perl -e 'open(F, ">%s")'`, `ruby -e 'File.write("%s", 1)'`, `php -r 'file_put_contents("%s", 1);'`, `lua -e 'io.open("%s", "w")'`,
		`Rscript -e 'writeLines("a", "%s")'`, "tclsh <<'E'\nopen %s w\nE", `echo "open('%s','w')" | python3`, `python3 <<< "open('%s','w')"`,
		`bash -c "python3 -c \"open('%s','w')\""`, `find . -exec python3 -c "open('%s','w')" {} +`, `eval "node -e \"fs.rmSync('%s')\""`, `flai kluster exec S-0001 -- python3 -c "open('%s','w')"`,
		`for f in a; do python3 -c "open('%s','w')"; done`,
	}
	readsIn = []string{
		`curl -sS https://x | python3 -c "import json,sys; print(json.load(sys.stdin)['a'])"`, "python3 - <<'E'\nimport json\nprint(json.load(open('x.json'))['a'])\nE",
		`node -e "console.log(JSON.parse(require('fs').readFileSync(0,'utf8')).a)"`, `awk '$2 > 5' x`, `awk '{print $1, ($2 > 3)}' x`, `perl -ne 'print if /a/' x`, `perl -ne print x`,
		"python3 -m json.tool x.json", "python3 --version", "flai board --json | python3 -",
	}
)

// I-0479, ADR-0414 § 1, § 3: a strategic role and a read-only sub-agent are
// refused code that writes outside the temporary folder, in each language and
// however the line gives it, and may run the same code writing under it, and
// code that reads; a story's agent and its writing sub-agents run each.
func TestARolesCodeIsHeldToTheWriteRule(t *testing.T) {
	planner := withScripts(planGuard, nil)
	readOnly := withScripts(Guard{Commands: g.Commands, ReadOnly: func(agentType string) bool { return agentType == "verifier" }}, nil)
	story := Guard{Commands: g.Commands, Served: true, Story: "S-0001", Agent: "agent-S-0001"}
	for _, form := range writesIn {
		out, tmp := fmt.Sprintf(form, "design/x.md"), fmt.Sprintf(form, "/tmp/flai-guard/x.md")
		if why := planner.Check(bash("", out)); !strings.HasPrefix(why, "the role planner cannot run") || !strings.Contains(why, "this writes design/x.md") {
			t.Errorf("planner, %q: %q", out, why)
		}
		if why := readOnly.Check(bash("verifier", out)); !strings.Contains(why, "it writes no file but under the temporary folder (ADR-0141); this writes design/x.md. Put") {
			t.Errorf("verifier, %q: %q", out, why)
		}
		if strings.HasPrefix(form, "flai kluster") {
			// the planner runs no flai kluster exec
			continue
		}
		for name, why := range map[string]string{
			"planner": planner.Check(bash("", tmp)), "verifier": readOnly.Check(bash("verifier", tmp)),
			"general-purpose": readOnly.Check(bash("general-purpose", out)), "the story's agent": story.Check(bash("", out)),
		} {
			if why != "" {
				t.Errorf("%s, %q refused: %s", name, form, why)
			}
		}
	}
	for _, line := range readsIn {
		if strings.HasSuffix(line, "python3 -") {
			continue
		}
		if why := planner.Check(bash("", line)); why != "" {
			t.Errorf("planner, %q refused: %s", line, why)
		}
		if why := readOnly.Check(bash("verifier", line)); why != "" {
			t.Errorf("verifier, %q refused: %s", line, why)
		}
	}
}

// ADR-0414 § 2, § 3: a script file a role or a read-only sub-agent runs is
// read for what it writes, a shell's and another interpreter's, by name, as
// input, or as a program under the temporary folder; and one the guard cannot
// read, or that the line writes first, is refused, saying what to write
// instead. A compiled program, and an installed one, pass.
func TestARolesScriptFileIsReadForWhatItWrites(t *testing.T) {
	files := map[string]string{
		"/tmp/w.sh": "#!/bin/sh\ncp a design/x\n", "/tmp/r.sh": "#!/bin/sh\nls > /tmp/out\n", "/tmp/deep.sh": "bash /tmp/w.sh\n", "/tmp/loop.sh": "bash /tmp/loop.sh\n",
		"/tmp/w.py": "open('design/x', 'w')\n", "/tmp/r.py": "print(1)\n", "/tmp/p": "#!/usr/bin/env -S python3 -u\nopen('design/x', 'w')\n", "/tmp/s": "cp a design/x\n",
		"/tmp/elf": "\x7fELF\x00cp a b", "/tmp/expect": "#!/usr/bin/expect\nspawn ls\n", "/usr/bin/tool": "#!/usr/bin/python3\nopen('design/x', 'w')\n",
		"/tmp/big.py": strings.Repeat("a()\n", scriptLimit/4+1), "scripts/w.sh": "cp a design/x\n", "scripts/w.py": "open('design/x', 'w')\n",
	}
	planner := withScripts(planGuard, files, "scripts/w.sh", "scripts/w.py")
	readOnly := withScripts(Guard{Commands: g.Commands, ReadOnly: func(string) bool { return true }}, files, "scripts/w.sh", "scripts/w.py")
	const writes = "this writes design/x"
	for _, c := range []struct{ line, want string }{
		{"bash /tmp/w.sh", writes}, {". /tmp/w.sh", writes}, {"/tmp/w.sh a", writes}, {"bash /tmp/deep.sh", writes}, {"cat /tmp/w.sh | sh", writes}, {"/tmp/s", writes},
		{"python3 /tmp/w.py", writes}, {"python3 < /tmp/w.py", writes}, {"cat /tmp/w.py | python3 -", writes}, {"/tmp/p", writes},
		{"python3 /tmp/no.py", "its script, /tmp/no.py, does not exist, so the guard cannot read it (ADR-0414); give the code on the line, in a heredoc"},
		{"/tmp/no", "its script, /tmp/no, does not exist, so"},
		{"python3 /tmp/big.py", "its script, /tmp/big.py, is over 64 KB, so"},
		{"curl https://x | python3", "its script is another program's output, so"},
		{"python3 -c \"$(cat x)\"", "its code is made as the shell runs the line, so"},
		{"bash -c \"$(cat x)\"", "its script is made as the shell runs the line, so"},
		{"cat x > /tmp/r.py && python3 /tmp/r.py", "its script, /tmp/r.py, is written by the line itself, so"},
		{"cp -r a /tmp/d/ && python3 /tmp/d/x.py", "its script, /tmp/d/x.py, is written by the line itself, so"},
		{"cat > /tmp/r.sh && /tmp/r.sh", "its script, /tmp/r.sh, is written by the line itself, so"},
		{"echo p > /tmp/x.sed; sed -f /tmp/x.sed x", "its script, /tmp/x.sed, is written by the line itself, so"},
		{"cp x /tmp/r.sh; bash /tmp/r.sh", "its script, /tmp/r.sh, is written by the line itself, so"},
	} {
		if why := planner.Check(bash("", c.line)); !strings.Contains(why, c.want) {
			t.Errorf("planner, %q: %q, want %q in it", c.line, why, c.want)
		}
		if why := readOnly.Check(bash("verifier", c.line)); !strings.Contains(why, c.want) {
			t.Errorf("verifier, %q: %q, want %q in it", c.line, why, c.want)
		}
	}
	if why := readOnly.Check(bash("verifier", "bash /tmp/loop.sh")); !strings.Contains(why, "runs script files more than 8 deep") {
		t.Errorf("a script that runs itself: %q", why)
	}
	for _, line := range []string{
		"bash /tmp/r.sh", "/tmp/r.sh", "python3 /tmp/r.py x", "/tmp/elf", "/tmp/expect", "/usr/bin/tool", "scripts/w.sh", "bash scripts/w.sh", "python3 scripts/w.py",
		"mkdir -p /tmp/d && python3 /tmp/r.py > /tmp/d/out", "ls > /tmp/r.log; python3 /tmp/r.py", "make test", "python3 -m pytest", "go run ./x", "command -v node jq perl", "bash -euo pipefail <<'E'\nls\nE",
	} {
		if why := planner.Check(bash("", line)); why != "" {
			t.Errorf("planner, %q refused: %s", line, why)
		}
		if why := readOnly.Check(bash("verifier", line)); why != "" {
			t.Errorf("verifier, %q refused: %s", line, why)
		}
	}
}

// ADR-0414 § 3: a role's code may write where its role file lets it edit: the
// analyzer's under its reports folder, and no other.
func TestTheAnalyzersCodeWritesItsReport(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"design/analysis", "design/system"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	analyzer := Guard{Commands: g.Commands, Role: RoleAnalyze, Root: root, Design: "design"}
	line := `python3 -c "open('design/%s/r.md','w')"`
	if why := analyzer.Check(bash("", fmt.Sprintf(line, "analysis"))); why != "" {
		t.Errorf("under design/analysis: %s", why)
	}
	if why := analyzer.Check(bash("", fmt.Sprintf(line, "system"))); !strings.Contains(why, "this writes design/system/r.md, and it edits only a file under design/analysis/") {
		t.Errorf("under design/system: %q", why)
	}
}

// ADR-0414 § 6: the assistant's code that writes, or that the guard cannot
// judge, needs run_commands, allowed always or for the message, and names no
// closed file even then; code that reads needs nothing, and a script file is
// run_scripts's alone.
func TestTheAssistantsCodeThatWritesNeedsRunCommands(t *testing.T) {
	off := assisting(manifest.Permissions{})
	on := []Guard{assisting(with(t, manifest.PermitRunCommands)), assisting(manifest.Permissions{}, manifest.PermitRunCommands)}
	ask := func(gr Guard, line string) Verdict {
		return Decide(gr, Call{Role: RoleAssist, Kind: Shell, Command: line})
	}
	const setting = "roles.assistant.permissions.run_commands"
	for _, line := range []string{
		`python3 -c "open('/srv/app/x','w')"`, `python3 -c "open(p,'w')"`, `node -e "require('child_process').execSync('ls')"`, "python3 - <<'E'\nimport os\nos.remove('x')\nE", "curl https://x | python3",
	} {
		if v := ask(off, line); v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, "needs "+setting) {
			t.Errorf("off, %q: %+v", line, v)
		}
		for _, gr := range on {
			if v := ask(gr, line); v.Outcome != Allow {
				t.Errorf("on, %q refused: %s", line, v.Reason)
			}
		}
	}
	for _, line := range []string{
		`python3 -c "open('/srv/app/system-flow.yaml','w')"`, "python3 - <<'E'\nimport os\np = os.path.expanduser('~/.flai/config.json')\nopen(p,'w')\nE",
		`node -e "fs.writeFileSync(d + '/.git/hooks/pre-commit', '')"`, `bash -c "python3 -c \"open('/x/.mcp.json','w')\""`,
	} {
		for _, gr := range on {
			if v := ask(gr, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, closedToShell) {
				t.Errorf("closed, %q: %+v", line, v)
			}
		}
	}
	for _, gr := range append(slices.Clone(on), off) {
		for _, line := range []string{"python3 -c 'print(1)'", `python3 -c "print(open('/srv/app/system-flow.yaml').read())"`, `python3 -c "open('/tmp/flai-guard/x','w')"`} {
			if v := ask(gr, line); v.Outcome != Allow {
				t.Errorf("%q refused: %s", line, v.Reason)
			}
		}
	}
	scripts := assisting(with(t, manifest.PermitRunScripts))
	for _, line := range []string{"python3 build.py", "cat > /tmp/new.sh && /tmp/new.sh", "python3 < build.py", "/tmp/tool"} {
		if v := ask(scripts, line); v.Outcome != Allow {
			t.Errorf("run_scripts on, %q refused: %s", line, v.Reason)
		}
		if v := ask(on[0], line); v.Outcome != Deny || v.Needs != "roles.assistant.permissions.run_scripts" {
			t.Errorf("run_scripts off, %q: %+v", line, v)
		}
	}
}

// ADR-0414 § 6: a closed file's name counts in code as a whole name.
func TestClosedInReadsWholeNames(t *testing.T) {
	for text, want := range map[string]string{
		"open('a/.git/config')": ".git", ".git": ".git", "'x/workflows/roles/a.md'": "workflows/roles", "~/.flai/x": ".flai", "a .mcp.json": ".mcp.json",
		".gitignore .flai-cache my.git a.gitconfig system-flow.yaml.bak": "", "": "",
	} {
		if got := closedIn(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}
