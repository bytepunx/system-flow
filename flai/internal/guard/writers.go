package guard

import (
	"cmp"
	"path"
	"slices"
	"strings"
)

// option is a flag of a command as getopt reads it, with its value: a short
// one as -o, a long one by its whole name, as --output, however the line
// wrote it.
type option struct{ flag, value string }

// getopt reads rest, the words after a program's name, as getopt does: takes
// are the letters of its short flags that take a value, the rest of the word
// or else the next one, and longs the long flags the reader asks about, by
// name without the dashes, each that takes a value with a = at its end. The
// letters after a : in takes take the rest of their word alone. A
// long flag may be written shorter, and one longs does not name takes no
// value but one after a =. A value that is missing is "". The words that are
// neither are operands, and so is every word after --.
func getopt(rest []string, takes string, longs ...string) (flags []option, operands []string) {
	takes, glued, _ := strings.Cut(takes, ":")
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		next := func() string {
			if i++; i < len(rest) {
				return rest[i]
			}
			return ""
		}
		switch {
		case w == "--":
			return flags, append(operands, rest[i+1:]...)
		case strings.HasPrefix(w, "--"):
			name, v, valued := strings.Cut(w[2:], "=")
			long := name
			if !slices.Contains(longs, name) && !slices.Contains(longs, name+"=") {
				if j := slices.IndexFunc(longs, func(l string) bool { return shortens(w[:2+len(name)], "--"+l) }); j >= 0 {
					long = strings.TrimSuffix(longs[j], "=")
				}
			}
			if !valued && slices.Contains(longs, long+"=") {
				v = next()
			}
			flags = append(flags, option{"--" + long, v})
		case len(w) > 1 && w[0] == '-':
			for j, l := range w[1:] {
				value := strings.ContainsRune(takes, l)
				if !value && !strings.ContainsRune(glued, l) {
					flags = append(flags, option{flag: "-" + string(l)})
					continue
				}
				v := w[1+j+len(string(l)):]
				if v == "" && value {
					v = next()
				}
				flags = append(flags, option{"-" + string(l), v})
				break
			}
		default:
			operands = append(operands, w)
		}
	}
	return flags, operands
}

// flagsOf are the values of each of names among flags, in order; empty and
// not nil when one that takes none is there.
func flagsOf(flags []option, names ...string) []string {
	var out []string
	for _, f := range flags {
		if slices.Contains(names, f.flag) {
			out = append(out, f.value)
		}
	}
	return out
}

// has says whether one of names is among flags.
func has(flags []option, names ...string) bool { return len(flagsOf(flags, names...)) > 0 }

// files are the values of names among flags that name a file: all but "" and
// -, which is the standard output.
func files(flags []option, names ...string) []string { return onDisk(flagsOf(flags, names...)) }

// onDisk are the words that name a file, all but "" and -.
func onDisk(words []string) []string {
	return slices.DeleteFunc(slices.Clone(words), func(w string) bool { return w == "" || w == "-" })
}

// in is file taken from the folder dir, as a program told to work there takes
// it; dir "" is the working one.
func in(dir, file string) string {
	if dir == "" || path.IsAbs(file) {
		return file
	}
	return strings.TrimSuffix(dir, "/") + "/" + file
}

// remote says whether scp or rsync takes file as one on another host, by a :
// before any /.
func remote(file string) bool {
	host, _, ok := strings.Cut(file, ":")
	return ok && host != "" && !strings.Contains(host, "/") || strings.HasPrefix(file, "rsync://")
}

// The names a refusal gives what a program writes when the line names no
// file for it, as patchNames does for patch.
const (
	xargsNames   = "the files xargs reads the names of"
	configNames  = "the files its config names"
	urlNames     = "the files its -w names"
	scriptRuns   = "the files a command its script runs may write"
	commandNames = "the files the command it is given may write"
	editorNames  = "the files its commands name"
)

// writers are the programs that write by a flag, by an operand's place, or by
// default, each with the files it writes given the words after its name
// (ADR-0414 § 4). One that takes a file's name from its input, as curl -O and
// tar -x do, writes the folder the file goes into; one that writes its
// standard output, or only lists, writes none.
var writers = map[string]func(rest []string) []string{
	"bunzip2": packed,
	"bzip2":   packed,
	"csplit":  func(rest []string) []string { return prefixed(rest, "bfn", "prefix=") },
	"curl":    curlFiles,
	"ed":      edited,
	"ex":      edited,
	"gunzip":  packed,
	"gzip":    packed,
	"link":    func(rest []string) []string { return positionals(rest, nil) },
	"lzma":    packed,
	"mkfifo":  func(rest []string) []string { return positionals(rest, map[string]bool{"-m": true, "--mode": true}) },
	"nvim":    edited,
	"pigz":    packed,
	"rsync":   rsyncFiles,
	"ruby":    rubyFiles,
	"scp":     scpFiles,
	"shred": func(rest []string) []string {
		_, ops := getopt(rest, "ns", "iterations=", "size=", "random-source=")
		return ops
	},
	"shuf":   func(rest []string) []string { return outputs(rest, "ino") },
	"sort":   func(rest []string) []string { return outputs(rest, "ktSTo") },
	"split":  splitFiles,
	"sponge": func(rest []string) []string { return positionals(rest, nil) },
	"tar":    tarFiles,
	"bsdtar": tarFiles,
	"gtar":   tarFiles,
	"uniq":   uniqFiles,
	"unlink": func(rest []string) []string { return positionals(rest, nil) },
	"unlzma": packed,
	"unxz":   packed,
	"unzip":  unzipFiles,
	"unzstd": packed,
	"vi":     edited,
	"view":   edited,
	"vim":    edited,
	"wget":   wgetFiles,
	"xz":     packed,
	"yq":     yqFiles,
	"zip":    zipFiles,
	"zstd":   packed,
}

// outputs are the files -o or --output names among rest, for a program whose
// short flags takes take a value.
func outputs(rest []string, takes string) []string {
	flags, _ := getopt(rest, takes, "output=", "compress-program=", "temporary-directory=", "key=", "random-source=", "input-range=", "head-count=")
	return files(flags, "-o", "--output")
}

// curlValues are the letters of curl's short flags that take a value.
const curlValues = "AbcCdDeEFHKmoPQrtTuUwxXyYz"

// curlFiles are the files curl writes: what -o names, the folder -O writes
// in, --output-dir's or the working one, and the files its flags for headers,
// cookies, traces, and errors name.
func curlFiles(rest []string) []string {
	flags, _ := getopt(rest, curlValues, "output=", "remote-name", "remote-name-all", "output-dir=", "dump-header=", "cookie-jar=", "trace=", "trace-ascii=", "stderr=",
		"etag-save=", "libcurl=", "hsts=", "alt-svc=", "config=", "write-out=", "url=", "header=", "data=", "request=", "user=", "user-agent=", "max-time=", "retry=", "connect-timeout=")
	dir := ""
	if dirs := flagsOf(flags, "--output-dir"); len(dirs) > 0 {
		dir = dirs[len(dirs)-1]
	}
	var out []string
	for _, f := range files(flags, "-o", "--output") {
		out = append(out, in(dir, f))
	}
	if has(flags, "-O", "--remote-name", "--remote-name-all") {
		out = append(out, cmp.Or(dir, "."))
	}
	out = append(out, slices.DeleteFunc(files(flags, "-D", "--dump-header", "-c", "--cookie-jar", "--trace", "--trace-ascii", "--stderr", "--etag-save", "--libcurl", "--hsts", "--alt-svc"), func(f string) bool { return f == "%" })...)
	if has(flags, "-K", "--config") {
		out = append(out, configNames)
	}
	if slices.ContainsFunc(flagsOf(flags, "-w", "--write-out"), func(f string) bool { return strings.Contains(f, "%output{") || strings.HasPrefix(f, "@") }) {
		out = append(out, urlNames)
	}
	return out
}

// wgetFiles are the files wget writes: what -O names, or else the folder it
// downloads into, -P's or the working one, and its log.
func wgetFiles(rest []string) []string {
	flags, ops := getopt(rest, "aABDeiIlnoOPQRtTUwX", "output-document=", "directory-prefix=", "output-file=", "append-output=", "spider", "version", "help", "config=", "execute=",
		"input-file=", "save-cookies=", "header=", "user-agent=", "tries=", "timeout=", "background")
	out := files(flags, "-o", "--output-file", "-a", "--append-output", "--save-cookies")
	if has(flags, "-e", "--execute", "--config") {
		out = append(out, configNames)
	}
	if has(flags, "-b", "--background") {
		out = append(out, ".")
	}
	switch docs := flagsOf(flags, "-O", "--output-document"); {
	case has(flags, "--spider", "-V", "--version", "-h", "--help"), len(ops) == 0 && !has(flags, "-i", "--input-file"):
	case len(docs) > 0:
		out = append(out, onDisk(docs)...)
	default:
		dirs := append([]string{"."}, flagsOf(flags, "-P", "--directory-prefix")...)
		out = append(out, dirs[len(dirs)-1])
	}
	return out
}

// tarValues are the letters of tar's short flags that take a value.
const tarValues = "bCfFgHIKLNTVX"

// tarFiles are the files tar writes: the archive -c, -r, -u, -A, or --delete
// makes or changes, and each folder -x extracts into, -C's or the working
// one. A first word with no - is a bundle of flags whose values are the next
// words, in order.
func tarFiles(rest []string) []string {
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		var words []string
		left := rest[1:]
		for _, l := range rest[0] {
			words = append(words, "-"+string(l))
			if strings.ContainsRune(tarValues, l) && len(left) > 0 {
				words, left = append(words, left[0]), left[1:]
			}
		}
		rest = slices.Concat(words, left)
	}
	flags, _ := getopt(rest, tarValues, "file=", "directory=", "create", "extract", "get", "append", "update", "catenate", "concatenate", "delete", "list", "to-stdout", "to-command=",
		"checkpoint-action=", "absolute-names", "remove-files", "listed-incremental=", "index-file=", "exclude=", "transform=", "use-compress-program=", "files-from=", "one-top-level", "wildcards")
	out := files(flags, "-g", "--listed-incremental", "--index-file")
	if has(flags, "-c", "--create", "-r", "--append", "-u", "--update", "-A", "--catenate", "--concatenate", "--delete") {
		out = append(out, files(flags, "-f", "--file")...)
	}
	if has(flags, "--remove-files") {
		out = append(out, "the files it archives")
	}
	if has(flags, "-x", "--extract", "--get") {
		dir, dirs := "", flagsOf(flags, "-C", "--directory")
		switch {
		case has(flags, "-O", "--to-stdout"):
		case has(flags, "-P", "--absolute-names"):
			out = append(out, "the files the archive names")
		case len(dirs) == 0:
			out = append(out, ".")
		}
		if !has(flags, "-O", "--to-stdout") {
			for _, d := range dirs {
				dir = in(dir, d)
				out = append(out, dir)
			}
		}
		if top := files(flags, "--one-top-level"); len(top) > 0 {
			out = append(out, in(dir, top[0]))
		}
	}
	if has(flags, "--to-command") || slices.ContainsFunc(flagsOf(flags, "--checkpoint-action"), func(v string) bool { return strings.HasPrefix(v, "exec") }) {
		out = append(out, commandNames)
	}
	return out
}

// unzipFiles is the folder unzip extracts into, -d's or the working one; none
// when it lists, tests, or writes its standard output.
func unzipFiles(rest []string) []string {
	flags, ops := getopt(rest, "dP")
	if len(ops) == 0 || has(flags, "-l", "-t", "-v", "-p", "-c", "-z", "-Z") {
		return nil
	}
	dirs := append([]string{"."}, flagsOf(flags, "-d")...)
	return dirs[len(dirs)-1:]
}

// zipFiles are the archive zip writes, its first operand, and with -m every
// file it moves into it.
func zipFiles(rest []string) []string {
	flags, ops := getopt(rest, "bnOt", "out=", "output-file=", "temp-path=", "move", "show-files", "test")
	switch out := files(flags, "-O", "--out", "--output-file"); {
	case len(ops) == 0:
		return out
	case has(flags, "-m", "--move"):
		return append(out, onDisk(ops)...)
	case len(out) > 0:
		return out
	}
	return onDisk(ops[:1])
}

// packed are the files gzip and the programs like it write: each operand,
// beside which the packed or unpacked one goes and which it removes, and
// zstd's -o; none when it writes its standard output, lists, or tests.
func packed(rest []string) []string {
	flags, ops := getopt(rest, "bCDFMoSTp", "stdout", "to-stdout", "test", "list", "suffix=", "threads=", "memory=", "format=", "output-dir-flat=")
	if has(flags, "-c", "--stdout", "--to-stdout", "-t", "--test", "-l", "--list") {
		return nil
	}
	if out := flagsOf(flags, "-o", "--output-dir-flat"); len(out) > 0 {
		return onDisk(out)
	}
	return onDisk(ops)
}

// rsyncFiles are the files rsync writes: its last operand, unless it is on
// another host, its sources with --remove-source-files, and its log.
func rsyncFiles(rest []string) []string {
	flags, ops := getopt(rest, "efTBM", "log-file=", "write-batch=", "backup-dir=", "partial-dir=", "temp-dir=", "remove-source-files", "dry-run", "list-only", "rsh=", "filter=", "exclude=", "include=",
		"exclude-from=", "include-from=", "files-from=", "compare-dest=", "copy-dest=", "link-dest=", "out-format=", "bwlimit=", "chmod=", "rsync-path=", "suffix=", "timeout=", "port=", "max-size=", "min-size=", "info=", "debug=")
	out := files(flags, "--log-file", "--write-batch", "--backup-dir", "--partial-dir", "-T", "--temp-dir")
	if len(ops) < 2 || has(flags, "-n", "--dry-run", "--list-only") {
		return out
	}
	if has(flags, "--remove-source-files") {
		out = append(out, ops[:len(ops)-1]...)
	}
	return append(out, local(ops[len(ops)-1:])...)
}

// scpFiles is scp's last operand, unless it is on another host.
func scpFiles(rest []string) []string {
	_, ops := getopt(rest, "cDFiJloPSX")
	if len(ops) < 2 {
		return nil
	}
	return local(ops[len(ops)-1:])
}

// local are those of names that are not on another host.
func local(names []string) []string { return slices.DeleteFunc(slices.Clone(names), remote) }

// splitFiles is the prefix of the files split writes, its second operand, or
// the working folder.
func splitFiles(rest []string) []string {
	flags, ops := getopt(rest, "abClnt", "filter=", "suffix-length=", "bytes=", "line-bytes=", "lines=", "number=", "separator=", "additional-suffix=")
	switch {
	case has(flags, "--filter"):
		return []string{commandNames}
	case len(ops) < 2:
		return []string{"."}
	}
	return ops[1:2]
}

// prefixed is the prefix of the files csplit writes, -f's, or the working
// folder.
func prefixed(rest []string, takes, long string) []string {
	flags, _ := getopt(rest, takes, long, "suffix-format=", "digits=")
	out := append([]string{"."}, flagsOf(flags, "-f", "--"+strings.TrimSuffix(long, "="))...)
	return out[len(out)-1:]
}

// uniqFiles is uniq's second operand.
func uniqFiles(rest []string) []string {
	_, ops := getopt(rest, "fsw", "skip-fields=", "skip-chars=", "check-chars=")
	if len(ops) < 2 {
		return nil
	}
	return onDisk(ops[1:2])
}

// yqFiles are the files yq edits in place, none without -i: its operands but
// its subcommand and the expression.
func yqFiles(rest []string) []string {
	flags, ops := getopt(rest, "poIs", "inplace", "expression=", "from-file=", "input-format=", "output-format=", "indent=", "split-exp=")
	if has(flags, "-s", "--split-exp") {
		return []string{"."}
	}
	if !has(flags, "-i", "--inplace") {
		return nil
	}
	if len(ops) > 0 && slices.Contains([]string{"e", "eval", "ea", "eval-all"}, ops[0]) {
		ops = ops[1:]
	}
	if len(ops) > 1 && !has(flags, "--expression", "--from-file") {
		ops = ops[1:]
	}
	return ops
}

// rubyFiles are the files ruby edits in place, none without -i: its operands
// but the script, unless -e gives it.
func rubyFiles(rest []string) []string {
	flags, ops := getopt(rest, "eCEIr:FKTWix")
	if !has(flags, "-i") {
		return nil
	}
	if !has(flags, "-e") && len(ops) > 0 {
		ops = ops[1:]
	}
	return ops
}

// sedFiles are the files sed edits in place, with -i, its operands but the
// script unless -e or -f gives it, and those its script writes, as sedWrites
// reads it; --sandbox lets a script write none.
func (g Guard) sedFiles(rest []string) []string {
	text, from, out := sedScripts(rest)
	scripts := []string{text}
	for _, f := range from {
		text, err := g.readScript(f)
		if err != nil || len(text) > scriptLimit {
			out = append(out, "the files the sed script "+f+", which the guard cannot read, may write")
			continue
		}
		scripts = append(scripts, string(text))
	}
	for _, s := range scripts {
		names, runs := sedWrites(s)
		out = append(out, names...)
		if runs {
			out = append(out, scriptRuns)
		}
	}
	return out
}

// sedScripts are the script sed's flags or first operand give it, the files -f
// names, and the files it edits in place; the script is "" and there are no
// files of it with --sandbox, under which it writes none.
func sedScripts(rest []string) (script string, from, edits []string) {
	flags, ops := getopt(rest, "efl:i", "expression=", "file=", "line-length=", "in-place", "sandbox")
	scripts, from := flagsOf(flags, "-e", "--expression"), flagsOf(flags, "-f", "--file")
	if len(scripts)+len(from) == 0 && len(ops) > 0 {
		scripts, ops = ops[:1], ops[1:]
	}
	if has(flags, "-i", "--in-place") {
		edits = slices.Clone(ops)
	}
	if has(flags, "--sandbox") {
		return "", nil, edits
	}
	return strings.Join(scripts, "\n"), from, edits
}

// gitFiles are the files git's own reading commands write: what diff, log, and
// show are told to with --output.
func gitFiles(rest []string) []string {
	if cmd, args := gitSubcommand(rest); slices.Contains([]string{"diff", "log", "show"}, cmd) {
		return onDisk([]string{value(args, "--output")})
	}
	return nil
}

// gawkFiles are the files gawk edits in place, none without its inplace
// library: its operands but the program, unless -f gives it, and the
// assignments among them.
func gawkFiles(rest []string) []string {
	flags, ops := getopt(rest, "vFfeiEl", "include=", "file=", "source=", "assign=", "field-separator=", "exec=", "load=")
	if !slices.ContainsFunc(flagsOf(flags, "-i", "--include"), func(v string) bool { return strings.HasSuffix(strings.TrimSuffix(v, ".awk"), "inplace") }) {
		return nil
	}
	if !has(flags, "-f", "--file", "-e", "--source", "-E", "--exec") && len(ops) > 0 {
		ops = ops[1:]
	}
	return slices.DeleteFunc(ops, assignment.MatchString)
}

// edited are the files a text editor is given, or, when it is given none, or
// commands that may name others, the files those name.
func edited(rest []string) []string {
	flags, ops := getopt(rest, "cpuSTtwW", "cmd=", "version", "help", "headless", "clean")
	if has(flags, "--version", "--help", "-h") {
		return nil
	}
	out := slices.DeleteFunc(ops, func(w string) bool { return strings.HasPrefix(w, "+") })
	if len(out) == 0 || len(out) < len(ops) || has(flags, "-c", "--cmd", "-S") {
		return append(slices.Clone(out), editorNames)
	}
	return out
}

// findFiles are the files find writes itself: those -fprint and the actions
// like it name, and, with -delete, where it starts.
func findFiles(rest []string) []string {
	var out []string
	for i, w := range rest {
		switch w {
		case "-fprint", "-fprint0", "-fprintf", "-fls":
			if i+1 < len(rest) {
				out = append(out, rest[i+1])
			}
		case "-delete":
			end := slices.IndexFunc(rest, func(w string) bool { return strings.HasPrefix(w, "-") && w != "-H" && w != "-L" && w != "-P" })
			out = append(out, orHere(positionals(rest[:end], nil))...)
		}
	}
	return out
}

// makefiles are the names make looks for its makefile under.
var makefiles = []string{"GNUmakefile", "makefile", "Makefile"}

// makeFiles says what make may write that is no part of the project's own
// makefile (ADR-0414 § 5): a makefile -f names, or the one of the folder -C
// names, that git does not track, and the rules --eval gives it.
func (g Guard) makeFiles(rest []string) []string {
	flags, _ := getopt(rest, "CfIoWE", "file=", "makefile=", "directory=", "eval=", "include-dir=", "old-file=", "assume-old=", "what-if=", "new-file=", "assume-new=", "just-print", "dry-run", "recon")
	var out []string
	if has(flags, "-E", "--eval") {
		out = append(out, "the files the rules --eval gives it may write")
	}
	dir := ""
	for _, d := range flagsOf(flags, "-C", "--directory") {
		dir = in(dir, d)
	}
	names := flagsOf(flags, "-f", "--file", "--makefile")
	for _, f := range names {
		if f = in(dir, f); !g.tracked(f) {
			out = append(out, "the files the makefile "+f+", which git does not track, may write")
		}
	}
	if dir != "" && len(names) == 0 && !slices.ContainsFunc(makefiles, func(f string) bool { return g.tracked(in(dir, f)) }) {
		out = append(out, "the files the makefile in "+dir+", which git does not track, may write")
	}
	return out
}
