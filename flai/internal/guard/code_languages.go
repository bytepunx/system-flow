package guard

import (
	"regexp"
	"slices"
	"strings"
)

// writeModes are the letters of an open mode that write, in the languages that
// take C's modes.
const writeModes = "wax+"

// ticks matches a command in backticks where an expression may begin: a
// backtick in a pattern or a text, as Markdown has them, is none.
const ticks = "(?:^|[;,{=\\n]|=>|&&|\\|\\||\\{\\s*\\|[\\w, ]*\\||\\b(?:print|puts|p|say|echo|return|for|foreach|if|unless|while|chomp|scalar|split|join|die)\\b)[\\s(]*(`)"

// languages are the languages whose calls the guard knows by a table, by
// name; awk's and Tcl's code has a reader of its own.
var languages = map[string]func() *language{
	langLua:    built(luaCalls),
	langNode:   built(nodeCalls),
	langPerl:   built(perlCalls),
	langPHP:    built(phpCalls),
	langPython: built(pythonCalls),
	langR:      built(rCalls),
	langRuby:   built(rubyCalls),
}

// pythonCalls are Python's: open and what opens as it does, os, shutil, the
// archives, and the databases; a path object's methods are pythonMethods'.
var pythonCalls = &language{
	name:   langPython,
	before: `\w.`,
	writes: []writing{
		{call: `(?:(?:io|codecs|gzip|bz2|lzma|tarfile|builtins)\.)?open`, paths: []string{"0,file,filename,name"}, mode: "1,mode", modes: writeModes},
		{call: `os\.open`, paths: []string{"0,path"}, mode: "1,flags", modes: writeModes},
		{call: `os\.(?:remove|unlink|rmdir|removedirs|mkdir|makedirs|mknod|mkfifo|truncate)`, paths: []string{"0,path,name"}},
		{call: `os\.(?:rename|renames|replace|symlink|link)`, paths: []string{"0,src", "1,dst"}},
		{call: `shutil\.rmtree`, paths: []string{"0,path"}},
		{call: `shutil\.(?:copy|copy2|copyfile|copytree)`, paths: []string{"1,dst"}},
		{call: `shutil\.move`, paths: []string{"0,src", "1,dst"}},
		{call: `shutil\.make_archive`, paths: []string{"0,base_name"}},
		{call: `shutil\.unpack_archive`, paths: []string{"1,extract_dir"}, absent: "."},
		{call: `(?:zipfile\.)?ZipFile`, paths: []string{"0,file"}, mode: "1,mode", modes: writeModes},
		{call: `(?:urllib\.request\.)?urlretrieve`, paths: []string{"1,filename"}},
		{call: `sqlite3\.connect`, paths: []string{"0,database"}, unless: `:memory:|mode=ro\b|immutable=1`},
		{call: `shelve\.open`, paths: []string{"0,filename"}, mode: "1,flag", modes: "cnw", usual: "c"},
		{call: `dbm\.(?:\w+\.)?open`, paths: []string{"0,file"}, mode: "1,flag", modes: "cnw"},
		{call: `(?:logging\.)?(?:handlers\.)?\w*FileHandler`, paths: []string{"0,filename"}},
		{call: `logging\.basicConfig`, paths: []string{",filename"}},
		{call: `tempfile\.\w+`, paths: []string{",dir"}},
	},
	hides: patterns(
		`(\bimport\s+[^\n;]*\b(?:os|shutil|io|codecs|pathlib)\s+as\b)`,
		`(\bfrom\s+(?:os|shutil)\s+import\s+[^\n;]*(?:\*|\b(?:open|remove|unlink|rmdir|removedirs|mkdir|makedirs|mknod|mkfifo|truncate|rename|renames|replace|symlink|link|rmtree|copy|copy2|copyfile|copytree|move|make_archive|unpack_archive)\b))`,
		`(=\s*(?:io\.)?open\s*(?:$|[\n;,)]))`,
		`(\binplace\s*=\s*(?:True|1)\b[^\n]*)`,
	),
	runs: patterns(
		`\b(subprocess\b)`,
		`(?:^|[^\w])(os\.(?:system|popen|exec\w+|spawn\w+|posix_spawnp?|startfile)\b)`,
		`(\bfrom\s+os\s+import\s+[^\n;]*\b(?:system|popen|exec\w+|spawn\w+|posix_spawnp?)\b)`,
		`\b(pty\.\w+)`,
		`\b(create_subprocess_\w+)`,
		`(?:^|[^\w.])((?:eval|exec|compile|execfile|__import__)\s*\()`,
		`\b(builtins\.(?:eval|exec|compile))`,
		`\b(import_module\b|importlib\.(?:util|machinery|reload))`,
		`\b(runpy\b|ctypes\b|cffi\b)`,
	),
	more: pythonMethods,
}

// pathMethods matches a call of a path object's method that writes, or of an
// open method.
var pathMethods = regexp.MustCompile(`\.\s*(write_text|write_bytes|touch|unlink|rmdir|mkdir|rename|replace|symlink_to|hardlink_to|open|extractall|extract)\s*\(`)

// moduleReceiver matches a module whose function of a method's name the
// table of the language judges, at the end of the text before it.
var moduleReceiver = regexp.MustCompile(`(?:^|[^\w])(?:os|shutil|io|codecs|gzip|bz2|lzma|tarfile|shelve|dbm|dbm\.\w+|builtins)\s*$`)

// pathObject matches a path object made by a call at the end of the text
// before a method's name, and pathClass the class itself, whose method takes
// the object as its first argument.
var (
	pathObject = regexp.MustCompile(`\bPath\([^()]*\)\s*$`)
	pathClass  = regexp.MustCompile(`\bPath\s*$`)
)

// openMode matches a string that is the mode of an open, and no name.
var openMode = regexp.MustCompile(`^[rwaxbtU+]{1,4}$`)

// archives matches a text that reads an archive, whose extract and extractall
// write, as pandas's do not.
var archives = regexp.MustCompile(`\b(?:zipfile|tarfile)\b`)

// pythonMethods are the writes of the methods Python's path objects have, and
// of an archive's extract: a method of a path made of one literal writes that
// file, and one of any other object a file the guard cannot tell.
func pythonMethods(l *language, text string) wrote {
	var out wrote
	for _, at := range pathMethods.FindAllStringSubmatchIndex(text, -1) {
		before, name := text[:at[0]], text[at[2]:at[3]]
		if moduleReceiver.MatchString(before) {
			continue
		}
		args, ok := callArguments(text[at[1]:], true)
		if !ok {
			return wrote{files: out.files, unread: unnamed(l.name, text[at[2]:])}
		}
		if pathClass.MatchString(before) && len(args) > 0 {
			before, args = args[0], args[1:]
		}
		var names []string
		switch name {
		case "extract", "extractall":
			if !archives.MatchString(text) {
				continue
			}
			spec := "0,path"
			if name == "extract" {
				spec = "1,path"
			}
			if to, given := argument(args, spec); given {
				names = append(names, to)
			} else {
				out.files = append(out.files, ".")
			}
		case "open":
			mode, given := argument(args, "0,mode")
			value, literal := l.literal(mode)
			if _, named := argument(args, ",mode"); given && !literal && (named || pathObject.MatchString(before)) {
				return wrote{files: out.files, unread: unnamed(l.name, text[lineStart(text, at[0]):])}
			}
			if !literal || !openMode.MatchString(value) || !strings.ContainsAny(value, writeModes) {
				continue
			}
			fallthrough
		default:
			if name == "rename" || name == "replace" {
				to, given := argument(args, "0,target")
				if !given || name == "replace" && (len(args) != 1 || strings.HasPrefix(to, "{")) {
					// a table's rename, which names its columns, and a
					// string's replace, which takes two
					continue
				}
				names = append(names, to)
			}
			file, literal := l.received(before)
			if !literal {
				return wrote{files: out.files, unread: unnamed(l.name, text[lineStart(text, at[0]):])}
			}
			out.files = append(out.files, file)
		}
		for _, n := range names {
			file, ok := l.file(n)
			if !ok {
				return wrote{files: out.files, unread: unnamed(l.name, text[at[2]:])}
			}
			out.files = append(out.files, file)
		}
	}
	return out
}

// lineStart is where the line, or the statement, that holds text[at] begins.
func lineStart(text string, at int) int {
	return strings.LastIndexAny(text[:at], "\n;") + 1
}

// nodeCalls are JavaScript's: those of the fs module, counted only in a text
// that names it, and Bun's and Deno's own.
var nodeCalls = &language{
	name:   langNode,
	before: `\w$`,
	writes: []writing{
		{call: `(?:writeFile|appendFile|truncate|mkdir|mkdtemp|rm|rmdir|unlink)(?:Sync)?|createWriteStream`, paths: []string{"0"}, needs: nodeFiles},
		{call: `(?:rename|symlink|link)(?:Sync)?`, paths: []string{"0", "1"}, needs: nodeFiles},
		{call: `(?:copyFile|cp)(?:Sync)?`, paths: []string{"1"}, needs: nodeFiles},
		{call: `open(?:Sync)?`, paths: []string{"0"}, mode: "1", modes: writeModes, needs: nodeFiles},
		{call: `Bun\.write`, paths: []string{"0"}},
		{call: `Deno\.(?:writeTextFile|writeFile|mkdir|remove|truncate|create)(?:Sync)?`, paths: []string{"0"}},
		{call: `Deno\.(?:rename|symlink|link)(?:Sync)?`, paths: []string{"0", "1"}},
		{call: `Deno\.copyFile(?:Sync)?`, paths: []string{"1"}},
		{call: `Deno\.open(?:Sync)?`, paths: []string{"0"}, mode: "1", modes: writeModes},
	},
	hides: patterns(
		`(\bBun\.file\([^)]*\)\s*\.\s*(?:writer|write|delete|unlink)\b)`,
		// one of fs's kept under another name, handed on, or called through one
		`(\.\s*`+nodeWrites+`\s*(?:$|[\n;,)\]}|]|\.\s*(?:bind|call|apply)\b))`,
		`(\[\s*["']`+nodeWrites+`["']\s*\])`,
		`(\b`+nodeWrites+`\s*(?::|\bas\b)\s*\w)`,
	),
	runs: patterns(
		`\b(child_process\b)`,
		`(?:^|[^\w.$])((?:eval|Function)\s*\()`,
		`\b(new\s+Function\b|new\s+Worker\b|worker_threads\b)`,
		`(["'](?:node:)?vm["'])`,
		`\b(process\.(?:binding|dlopen|_linkedBinding)\b)`,
		`\b(Bun\.(?:spawn|spawnSync|\$)|Deno\.(?:run|Command|dlopen)\b)`,
		`(\bimport\s*\{[^}]*\$[^}]*\}\s*from\s*["']bun["'])`,
	),
}

// nodeWrites matches a function of fs that writes by a name nothing else has.
const nodeWrites = `(?:(?:writeFile|appendFile|truncate|mkdtemp|copyFile|rmdir|unlink|symlink|mkdir)(?:Sync)?|(?:rm|cp|open|link|rename)Sync|createWriteStream)`

// nodeFiles matches a JavaScript text that names Node's fs module.
const nodeFiles = `\bfs\b|\bfsp\b`

// perlCalls are Perl's, which may go without parentheses; its open, whose
// mode may be part of the path, is perlOpens'.
var perlCalls = &language{
	name:   langPerl,
	before: `\w$@%>/-`,
	bare:   true,
	quoted: regexp.MustCompile(`[$@]`),
	writes: []writing{
		{call: `unlink|mkdir|rmdir|truncate|make_path|mkpath|remove_tree|rmtree|write_file|append_file|spew`, paths: []string{"0"}},
		{call: `unlink|make_path|mkpath|remove_tree|rmtree`, paths: []string{"1"}, unless: `^[^,]*$|\{`},
		{call: `rename|symlink|link`, paths: []string{"0", "1"}},
		{call: `copy|cp`, paths: []string{"1"}, needs: `File::Copy`},
		{call: `move|mv`, paths: []string{"0", "1"}, needs: `File::Copy`},
	},
	hides: patterns(`(?:^|[;{\s])((?:unlink|rmdir|mkdir)\s*(?:$|[;}]|glob\b|<))`, `\b(sysopen\b)`, `\b((?:IO::File|FileHandle)\s*->\s*new\b[^;\n]*[,>])`, `(->\s*spew\w*)`),
	runs: patterns(
		ticks,
		`(?:^|[^\w$@%>/-])((?:system|exec|readpipe|syscall)(?:\s*[($@{]|\s+["']))`,
		`(?:^|[^\w$@%>/-])(qx\s*[^\w\s,;=)])`,
		`(?:^|[^\w$@%>/-])((?:eval|do)(?:\s*[($]|\s+["']))`,
		statement+`((?:system|exec|readpipe|syscall|eval|do)(?:["']|\s+(?:\w|<[\w$]|\\)))`,
		statement+`((?:system|exec|readpipe|syscall|eval|do)\s+q\W)`,
		`(?:^|[^\w$@%>/-])(eval\s*(?:$|;))`,
		`\b(IPC::\w+)`,
	),
	more: perlOpens,
}

// perlOpen matches a call of Perl's open, with its file handle.
var perlOpen = regexp.MustCompile(`(?:^|[^\w$@%>/-])(open)\b\s*(\()?\s*(?:my\b|our\b|local\b|[A-Z$*]|[a-z]\w*\s*,)`)

// lowercase matches a file handle named in small letters, which reads as a word
// of a text does.
var lowercase = regexp.MustCompile(`^[a-z]\w*\s*,`)

// perlOpens are the files Perl's open writes: its third argument when the
// second is a mode that writes, or what follows the mode in the second; one
// with a | starts a program.
func perlOpens(l *language, text string) wrote {
	var out wrote
	for _, at := range perlOpen.FindAllStringSubmatchIndex(text, -1) {
		call, paren := text[at[2]:], at[4] >= 0
		begin := at[3]
		if paren {
			begin = at[5]
		}
		if handle := strings.TrimLeft(text[begin:], " \t"); !paren && lowercase.MatchString(handle) && !beginsStatement(text, at[2]) {
			continue
		}
		args, ok := callArguments(text[begin:], paren)
		if !ok {
			return wrote{files: out.files, unread: unnamed(l.name, call)}
		}
		if len(args) < 2 {
			continue
		}
		mode, literal := l.literal(args[1])
		if !literal {
			// "<$file" reads whatever the variable holds
			mode = strings.TrimLeft(strings.TrimSpace(args[1]), `"'`)
			if strings.HasPrefix(strings.TrimSpace(mode), "<") {
				continue
			}
			return wrote{files: out.files, unread: unnamed(l.name, call)}
		}
		mode = strings.TrimSpace(mode)
		if strings.HasPrefix(mode, "|") || strings.HasSuffix(mode, "|") || strings.HasPrefix(mode, "-|") {
			return wrote{files: out.files, unread: startsProgram(l.name, call)}
		}
		file := strings.TrimLeft(mode, "+<>")
		if !strings.ContainsAny(mode[:len(mode)-len(file)], "+>") {
			continue
		}
		if file = strings.TrimSpace(file); len(args) > 2 {
			// what is left is an encoding, as in >:utf8
			if file, ok = l.file(args[2]); !ok {
				return wrote{files: out.files, unread: unnamed(l.name, call)}
			}
		}
		if file != "" && !strings.HasPrefix(file, "&") {
			out.files = append(out.files, file)
		}
	}
	return out
}

// rubyCalls are Ruby's, which may go without parentheses.
var rubyCalls = &language{
	name:   langRuby,
	before: `\w.$@`,
	bare:   true,
	quoted: regexp.MustCompile(`#[{$@]`),
	writes: []writing{
		{call: `(?:(?:File|IO)(?:\.|::)(?:open|new)|(?:Kernel\.)?open)`, paths: []string{"0"}, mode: "1,mode", modes: writeModes},
		{call: `(?:File|IO)(?:\.|::)(?:write|binwrite|truncate|mkfifo)|File(?:\.|::)(?:delete|unlink)|Dir(?:\.|::)(?:mkdir|rmdir|delete|unlink)`, paths: []string{"0"}},
		{call: `File(?:\.|::)(?:rename|symlink|link)`, paths: []string{"0", "1"}},
		{call: `FileUtils(?:\.|::)(?:rm|rm_f|rm_r|rm_rf|remove|rmtree|mkdir|mkdir_p|makedirs|mkpath|rmdir|touch|remove_dir|remove_file|remove_entry)`, paths: []string{"0"}},
		{call: `FileUtils(?:\.|::)(?:cp|cp_r|copy|copy_file|copy_entry|install)`, paths: []string{"1"}},
		{call: `FileUtils(?:\.|::)(?:mv|move|ln|ln_s|ln_sf|link|symlink)`, paths: []string{"0", "1"}},
	},
	hides: patterns(`\b(include\s+FileUtils\b)`, `\b(Pathname\b[^\n;]*\.(?:write|binwrite|delete|unlink|rmtree|mkpath|mkdir|rmdir|rename)\b)`),
	runs: patterns(
		ticks,
		`(?:^|[^\w.$@:]|::)((?:system|exec|spawn|eval|load|syscall)(?:\s*[(%$@]|\s+["']))`,
		statement+`((?:system|exec|spawn|eval|load|syscall)(?:["']|\s+(?:\w|\*\w|\[|<<)))`,
		`(?:^|[^\w])((?:Kernel|Process)\.(?:system|exec|spawn|load|eval)\b)`,
		`(?:^|[^\w])((?:instance|class|module)_eval\b|binding\.eval\b)`,
		`(?:^|[^\w])(%x\W)`,
		`\b(IO\.popen\b|Open3\b|PTY\b)`,
		`(?:^|[^\w.$@:])((?:IO\.\w+|open)\s*\(?\s*["']\|)`,
	),
}

// phpCalls are PHP's.
var phpCalls = &language{
	name:   langPHP,
	before: `\w$>`,
	quoted: regexp.MustCompile(`\$`),
	writes: []writing{
		{call: `(?i:file_put_contents|unlink|mkdir|rmdir|touch)`, paths: []string{"0,filename,directory"}},
		{call: `(?i:rename|symlink|link)`, paths: []string{"0", "1"}},
		{call: `(?i:copy|move_uploaded_file)`, paths: []string{"1"}},
		{call: `(?i:fopen|SplFileObject)`, paths: []string{"0,filename"}, mode: "1,mode", modes: "waxc+"},
	},
	hides: patterns(`(?i)(->\s*(?:extractTo|openFile)\s*\()`),
	runs: patterns(
		ticks,
		`(?i)(?:^|[^\w$>:]|[^:]:)((?:exec|system|passthru|shell_exec|popen|proc_open|pcntl_exec|eval|assert|create_function|dl)\s*\()`,
	),
}

// luaCalls are Lua's.
var luaCalls = &language{
	name:   langLua,
	before: `\w.:`,
	writes: []writing{
		{call: `io\.open`, paths: []string{"0"}, mode: "1", modes: writeModes},
		{call: `io\.output|os\.remove|lfs\.(?:mkdir|rmdir|touch)`, paths: []string{"0"}},
		{call: `os\.rename|lfs\.link`, paths: []string{"0", "1"}},
	},
	hides: patterns(`(=\s*(?:io\.(?:open|output)|os\.(?:remove|rename))\s*(?:$|[\n;,)]))`),
	runs: patterns(
		`\b(os\.execute\b|io\.popen\b)`,
		`(?:^|[^\w.:])((?:load|loadstring|dofile|loadfile)\s*[("'\[])`,
		`\b(ffi\b)`,
	),
}

// rCalls are R's.
var rCalls = &language{
	name:   langR,
	before: `\w.$`,
	writes: []writing{
		{call: `writeLines|writeBin|writeChar|write\.(?:csv2?|table|dcf)|saveRDS|write_\w+|dput`, paths: []string{"1,con,file,path"}},
		{call: `write`, paths: []string{"1,file"}, absent: "."},
		{call: `cat|save|dump|capture\.output|save\.image`, paths: []string{",file"}},
		{call: `sink|file\.(?:create|remove|append)|unlink|dir\.create|ggsave`, paths: []string{"0,file,x,path,filename"}},
		{call: `file\.(?:rename|symlink|link)`, paths: []string{"0,from", "1,to"}},
		{call: `file\.copy`, paths: []string{"1,to"}},
		{call: `download\.file`, paths: []string{"1,destfile"}},
		{call: `(?:file|gzfile|bzfile|xzfile)`, paths: []string{"0,description"}, mode: "1,open", modes: "wa+"},
		{call: `pdf|png|jpeg|svg|tiff|bmp|postscript`, paths: []string{"0,file,filename"}, absent: "."},
		{call: `untar|unzip`, paths: []string{",exdir"}, absent: ".", unless: `\blist\s*=\s*T`},
	},
	runs: patterns(
		`(?:^|[^\w.$])((?:system2?|shell|pipe|source|sys\.source|eval|dyn\.load)\s*\()`,
		`\b(processx\b)`,
	),
}

// tclOpens matches Tcl's open where a command begins, with its path and its
// mode, and tclFiles its file command's forms that write, with their words.
var (
	tclOpens = regexp.MustCompile(`(?:^|[\[;\n{])\s*(open\s+(\{[^}]*\}|"[^"]*"|[^\s;\]]+)(?:\s+(\{[^}]*\}|"[^"]*"|[^\s;\]]+))?)`)
	tclFiles = regexp.MustCompile(`(?:^|[\[;\n{])\s*(file\s+(?:delete|rename|copy|mkdir|link)\b([^\n;\]]*))`)
	tclRuns  = regexp.MustCompile(`(?:^|[\[;\n{])\s*((?:exec|eval|source|uplevel|subst|load)\s|open\s+["{]?\|)`)
)

// tclWrites are the files Tcl code writes: what it opens in a mode that
// writes, and what file deletes, renames, copies, makes, or links.
func tclWrites(text string) wrote {
	if at := tclRuns.FindStringSubmatchIndex(text); at != nil {
		return wrote{unread: startsProgram(langTcl, text[at[2]:])}
	}
	var words []string
	for _, m := range tclOpens.FindAllStringSubmatch(text, -1) {
		if strings.ContainsAny(m[3], "wa+") || strings.Contains(m[3], "WR") || strings.Contains(m[3], "$") {
			words = append(words, m[2])
		}
	}
	for _, m := range tclFiles.FindAllStringSubmatch(text, -1) {
		words = append(words, strings.Fields(m[2])...)
	}
	var out wrote
	for _, w := range words {
		if slices.Contains([]string{"-force", "--", "-symbolic", "-hard"}, w) {
			continue
		}
		file := strings.Trim(w, `"{}`)
		if strings.ContainsAny(file, `$[\`) {
			return wrote{files: out.files, unread: unnamed(langTcl, w)}
		}
		out.files = append(out.files, file)
	}
	return out
}
