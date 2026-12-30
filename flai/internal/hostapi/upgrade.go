package hostapi

// The template upgrade session (S-1019, ADR-0398 §8): upgrade.status and
// upgrade.file, reads under no host action, answer the template version the
// project is at, the newest the template offers, and the open session with
// its files, and one file's lines and blocks with each block's conversation,
// from the session's own code, flai/internal/upgrade, in the main checkout;
// upgrade.start, upgrade.approve, upgrade.block (S-1021), upgrade.finish,
// and upgrade.abandon, writes under the template-upgrade host action, run
// flai upgrade start, approve, block, finish, and abandon in the main
// checkout, so that the session's own command runs and its refusal is the
// answer. upgrade.status lists the template's tags with
// git, and both reads may send an approved file changed on disk back to
// pending, saving the session, so neither is on guard.HostAPIReads.
//
// A story's rebase merge (S-1027, ADR-0400 §8) has methods of its own on the
// same code: merge.status and merge.file, reads under no host action,
// answer the story's merge with its files, and one file's lines and blocks,
// and merge.block, a write under the rebase-merge host action, runs flai
// upgrade block --story in the main checkout. The reads may send an approved
// file changed on disk back to pending, saving the merge, so neither is on
// guard.HostAPIReads either.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/template"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// upgradeLongWrite is how long upgrade.start and upgrade.finish may run,
// detached from the request's connection: a start fetches and renders the
// template twice, the new one and the old as the merge base, and a finish
// runs flai check --strict on the worktree and merges.
const upgradeLongWrite = 15 * time.Minute

// UpgradeStatus is upgrade.status's answer.
type UpgradeStatus struct {
	// At is the template version the project is at: its lock's, or its
	// manifest's template.version without a lock, as flai upgrade reads it.
	At string `json:"at"`
	// Newest is the newest version the template offers: its newest release
	// tag's for a git template, or a local template directory's
	// template.yaml version; "" when it cannot be told, with why in
	// NewestWhy.
	Newest string `json:"newest"`
	// NewestRef is the tag Newest is released as, such as v1.0.60; "" for a
	// local template or when Newest is "".
	NewestRef string `json:"newest_ref"`
	// NewestWhy says why Newest is "", such as a template with no release
	// tags or a listing that failed; "" when Newest is told.
	NewestWhy string `json:"newest_why,omitempty"`
	// Template is the template's repository as the manifest names it.
	Template string `json:"template"`
	// Session is the open session as flai upgrade status --json prints it,
	// its worktree from the project's root; nil when none is open.
	Session *upgrade.Status `json:"session"`
}

// strictParams reads params into v, refusing what is not an object and any
// field v does not name, with hint saying what to give.
func strictParams[T any](raw json.RawMessage, hint string) (T, *channel.Error) {
	var v T
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return v, nil
	}
	if trimmed[0] != '{' {
		return v, bad("params are an object: %s", hint)
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return v, bad("params: %s; %s", strings.TrimPrefix(err.Error(), "json: "), hint)
	}
	return v, nil
}

// upgradePath checks a path of the session, as upgrade.status lists it, and
// answers it cleaned with forward slashes: from the project's root, never
// absolute, climbing out, a flag, or more than one line.
func upgradePath(v string) (string, *channel.Error) {
	return sessionFilePath(v, "the template upgrade", "upgrade.status")
}

// sessionFilePath checks a path of a session, named by what, as the method
// lister lists it, and answers it as upgradePath does.
func sessionFilePath(v, what, lister string) (string, *channel.Error) {
	clean := path.Clean(filepath.ToSlash(v))
	if v == "" || strings.ContainsAny(v, "\x00\n\r") || filepath.IsAbs(v) || strings.HasPrefix(clean, "/") ||
		clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "-") {
		return "", bad("%q is not a path of %s: give one from the project's root as %s lists it, with no .. and no leading -", v, what, lister)
	}
	return clean, nil
}

// upgradeStatusParams checks upgrade.status's params: none.
func upgradeStatusParams(raw json.RawMessage) *channel.Error {
	_, e := strictParams[struct{}](raw, "upgrade.status takes no params; give {}")
	return e
}

// upgradeFileParams checks upgrade.file's params and answers its path.
func upgradeFileParams(raw json.RawMessage) (string, *channel.Error) {
	in, e := strictParams[struct {
		Path string `json:"path"`
	}](raw, `give path alone, a file of the template upgrade as upgrade.status lists it, such as {"path":"CLAUDE.md"}`)
	if e != nil {
		return "", e
	}
	return upgradePath(in.Path)
}

// upgradeAt is the template version the project at root is at, as flai
// upgrade reads it: its lock's, or mt's version when the lock is absent,
// names none, or cannot be read.
func upgradeAt(root string, mt manifest.Template) string {
	lk, err := lock.Load(root)
	if err != nil {
		lk = nil
	}
	return upgrade.ProjectVersion(mt, lk)
}

// localTemplate is the directory repo names, from the project's root at root
// when relative, and whether it is one; a URL is none.
func localTemplate(root, repo string) (string, bool) {
	if strings.Contains(repo, "://") || strings.HasPrefix(repo, "git@") {
		return "", false
	}
	dir := config.ExpandHome(repo)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return dir, template.IsLocal(dir)
}

// newestTemplate is the newest version the template repo offers the project
// at root, the tag it is released as, and why neither can be told: a local
// directory's template.yaml version, or a git template's newest release
// tag, listed with r.
func newestTemplate(r execx.Runner, root, repo string) (version, ref, why string) {
	if repo == "" {
		return "", "", "the project's " + manifest.File + " names no template.repo, so no newer template can be looked for"
	}
	if dir, ok := localTemplate(root, repo); ok {
		m, err := template.LoadManifest(dir)
		if err != nil {
			return "", "", hostRelative(root, fmt.Sprintf("cannot read the local template %s: %v", repo, err))
		}
		return m.Version, "", ""
	}
	rm, err := template.ListRemote(r, repo)
	if err != nil {
		return "", "", hostRelative(root, err.Error())
	}
	tag, ok := rm.Latest()
	if !ok {
		return "", "", "the template " + repo + " has no release tags, so none is newer than another"
	}
	return tag.Version, tag.Name, ""
}

// upgradeShown is st as the dashboard is shown it: the session's worktree
// and base reason with no path of the host's under root.
func upgradeShown(root string, st *upgrade.Status) *upgrade.Status {
	s := *st.Session
	s.Worktree = hostRelative(root, s.Worktree)
	s.BaseReason = hostRelative(root, s.BaseReason)
	s.Repo = hostRelative(root, s.Repo)
	out := *st
	out.Session = &s
	return &out
}

// upgradeStatusDo answers upgrade.status: the version the project is at,
// the newest the template offers, its tags listed with git(ctx), and the
// open session, or none, whatever the host action says. Its build has
// checked its params.
func upgradeStatusDo(git func(ctx context.Context) execx.Runner) func(context.Context, Host, channel.Project, json.RawMessage) (any, *channel.Error) {
	return func(ctx context.Context, _ Host, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
		m, err := manifest.Load(filepath.Join(p.Root, manifest.File))
		if err != nil {
			return nil, failed(errors.New(hostRelative(p.Root, err.Error())))
		}
		out := UpgradeStatus{At: upgradeAt(p.Root, m.Template), Template: hostRelative(p.Root, m.Template.Repo)}
		out.Newest, out.NewestRef, out.NewestWhy = newestTemplate(git(ctx), p.Root, m.Template.Repo)
		st, err := upgrade.StatusOf(p.Root)
		switch {
		case errors.Is(err, upgrade.ErrNoSession):
		case err != nil:
			return nil, failed(errors.New(hostRelative(p.Root, err.Error())))
		default:
			out.Session = upgradeShown(p.Root, st)
		}
		return out, nil
	}
}

// upgradeFileDo answers upgrade.file: a file of the open session, its blocks
// as flai upgrade start left it with their decisions and notes, and its
// lines as the worktree holds it now, each with its class, as flai upgrade
// status <path> --json prints them. With no session open it is refused, and
// a path the session does not hold is not found.
func upgradeFileDo(_ context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	rel, e := upgradeFileParams(raw)
	if e != nil {
		return nil, e
	}
	s, err := upgrade.Load(p.Root)
	if err == nil && s.File(rel) == nil {
		return nil, &channel.Error{Code: NotFound, Message: fmt.Sprintf("the template upgrade from %s to %s did not change %s, so it is not among the session's files: give a path upgrade.status lists", s.From, s.To, rel)}
	}
	var fb *upgrade.FileBlocks
	if err == nil {
		fb, err = upgrade.StartBlocks(p.Root, rel)
	}
	switch {
	case errors.Is(err, upgrade.ErrNoSession):
		return nil, &channel.Error{Code: Rule, Message: err.Error()}
	case err != nil:
		return nil, failed(errors.New(hostRelative(p.Root, err.Error())))
	}
	return fb, nil
}

var (
	// templateRef is a template ref upgrade.start passes as --ref: a branch,
	// a tag, or a commit, never a flag.
	templateRef = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/+-]{0,199}$`)
	// templateVar is a template variable as upgrade.start passes it as
	// --var: a name of one word, =, and a value of one line.
	templateVar = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*=[^\x00\n\r]*$`)
	// trailerLine is a trailer upgrade.finish ends the merge commit with,
	// such as Co-Authored-By: Name <name@example.com>.
	trailerLine = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*: [^\x00\n\r]+$`)
)

// upgradeStartArgs is upgrade.start's command line: flai upgrade start,
// with --ref for the ref given and --var for each variable, as the shell
// takes them.
func upgradeStartArgs(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := strictParams[struct {
		Ref       string   `json:"ref"`
		Vars      []string `json:"vars"`
		RequestID string   `json:"request_id"`
	}](raw, `give ref, the template version to apply, and vars, name=value each, both optional, such as {"ref":"1.0.60","vars":["team=billing"]}`)
	if e != nil {
		return nil, "", e
	}
	args := []string{"upgrade", "start"}
	if in.Ref != "" {
		if !templateRef.MatchString(in.Ref) || strings.Contains(in.Ref, "..") {
			return nil, "", bad("%q is not a template ref: give a release such as 1.0.60, a tag, a branch, or a commit, or leave ref out for the version flai upgrade would apply", in.Ref)
		}
		args = append(args, "--ref="+in.Ref)
	}
	for _, v := range in.Vars {
		if !templateVar.MatchString(v) {
			return nil, "", bad("%q is not a template variable: give name=value, the name one word and the value one line, such as team=billing", v)
		}
		args = append(args, "--var="+v)
	}
	return args, "", nil
}

// upgradeApproveArgs is upgrade.approve's command line: flai upgrade approve
// with the paths given, or --all, refused when given both or neither, as
// flai upgrade approve refuses them.
func upgradeApproveArgs(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := strictParams[struct {
		Paths     []string `json:"paths"`
		All       bool     `json:"all"`
		RequestID string   `json:"request_id"`
	}](raw, `give paths, the files to approve as upgrade.status lists them, or all true for every pending file, such as {"paths":["CLAUDE.md"]}`)
	if e != nil {
		return nil, "", e
	}
	switch {
	case in.All && len(in.Paths) > 0:
		return nil, "", bad("give paths or all, not both: all approves every pending file of the template upgrade")
	case in.All:
		return []string{"upgrade", "approve", "--all"}, "", nil
	case len(in.Paths) == 0:
		return nil, "", bad("give the paths to approve, as upgrade.status lists them, or all true for every pending file")
	}
	args := []string{"upgrade", "approve", "--"}
	for _, v := range in.Paths {
		rel, e := upgradePath(v)
		if e != nil {
			return nil, "", e
		}
		args = append(args, rel)
	}
	return args, "", nil
}

// The actions upgrade.block takes, each run as its flai upgrade block flag.
const (
	blockRestore = "restore"
	blockApprove = "approve"
	blockSay     = "say"
)

// blockParams are a block action's params, upgrade.block's and, with its
// story, merge.block's.
type blockParams struct {
	Story     string  `json:"story"`
	Path      string  `json:"path"`
	Block     int     `json:"block"`
	Action    string  `json:"action"`
	Text      *string `json:"text"`
	RequestID string  `json:"request_id"`
}

// upgradeBlockArgs is upgrade.block's command line: flai upgrade block with
// the action given as its flag, --restore, --approve, or --say with the
// text, then the file's path and the block's number. The text is given for
// say alone, and not blank.
func upgradeBlockArgs(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := strictParams[struct {
		Path      string  `json:"path"`
		Block     int     `json:"block"`
		Action    string  `json:"action"`
		Text      *string `json:"text"`
		RequestID string  `json:"request_id"`
	}](raw, `give path, a file of the template upgrade as upgrade.status lists it, block, its block's number from 1 as upgrade.file lists it, and action, restore, approve, or say, with text for say alone, such as {"path":"CLAUDE.md","block":2,"action":"say","text":"keep the project's build line"}`)
	if e != nil {
		return nil, "", e
	}
	rel, e := upgradePath(in.Path)
	if e != nil {
		return nil, "", e
	}
	tail, e := blockAction(blockParams{Path: rel, Block: in.Block, Action: in.Action, Text: in.Text}, "upgrade.file")
	if e != nil {
		return nil, "", e
	}
	return append([]string{"upgrade", "block"}, tail...), "", nil
}

// mergeBlockArgs is merge.block's command line: flai upgrade block --story
// with the story given, then as upgrade.block's (ADR-0400 §8).
func mergeBlockArgs(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := strictParams[blockParams](raw, `give story, the story whose rebase merge holds the block, path, a file of its merge as merge.status lists it, block, its block's number from 1 as merge.file lists it, and action, restore, approve, or say, with text for say alone, such as {"story":"S-0042","path":"flai/cmd/root.go","block":1,"action":"say","text":"keep both flags"}`)
	if e != nil {
		return nil, "", e
	}
	story, e := mergeStoryParam(in.Story)
	if e != nil {
		return nil, "", e
	}
	if in.Path, e = sessionFilePath(in.Path, story+"'s rebase merge", "merge.status"); e != nil {
		return nil, "", e
	}
	tail, e := blockAction(in, "merge.file")
	if e != nil {
		return nil, "", e
	}
	return append([]string{"upgrade", "block", "--story=" + story}, tail...), "", nil
}

// blockAction is what follows flai upgrade block for in's action on block
// in.Block of in.Path, already checked: the action's flag, --restore,
// --approve, or --say with the text, then --, the path, and the block's
// number. The text is given for say alone, and not blank; lister is the
// method that lists the file's blocks.
func blockAction(in blockParams, lister string) ([]string, *channel.Error) {
	rel := in.Path
	if in.Block < 1 {
		return nil, bad("block %d is not a block of %s: give its number from 1, as %s lists the file's blocks", in.Block, rel, lister)
	}
	var flag string
	switch in.Action {
	case blockRestore, blockApprove:
		if in.Text != nil {
			return nil, bad("text goes with the say action alone: leave it out to %s block %d of %s, or give action say to add it to the block's conversation", in.Action, in.Block, rel)
		}
		flag = "--" + in.Action
	case blockSay:
		if in.Text == nil || strings.TrimSpace(*in.Text) == "" {
			return nil, bad("say needs text, not blank: give what you have to say about block %d of %s", in.Block, rel)
		}
		if strings.ContainsRune(*in.Text, 0) {
			return nil, bad("the text to say on block %d of %s holds a NUL byte: give text alone", in.Block, rel)
		}
		flag = "--say=" + strings.TrimSpace(*in.Text)
	default:
		return nil, bad("%q is not an action on a block: give restore to put back the lines the merge dropped, approve to keep the block as it is on disk, or say with text to add to its conversation", in.Action)
	}
	return []string{flag, "--", rel, strconv.Itoa(in.Block)}, nil
}

// upgradeFinishArgs is upgrade.finish's command line: flai upgrade finish,
// its merge commit ended by the dashboard's trailer, as every commit the
// dashboard asks for is, and each trailer given.
func upgradeFinishArgs(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := strictParams[struct {
		Trailers  []string `json:"trailers"`
		RequestID string   `json:"request_id"`
	}](raw, `give trailers, the lines that end the merge commit, optional, such as {"trailers":["Co-Authored-By: Name <name@example.com>"]}`)
	if e != nil {
		return nil, "", e
	}
	args := []string{"upgrade", "finish", "--trailer=" + Trailer}
	for _, v := range in.Trailers {
		if !trailerLine.MatchString(v) {
			return nil, "", bad("%q is not a trailer: give one line, Key: value, such as Co-Authored-By: Name <name@example.com>", v)
		}
		args = append(args, "--trailer="+v)
	}
	return args, "", nil
}

// upgradeAbandonArgs is upgrade.abandon's command line: flai upgrade
// abandon, which takes nothing.
func upgradeAbandonArgs(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	if _, e := strictParams[struct {
		RequestID string `json:"request_id"`
	}](raw, "upgrade.abandon takes nothing but its request_id"); e != nil {
		return nil, "", e
	}
	return []string{"upgrade", "abandon"}, "", nil
}

// upgradeVersions names a session's versions as flai upgrade prints them.
func upgradeVersions(s upgrade.Session) string {
	return fmt.Sprintf("from %s to %s", s.From, s.To)
}

// describeUpgrade says for the journal what a template upgrade write did,
// said from flai's answer; flai's refusal, a Rule, is refused.
func describeUpgrade(said func(data json.RawMessage) string) func(res any, err *channel.Error) (outcome, detail string) {
	return func(res any, err *channel.Error) (string, string) {
		if err != nil && err.Code == Rule {
			return "refused", err.Message
		}
		if err != nil {
			return "failed", err.Message
		}
		w, _ := res.(Written)
		return "done", said(w.Data)
	}
}

// describeUpgradeStart says which session upgrade.start opened.
func describeUpgradeStart(data json.RawMessage) string {
	var s upgrade.Session
	_ = json.Unmarshal(data, &s)
	return fmt.Sprintf("started the template upgrade %s on %s, %d file(s) pending", upgradeVersions(s), s.Branch, len(s.Files))
}

// describeUpgradeApprove says which files upgrade.approve approved.
func describeUpgradeApprove(data json.RawMessage) string {
	var a struct {
		Approved []string `json:"approved"`
	}
	_ = json.Unmarshal(data, &a)
	if len(a.Approved) == 0 {
		return "no file of the template upgrade was pending: nothing approved"
	}
	return fmt.Sprintf("approved %d file(s) of the template upgrade: %s", len(a.Approved), strings.Join(a.Approved, ", "))
}

// describeUpgradeBlock says what upgrade.block or merge.block did to which
// block: the decision it recorded, and for a story's rebase merge the files
// it staged once every one was approved, or the message it added to the
// block's conversation.
func describeUpgradeBlock(data json.RawMessage) string {
	var b struct {
		Story    string            `json:"story"`
		Staged   []string          `json:"staged"`
		Path     string            `json:"path"`
		Block    int               `json:"block"`
		Decision string            `json:"decision"`
		Message  upgrade.Message   `json:"message"`
		Talk     []upgrade.Message `json:"conversation"`
	}
	_ = json.Unmarshal(data, &b)
	session := "the template upgrade"
	if b.Story != "" {
		session = b.Story + "'s rebase merge"
	}
	if b.Decision == "" {
		return fmt.Sprintf("added %s's message to the conversation on block %d of %s in %s, %d message(s) now", b.Message.Author, b.Block, b.Path, session, len(b.Talk))
	}
	said := fmt.Sprintf("%s block %d of %s in %s; it is settled", b.Decision, b.Block, b.Path, session)
	if len(b.Staged) > 0 {
		said += fmt.Sprintf("; every file is approved, and %d staged in the story's worktree for its next sync to continue the rebase", len(b.Staged))
	}
	return said
}

// describeUpgradeFinish says which commit upgrade.finish landed on main.
func describeUpgradeFinish(data json.RawMessage) string {
	var f struct {
		Session upgrade.Session `json:"session"`
		Commit  string          `json:"commit"`
	}
	_ = json.Unmarshal(data, &f)
	return fmt.Sprintf("landed the template upgrade %s on main as %s", upgradeVersions(f.Session), f.Commit)
}

// describeUpgradeAbandon says which session upgrade.abandon ended.
func describeUpgradeAbandon(data json.RawMessage) string {
	var s upgrade.Session
	_ = json.Unmarshal(data, &s)
	return fmt.Sprintf("abandoned the template upgrade %s; main is as it was", upgradeVersions(s))
}

// upgradeExits are the template upgrade commands' refusals: each exits 1
// with why, which the dashboard is answered as a Rule in flai's words.
var upgradeExits = map[int]int{1: Rule}

func init() {
	registerWrites(func(_ func() time.Time, git gitFor) map[string]spec { return upgradeSpecs(git) })
}

// upgradeSpecs are the template upgrade session's methods (ADR-0398 §8).
// upgrade.status and upgrade.file are reads, answered in this process
// whatever the host action says, upgrade.status listing the template's tags
// with git(ctx); the five writes run flai upgrade in the main checkout under
// the template-upgrade host action, start and finish detached from the
// request's connection, since each can outlast it. A story's rebase merge's
// methods (ADR-0400 §8) are here too: merge.status and merge.file, reads
// answered in this process, and merge.block, which runs flai upgrade block
// --story in the main checkout under the rebase-merge host action.
func upgradeSpecs(git func(ctx context.Context) execx.Runner) map[string]spec {
	return map[string]spec{
		// upgrade.status: the version the project is at, the newest the
		// template offers, and the open session with its files, their
		// statuses, and their lines' counts per class.
		"upgrade.status": {reads: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			return nil, "", upgradeStatusParams(raw)
		}, do: upgradeStatusDo(git)},
		// upgrade.file: a file's lines with their classes, and its blocks with
		// their decisions and notes.
		"upgrade.file": {reads: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, e := upgradeFileParams(raw)
			return nil, "", e
		}, do: upgradeFileDo},
		// upgrade.start: a session opened on its own branch and worktree.
		"upgrade.start": {action: ActionTemplateUpgrade, exits: upgradeExits, progress: true, detachTimeout: upgradeLongWrite,
			describe: describeUpgrade(describeUpgradeStart), build: upgradeStartArgs},
		// upgrade.approve: files approved as the worktree holds them.
		"upgrade.approve": {action: ActionTemplateUpgrade, exits: upgradeExits,
			describe: describeUpgrade(describeUpgradeApprove), build: upgradeApproveArgs},
		// upgrade.block: a block restored, approved as it is, or talked about.
		"upgrade.block": {action: ActionTemplateUpgrade, exits: upgradeExits,
			describe: describeUpgrade(describeUpgradeBlock), build: upgradeBlockArgs},
		// upgrade.finish: the session landed on main.
		"upgrade.finish": {action: ActionTemplateUpgrade, exits: upgradeExits, progress: true, detachTimeout: upgradeLongWrite,
			describe: describeUpgrade(describeUpgradeFinish), build: upgradeFinishArgs},
		// upgrade.abandon: the session ended without landing.
		"upgrade.abandon": {action: ActionTemplateUpgrade, exits: upgradeExits,
			describe: describeUpgrade(describeUpgradeAbandon), build: upgradeAbandonArgs},
		// merge.status: a story's rebase merge with its files, their statuses,
		// and their blocks' counts per decision, or none open (ADR-0400 §8).
		"merge.status": {reads: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, e := mergeStatusParams(raw)
			return nil, "", e
		}, do: mergeStatusDo},
		// merge.file: a file of a story's rebase merge, its lines with their
		// classes and its blocks with their decisions and conversations.
		"merge.file": {reads: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, _, e := mergeFileParams(raw)
			return nil, "", e
		}, do: mergeFileDo},
		// merge.block: a block of a story's rebase merge restored, approved as
		// it is, or talked about, under the rebase-merge host action.
		"merge.block": {action: ActionRebaseMerge, exits: upgradeExits,
			describe: describeUpgrade(describeUpgradeBlock), build: mergeBlockArgs},
	}
}

// MergeStatus is merge.status's answer.
type MergeStatus struct {
	// Story is the story asked about.
	Story string `json:"story"`
	// Merge is the story's open rebase merge as flai upgrade status --story
	// --json prints it, its worktree from the project's root; nil when none
	// is open.
	Merge *upgrade.Status `json:"merge"`
}

// MergeFile is merge.file's answer: the file as flai upgrade status --story
// <path> --json prints it, the story with it.
type MergeFile struct {
	Story string `json:"story"`
	*upgrade.FileBlocks
}

// mergeStoryParam checks a story's ID as merge.* takes it: S-nnnn, as flai
// writes it.
func mergeStoryParam(v string) (string, *channel.Error) {
	if !storyID.MatchString(v) {
		return "", bad("%q is not a story's ID: give the story whose rebase merge to read or act on as flai writes it, such as S-0042", v)
	}
	return v, nil
}

// mergeStatusParams checks merge.status's params and answers its story.
func mergeStatusParams(raw json.RawMessage) (string, *channel.Error) {
	in, e := strictParams[struct {
		Story string `json:"story"`
	}](raw, `give story alone, the story whose rebase merge to read, such as {"story":"S-0042"}`)
	if e != nil {
		return "", e
	}
	return mergeStoryParam(in.Story)
}

// mergeFileParams checks merge.file's params and answers its story and path.
func mergeFileParams(raw json.RawMessage) (string, string, *channel.Error) {
	in, e := strictParams[struct {
		Story string `json:"story"`
		Path  string `json:"path"`
	}](raw, `give story, the story whose rebase merge to read, and path, a file of its merge as merge.status lists it, such as {"story":"S-0042","path":"flai/cmd/root.go"}`)
	if e != nil {
		return "", "", e
	}
	story, e := mergeStoryParam(in.Story)
	if e != nil {
		return "", "", e
	}
	rel, e := sessionFilePath(in.Path, story+"'s rebase merge", "merge.status")
	return story, rel, e
}

// mergeStatusDo answers merge.status: the story's open rebase merge, as flai
// upgrade status --story --json prints it, with its worktree from the
// project's root, or none, whatever the host action says.
func mergeStatusDo(_ context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	story, e := mergeStatusParams(raw)
	if e != nil {
		return nil, e
	}
	st, err := upgrade.StatusIn(upgrade.RebaseStore(p.Root, story))
	switch {
	case errors.Is(err, upgrade.ErrNoRebaseMerge):
		return MergeStatus{Story: story}, nil
	case err != nil:
		return nil, failed(errors.New(hostRelative(p.Root, err.Error())))
	}
	m := *st.Rebase
	m.Worktree = hostRelative(p.Root, m.Worktree)
	out := *st
	out.Rebase = &m
	return MergeStatus{Story: story, Merge: &out}, nil
}

// mergeFileDo answers merge.file: a file of the story's open rebase merge,
// its blocks as the rebase's stop left it with their decisions, notes, and
// conversations, and its lines as the story's worktree holds it now, each
// with its class, as flai upgrade status --story <path> --json prints them.
// With no merge open for the story it is refused, and a path the merge does
// not hold is not found.
func mergeFileDo(_ context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	story, rel, e := mergeFileParams(raw)
	if e != nil {
		return nil, e
	}
	m, err := upgrade.LoadRebase(p.Root, story)
	if err == nil && m.File(rel) == nil {
		return nil, &channel.Error{Code: NotFound, Message: fmt.Sprintf("%s's rebase merge, round %d, holds no %s: its rebase's stop did not leave it unmerged; give a path merge.status lists", story, m.Round, rel)}
	}
	var fb *upgrade.FileBlocks
	if err == nil {
		fb, err = upgrade.StartBlocksIn(upgrade.RebaseStore(p.Root, story), rel)
	}
	switch {
	case errors.Is(err, upgrade.ErrNoRebaseMerge):
		return nil, &channel.Error{Code: Rule, Message: err.Error()}
	case err != nil:
		return nil, failed(errors.New(hostRelative(p.Root, err.Error())))
	}
	return MergeFile{Story: story, FileBlocks: fb}, nil
}
