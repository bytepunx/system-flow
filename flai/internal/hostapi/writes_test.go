package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const rid = `"request_id":"req-00000001"`

// good is one valid call per write method and the command line it must
// become, {root} in it standing for the main checkout of the project asked.
// TestEveryWriteIsCovered fails when a method is added without an entry here
// and in refused below.
var good = map[string]struct {
	params string
	args   string
	stdin  string
}{
	"item.move":          {`{"id":"S-0001","to":"cancelled","reason":"  not\n needed ",` + rid + `}`, "move S-0001 cancelled --by=olive --reason=not needed --json", ""},
	"story.start":        {`{"story":"S-0001","budget":" 120KB ",` + rid + `}`, "story start S-0001 --budget=120KB --json", ""},
	"item.order":         {`{"id":"S-0002","before":"S-0001",` + rid + `}`, "order S-0002 --before=S-0001 --json", ""},
	"item.block":         {`{"id":"T-0001","reason":"tide",` + rid + `}`, "block T-0001 --reason=tide --json", ""},
	"board.limit":        {`{"column":"in-progress","limit":3,` + rid + `}`, "board limit --json -- in-progress 3", ""},
	"board.archive":      {`{"ids":["S-0001","T-0002"],` + rid + `}`, "archive --json -- S-0001 T-0002", ""},
	"item.unblock":       {`{"id":"T-0001",` + rid + `}`, "unblock T-0001 --json", ""},
	"item.new":           {`{"type":"story","title":" --json  is my title ","parent":"E-0001","tags":["cli"],"touches":["flai/cmd"],"topics":["logging"," release"],"body":"## Goal\nx\n",` + rid + `}`, "story new --nature=feature --owner=olive --epic=E-0001 --tag=cli --touches=flai/cmd --topics=logging --topics=release --body-stdin --autocommit --trailer=" + Trailer + " --json -- --json is my title", "## Goal\nx\n"},
	"item.template":      {`{"type":"epic"}`, "epic new --print-body --json", ""},
	"item.finalize":      {`{"id":"S-0001",` + rid + `}`, "edit S-0001 --no-draft --by=olive --autocommit --trailer=" + Trailer + " --json", ""},
	"item.criteria":      {`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","tick":[1,3],` + rid + `}`, "criteria tick S-0001 1,3 --hash=" + strings.Repeat("a", 64) + " --by=olive --autocommit --trailer=" + Trailer + " --json", ""},
	"task.done":          {`{"id":"T-0001","message":"feat: [S-0001] T-0001 the parser","log":"  parsed\n tables ",` + rid + `}`, "task done T-0001 --message=feat: [S-0001] T-0001 the parser --log=parsed tables --json", ""},
	"issue.list":         {`{"story":"S-0198"}`, "issue list --story=S-0198 --json", ""},
	"issue.story":        {`{"id":"I-0007","epic":"E-0002","story":"S-0198",` + rid + `}`, "issue story I-0007 --owner=olive --autocommit --trailer=" + Trailer + " --epic=E-0002 --story=S-0198 --json", ""},
	"item.edit":          {`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","title":" --json  is my title ","nature":"remediation","tags":["cli","dashboard"],"touches":[],"topics":["logging"],"after":["S-0128","S-129"],"parent":"E-0002","body":"## Goal\nx\n",` + rid + `}`, "edit S-0001 --hash=" + strings.Repeat("a", 64) + " --by=olive --autocommit --trailer=" + Trailer + " --title=--json is my title --nature=remediation --parent=E-0002 --tag=cli --tag=dashboard --clear-touches --topics=logging --after=S-0128 --after=S-129 --body-stdin --json", "## Goal\nx\n"},
	"accept.resolve":     {`{"id":"S-0001",` + rid + `}`, "accept S-0001 --resolve --by=olive --json", ""},
	"accept.run":         {`{"id":"S-0001","include_uncommitted":true,"keep_removals":[{"path":" docs/a.md ","reason":" the story\n rewrites it "},{"path":"scripts/x.sh","reason":"--gone"}],` + rid + `}`, "accept S-0001 --by=olive --yes --json", ""},
	"stream.log":         {`{"id":"S-0001","entry":"--not a flag",` + rid + `}`, "stream log S-0001 --json -- --not a flag", ""},
	"stream.answer":      {`{"id":"S-0001","question":"--not a flag?","answer":"--also not",` + rid + `}`, "stream answer S-0001 --by=olive --json -- --not a flag? --also not", ""},
	"stream.state":       {`{"id":"S-0001","current":"  --not a flag\n- T-1 done \n","next":"1. --json\n2. -",` + rid + `}`, "stream state S-0001 --current=--not a flag\n- T-1 done --next=1. --json\n2. - --json", ""},
	"stream.open":        {`{"id":"` + storyInProgress + `",` + rid + `}`, "stream open " + storyInProgress + " --json", ""},
	"thread.new":         {`{"on":"S-0001","heading":"Goal","title":"How deep?","text":"Eight metres?",` + rid + `}`, "thread new --on=S-0001 --by=olive --heading=Goal --json -- How deep? Eight metres?", ""},
	"thread.reply":       {`{"id":"TH-0001","text":"Nine.","recommend":true,"source":" design/adrs/0090-x.md#Decision ",` + rid + `}`, "thread reply TH-0001 --by=olive --recommend --source=design/adrs/0090-x.md#Decision --json -- Nine.", ""},
	"thread.confirm":     {`{"id":"TH-0001",` + rid + `}`, "thread confirm TH-0001 --by=olive --json", ""},
	"thread.resolve":     {`{"id":"TH-0001","reason":"answered",` + rid + `}`, "thread resolve TH-0001 --by=olive --reason=answered --json", ""},
	"doc.show":           {`{"path":"design/system/overview.md"}`, "doc show --json -- design/system/overview.md", ""},
	"doc.save":           {`{"path":"design/system/overview.md","content":"# new\n","hash":"abcdef0123456789","message":"tidy",` + rid + `}`, "doc save --hash=abcdef0123456789 --trailer=" + Trailer + " --message=tidy --json -- design/system/overview.md", "# new\n"},
	"file.get":           {`{"path":"design/system/palette.json"}`, "file show --json -- design/system/palette.json", ""},
	"file.save":          {`{"path":"design/system/palette.json","content":"{}\n","hash":"abcdef0123456789","message":"tidy",` + rid + `}`, "file save --hash=abcdef0123456789 --trailer=" + Trailer + " --message=tidy --json -- design/system/palette.json", "{}\n"},
	"adr.new":            {`{"title":"Decide it","status":"accepted","refines":["ADR-0016"],"supersedes":["7"],"body":"## Context\nx\n",` + rid + `}`, "adr new --status=accepted --supersedes=7 --refines=16 --body-stdin --autocommit --trailer=" + Trailer + " --json -- Decide it", "## Context\nx\n"},
	"adr.template":       {`{}`, "adr new --print-body --json", ""},
	"adr.accept":         {`{"id":"ADR-0028",` + rid + `}`, "adr accept 28 --autocommit --trailer=" + Trailer + " --json", ""},
	"publish.run":        {`{` + rid + `}`, "release --pending --json", ""},
	"dashboard.status":   {`{}`, "dashboard status --json", ""},
	"dashboard.check":    {`{}`, "dashboard check --json", ""},
	"dashboard.versions": {`{}`, "dashboard versions --json", ""},
	"dashboard.restart":  {`{` + rid + `}`, "dashboard restart --json", ""},
	"dashboard.upgrade":  {`{` + rid + `}`, "dashboard upgrade --json", ""},
	"dashboard.stop":     {`{` + rid + `}`, "dashboard stop --json", ""},
	"checks.status":      {`{"id":"S-0001"}`, "checks status S-0001 --json", ""},
	// S-0106: flai host, through flai serve
	"host.status":   {`{}`, "host status --json", ""},
	"host.check":    {`{}`, "host check --json", ""},
	"host.versions": {`{}`, "host versions --json", ""},
	"host.process":  {`{"process":"serve","action":"restart",` + rid + `}`, "host restart serve --json", ""},
	"host.upgrade":  {`{` + rid + `}`, "host upgrade --json", ""},
	// S-0986, ADR-0390 §9: the service that starts flai host at boot
	"host.autostart": {`{"enabled":true,` + rid + `}`, "host autostart enable --json", ""},
	// S-0983, ADR-0393 §6: what flai host prune would remove, and its removal
	"host.prune_list": {`{}`, "host prune --dry-run --json", ""},
	"host.prune":      {`{` + rid + `}`, "host prune --json", ""},
	"checks.tail":     {`{"id":"S-0001","from":128}`, "checks tail S-0001 --from=128 --wait=20 --json", ""},
	"checks.run":      {`{"id":"S-0001",` + rid + `}`, "checks run S-0001 --json", ""},
	"checks.cancel":   {`{"id":"S-0001",` + rid + `}`, "checks cancel S-0001 --json", ""},
	"test.run":        {`{"paths":["flai/internal/verify"," docs "],"all":true,"max":3,` + rid + `}`, "test --all --max=3 --json -- flai/internal/verify docs", ""},
	// S-0985, ADR-0391 §6: the manual tiers, their schedules, and their last runs
	"tests.manual": {`{}`, "test --manual --json", ""},
	// S-1019, ADR-0398 §8: the template upgrade session, its reads answered in flai serve's process, its
	// writes the flai upgrade commands under the template-upgrade host action
	"upgrade.status":  {`{}`, "", ""},
	"upgrade.file":    {`{"path":"CLAUDE.md"}`, "", ""},
	"upgrade.start":   {`{"ref":"1.2.0","vars":["team=billing","motto=--not a flag"],` + rid + `}`, "upgrade start --ref=1.2.0 --var=team=billing --var=motto=--not a flag --json", ""},
	"upgrade.approve": {`{"paths":["CLAUDE.md","design/conventions/./git.md"],` + rid + `}`, "upgrade approve --json -- CLAUDE.md design/conventions/git.md", ""},
	"upgrade.finish":  {`{"trailers":["Co-Authored-By: Olive <olive@example.test>"],` + rid + `}`, "upgrade finish --trailer=" + Trailer + " --trailer=Co-Authored-By: Olive <olive@example.test> --json", ""},
	"upgrade.abandon": {`{` + rid + `}`, "upgrade abandon --json", ""},
	// S-1021: a block restored, approved as it is, or talked about
	"upgrade.block": {`{"path":"./CLAUDE.md","block":2,"action":"say","text":" --keep the build line\nand the test line ",` + rid + `}`, "upgrade block --say=--keep the build line\nand the test line --json -- CLAUDE.md 2", ""},
	// S-1027, ADR-0400 §8: a story's rebase merge, its reads answered in flai serve's process, its block
	// action flai upgrade block --story under the rebase-merge host action
	"merge.status": {`{"story":"S-0042"}`, "", ""},
	"merge.file":   {`{"story":"S-0042","path":"flai/cmd/root.go"}`, "", ""},
	"merge.block":  {`{"story":"S-0042","path":"./flai/cmd/root.go","block":1,"action":"restore",` + rid + `}`, "upgrade block --story=S-0042 --restore --json -- flai/cmd/root.go 1", ""},
	// S-0270: flai verify for a story, and its last report, which flai serve
	// answers in its own process, with no command line (S-0662)
	"verify.run":     {`{"id":"S-0001","max":3,` + rid + `}`, "verify S-0001 --max=3 --json", ""},
	"resolve.status": {`{"id":"S-0001"}`, "", ""},
	// S-1031, ADR-0402 § 5: a write's run record, answered in flai serve's process
	"run.status":    {`{"request_id":"req-00000001"}`, "", ""},
	"verify.status": {`{"id":"S-0001"}`, "", ""},
	"agent.restart": {`{"id":"S-0001",` + rid + `}`, "serve agent restart S-0001 --json", ""},
	"agent.start":   {`{"id":"S-0001",` + rid + `}`, "serve agent start S-0001 --json", ""},
	"agent.commit":  {`{"id":"S-0001",` + rid + `}`, "serve agent commit S-0001 --json", ""},
	"agent.stop":    {`{"id":"S-0001",` + rid + `}`, "serve agent stop S-0001 --json", ""},
	"plan.run":      {`{"id":"E-0001",` + rid + `}`, "plan E-0001 --json", ""},
	"analyze.run":   {`{"focus":"risk",` + rid + `}`, "analyze --focus=risk --json", ""},
	"curate.run":    {`{"since":"2026-10-01",` + rid + `}`, "curate --since=2026-10-01 --json", ""},
	// S-0228: the orchestrator held stopped, and started again
	"orchestrate.stop":  {`{` + rid + `}`, "serve orchestrate stop --json", ""},
	"orchestrate.start": {`{` + rid + `}`, "serve orchestrate start --json", ""},
	// S-0105: the host's settings, each a flai command gated by the settings action
	"settings.action": {`{"action":"push","on":true,` + rid + `}`, "serve enable push --json", ""},
	"settings.default_agent": {`{"agent":{"harness":"claude-code","model":"claude-opus-5-5","provider":"","config":{"effort":"high"},"roles":{"verify":{"model":"sonnet"}}},` + rid + `}`,
		"agent set --replace --autocommit --trailer=Co-Authored-By: flaiover <flaiover@localhost> --harness=claude-code --model=claude-opus-5-5 --config=effort=high --role-model=verify=sonnet --json", ""},
	"settings.agent":           {`{"name":"builder","attended_minutes":10,"command":["claude","-p","work on {story}; echo $HOME"],` + rid + `}`, "serve agent set --name=builder --json -- claude -p work on {story}; echo $HOME", ""},
	"settings.harness":         {`{"name":"claude-code","program":"/opt/claude","args":["--permission-mode","acceptEdits"],"guard":"none","deny_protected":true,` + rid + `}`, "serve agent harness claude-code --program=/opt/claude --guard=none --deny-protected=true --json -- --permission-mode acceptEdits", ""},
	"settings.check":           {`{"name":"flai","command":["scripts/flai-test.sh","--short"],` + rid + `}`, "serve checks set --name=flai --project={root} --json -- scripts/flai-test.sh --short", ""},
	"settings.checks_timeout":  {`{"minutes":20,` + rid + `}`, "serve checks timeout --project={root} 20 --json", ""},
	"settings.import":          {`{"folder":"/home/me/git","add":true,` + rid + `}`, "serve import add --json -- /home/me/git", ""},
	"settings.serve":           {`{"root":"/home/me/git/blog","key":"blog",` + rid + `}`, "serve project add --json -- /home/me/git/blog", ""},
	"settings.unserve":         {`{"root":"/home/me/git/blog",` + rid + `}`, "serve project remove --json -- /home/me/git/blog", ""},
	"settings.mcp_token":       {`{` + rid + `}`, "mcp token --rotate --json", ""},
	"settings.dashboard_token": {`{` + rid + `}`, "dashboard token --rotate --no-restart --json", ""},
	// S-0489: the hosts the dashboard accepts, through flai config set, normalized
	"settings.dashboard_hosts": {`{"hosts":" Flow.Example.com , ,board.example.net:8443 ",` + rid + `}`, "config set --json -- dashboard.allowed_hosts flow.example.com,board.example.net:8443", ""},
	// S-1041: the host's reminder channel, through flai serve notify set, the URL trimmed as flai trims it
	"settings.notify": {`{"url":" https://ntfy.sh/topic-s3cret ","command":"TOKEN=abc curl -d @- https://ntfy.sh/topic-s3cret",` + rid + `}`,
		"serve notify set --url=https://ntfy.sh/topic-s3cret --command=TOKEN=abc curl -d @- https://ntfy.sh/topic-s3cret --json", ""},
	// S-0295: the shared paths, changed under the settings action and checked by anyone
	"settings.shared":       {`{"action":"add","pattern":" --docs/users/*.md ",` + rid + `}`, "shared add --autocommit --trailer=Co-Authored-By: flaiover <flaiover@localhost> --json -- --docs/users/*.md", ""},
	"settings.shared_check": {`{"paths":["docs/users/flai.md"," --help "],"story":"S-0001"}`, "shared check --json -- docs/users/flai.md --help S-0001", ""},
	// S-0946: a harness of the project probed, a read that spends no model call
	"settings.harness_test": {`{"name":"Claude Code (fast)"}`, "serve agent harness test Claude Code (fast) --json", ""},
	// S-0229: the strategic agents' settings, through flai manifest set under the settings action
	"settings.manifest": {manifestSave, "manifest set --autocommit --trailer=" + Trailer + " --unset=analysis.schedule --json -- " + manifestSaveArgs, ""},
	// S-0491: a sub-project added, changed, or removed through flai subproject under the settings action
	"settings.subproject": {`{"op":"add","name":" --web ","path":" apps/web ","kind":"sveltekit","tags":["ui"," app"],` + rid + `}`,
		"subproject add --path=apps/web --kind=sveltekit --tags=ui,app --autocommit --trailer=" + Trailer + " --json -- --web", ""},
	// S-0275: an issue filed, bumped, and closed from the dashboard, committed in the main checkout
	"issue.new":   {`{"title":" --json  is my title ","class":"defect","story":"S-0212","cost":" 20m ","note":"  seen\n again ",` + rid + `}`, "issue new --class=defect --story=S-0212 --cost=20m --note=seen again --autocommit --trailer=" + Trailer + " --json -- --json is my title", ""},
	"issue.bump":  {`{"id":"I-0007","story":"S-0212","cost":"5m","note":"--again",` + rid + `}`, "issue bump I-0007 --story=S-0212 --cost=5m --note=--again --autocommit --trailer=" + Trailer + " --json", ""},
	"issue.close": {`{"id":"I-0007","reason":" fixed by\n S-0275 ",` + rid + `}`, "issue close I-0007 --reason=fixed by S-0275 --autocommit --trailer=" + Trailer + " --json", ""},
	// S-0417: a role the project defines, with its item and its inputs in order
	"role.run": {`{"name":"reviewer","item":"S-0001","inputs":[{"name":"focus","value":"docs --only"},{"name":"depth","value":"2"}],` + rid + `}`, "role run reviewer S-0001 --input=focus=docs --only --input=depth=2 --json", ""},
	// S-0984: a formula's instance, with its inputs in order, its epic, and ready, committed for the dashboard
	"formula.run": {`{"name":"release-check","inputs":[{"name":"version","value":"--json 1.4.0"},{"name":"area","value":"the\ndocs"}],"epic":"E-0007","ready":true,` + rid + `}`,
		"formula run release-check --input=version=--json 1.4.0 --input=area=the\ndocs --epic=E-0007 --ready --autocommit --trailer=" + Trailer + " --json", ""},
	// S-1040: the host-wide checks moved into the projects named, or the request's, and removed
	"settings.checks_move":  {`{"to":["/home/me/git/blog","/home/me/git/shop"],` + rid + `}`, "serve checks move --to=/home/me/git/blog --to=/home/me/git/shop --json", ""},
	"settings.checks_clear": {`{` + rid + `}`, "serve checks clear --host-wide --json", ""},
	// S-1044: every story's agent usage measured from flai serve's logs and written
	"usage.measure": {`{` + rid + `}`, "serve agent usage --all --write --json", ""},
	// S-1045: the design system started as flai design init starts it, committed for the dashboard
	"design.init": {`{"topics":[" ui ","flaiover"],` + rid + `}`, "design init --autocommit --trailer=" + Trailer + " --topics=ui --topics=flaiover --json", ""},
}

// manifestSave is a save of the strategic agents' settings: a value of every
// shape, and a key to remove; manifestSaveArgs is what it must become, the
// keys in order, the number without an exponent, the agent as compact JSON.
const (
	manifestSave = `{"set":{"planning.schedule":"0 6 * * 1-5","orchestration.release.value":1e6,"orchestration.permissions.promote_to_ready":true,` +
		`"orchestration.release.count":3,"planning.agent":{"model":"claude-sonnet-5","provider":"litellm","harness":"claude-code","config":{"effort":"medium"}}},"unset":["analysis.schedule"],` + rid + `}`
	manifestSaveArgs = `orchestration.permissions.promote_to_ready=true orchestration.release.count=3 orchestration.release.value=1000000 ` +
		`planning.agent={"harness":"claude-code","model":"claude-sonnet-5","provider":"litellm","config":{"effort":"medium"}} planning.schedule=0 6 * * 1-5`
)

// refused is, per method, params that must never reach a command line.
var refused = map[string][]string{
	"item.move":     {`{"id":"--help","to":"ready",` + rid + `}`, `{"id":"S-0001","to":"--yes",` + rid + `}`, `{"id":"S-0001; rm -rf /","to":"ready",` + rid + `}`, `{"id":"S-0001","to":"ready"}`, `{"id":"S-0001","to":"ready","request_id":"x"}`},
	"item.order":    {`{"id":"S-0002","before":"--top",` + rid + `}`, `{"id":"S-0002","top":true,"bottom":true,` + rid + `}`, `{"id":"S-0002",` + rid + `}`},
	"item.block":    {`{"id":"T-0001","reason":"  ",` + rid + `}`, `{"id":"T","reason":"x",` + rid + `}`},
	"board.limit":   {`{"column":"backlog","limit":3,` + rid + `}`, `{"column":"--json","limit":3,` + rid + `}`, `{"column":"ready","limit":-1,` + rid + `}`, `{"column":"ready","limit":100,` + rid + `}`, `{"column":"ready",` + rid + `}`},
	"board.archive": {`{"ids":[],` + rid + `}`, `{` + rid + `}`, `{"ids":["S-0001","--json"],` + rid + `}`},
	"item.unblock":  {`{"id":"--json",` + rid + `}`},
	"item.finalize": {`{"id":"--help",` + rid + `}`, `{"id":"E-0001",` + rid + `}`, `{"id":"T-0001",` + rid + `}`, `{"id":"S-0001 --draft",` + rid + `}`, `{"id":"S-0001"}`},
	"item.criteria": {
		`{"id":"S-0001","tick":[1],` + rid + `}`,
		`{"id":"S-0001","hash":"--autocommit","tick":[1],` + rid + `}`,
		`{"id":"--help","hash":"` + strings.Repeat("a", 64) + `","tick":[1],` + rid + `}`,
		`{"id":"S-0001 --by=eve","hash":"` + strings.Repeat("a", 64) + `","tick":[1],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `",` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","tick":[],"untick":[],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","tick":[0],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","untick":[2,-1],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","tick":[1],"untick":[2],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","tick":["--json"],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","tick":[1.5],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","tick":[1]}`,
	},
	// S-0269: a task closed in one call, never a story's ID; its message is
	// optional (ADR-0128), but text when given
	"task.done": {
		`{"id":"S-0001","message":"m",` + rid + `}`, `{"id":"E-0001","message":"m",` + rid + `}`, `{"id":"--help","message":"m",` + rid + `}`,
		`{"id":"T-0001 --log=x","message":"m",` + rid + `}`, `{"message":"m",` + rid + `}`,
		`{"id":"T-0001","message":["m"],` + rid + `}`, `{"id":"T-0001","message":"m"}`,
	},
	// S-0274: a story started in one call, by its ID, with a budget that is a size
	"story.start": {
		`{"story":"T-0001",` + rid + `}`, `{"story":"E-0001",` + rid + `}`, `{"story":"--help",` + rid + `}`, `{"story":"S-0001 --json",` + rid + `}`,
		`{"id":"S-0001",` + rid + `}`, `{"story":"S-0001","budget":"--json",` + rid + `}`, `{"story":"S-0001","budget":"lots",` + rid + `}`,
		`{"story":"S-0001","budget":"0KB",` + rid + `}`, `{"story":"S-0001","budget":120,` + rid + `}`, `{"story":"S-0001"}`,
	},
	// S-0271: a story's narrative state, some text to write, never standard input
	"stream.state": {
		`{"id":"--help","current":"c",` + rid + `}`, `{"id":"T-0001","current":"c",` + rid + `}`, `{"id":"E-0001","current":"c",` + rid + `}`,
		`{"id":"S-0001 --next=x","current":"c",` + rid + `}`, `{"id":"S-0001",` + rid + `}`, `{"id":"S-0001","current":" \n ","next":"",` + rid + `}`,
		`{"id":"S-0001","current":"-",` + rid + `}`, `{"id":"S-0001","current":"c","next":" -\n",` + rid + `}`,
		`{"id":"S-0001","current":["c"],` + rid + `}`, `{"id":"S-0001","current":"c"}`,
		// S-0668: context, decisions, and questions, each never standard input
		`{"id":"S-0001","context":"-",` + rid + `}`, `{"id":"S-0001","decisions":["x"," - "],` + rid + `}`, `{"id":"S-0001","questions":["-"],` + rid + `}`,
		`{"id":"S-0001","decisions":[" ",""],"questions":["\n"],` + rid + `}`, `{"id":"S-0001","decisions":"x",` + rid + `}`, `{"id":"S-0001","questions":[1],` + rid + `}`,
	},
	// S-0273: flai test in a checkout, its paths kept inside it
	"test.run": {
		`{"id":"--help",` + rid + `}`, `{"id":"S-0001",` + rid + `}`, `{"paths":["../etc"],` + rid + `}`, `{"paths":["/etc"],` + rid + `}`,
		`{"paths":["a\nb"],` + rid + `}`, `{"paths":[""],` + rid + `}`, `{"paths":"flai",` + rid + `}`, `{"max":-1,` + rid + `}`, `{"paths":["flai"]}`,
		// S-0985, ADR-0391 §6: a tier by its plain name, alone
		`{"tier":"gateway","paths":["flai"],` + rid + `}`, `{"tier":"gateway","all":true,` + rid + `}`, `{"tier":"--all",` + rid + `}`,
		`{"tier":"../gateway",` + rid + `}`, `{"tier":".flai-cache",` + rid + `}`, `{"tier":"gate way",` + rid + `}`, `{"tier":"   ",` + rid + `}`,
		`{"tier":["gateway"],` + rid + `}`, `{"tier":"gateway"}`,
	},
	"tests.manual": {`"--force"`, `["--json"]`},
	// S-0270: flai verify for a story only, with a request ID to run it
	"verify.run": {
		`{"id":"--help",` + rid + `}`, `{"id":"T-0001",` + rid + `}`, `{"id":"E-0001",` + rid + `}`, `{"id":"S-0001 --last",` + rid + `}`, `{` + rid + `}`,
		`{"id":"S-0001","max":-1,` + rid + `}`, `{"id":"S-0001","max":"3",` + rid + `}`, `{"id":"S-0001"}`,
	},
	"resolve.status": {`{"id":"--help"}`, `{"id":"T-0001"}`, `{"id":"S-0001 --json"}`, `{}`, `[]`},
	"run.status":     {`{"request_id":"--help"}`, `{"request_id":"req-1"}`, `{"request_id":"req-00000001 --json"}`, `{}`, `[]`},
	"verify.status":  {`{"id":"--help"}`, `{"id":"T-0001"}`, `{"id":"S-0001 --json"}`, `{}`, `[]`},
	"item.edit": {
		`{"id":"S-0001","title":"no hash",` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `",` + rid + `}`,
		`{"id":"--help","hash":"` + strings.Repeat("a", 64) + `","title":"t",` + rid + `}`,
		`{"id":"S-0001","hash":"--autocommit","title":"t",` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","title":"  ",` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","nature":"--by=eve",` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","parent":"--parent=E-1",` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","tags":["--by=eve"],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","touches":["a,b"],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","after":["--clear-after"],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","topics":["--clear-topics"],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","topics":["flai/cmd"],` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","body":"  ",` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","title":"t"}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","clear_cost_of_delay":true,"cost_of_delay":{"value":"5"},` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","clear_forecast":true,"forecast":{"duration":"6h"},` + rid + `}`,
		`{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `","cost_of_delay":{"value":5},` + rid + `}`,
	},
	"item.new":           {`{"type":"task","title":"t","body":"b",` + rid + `}`, `{"type":"story","title":"t","body":"b","parent":"S-0001",` + rid + `}`, `{"type":"epic","title":"t","body":"b","parent":"E-0001",` + rid + `}`, `{"type":"epic","title":"t","body":"b","tags":["a,b"],` + rid + `}`, `{"type":"epic","title":"t","body":"b","tags":["--owner=eve"],` + rid + `}`, `{"type":"epic","title":"t","body":"b","topics":["two words"],` + rid + `}`, `{"type":"epic","title":"t","body":"b","topics":["--owner=eve"],` + rid + `}`, `{"type":"epic","title":"t","body":"b","nature":"urgent",` + rid + `}`, `{"type":"epic","title":"","body":"b",` + rid + `}`, `{"type":"epic","title":"t","body":"  ",` + rid + `}`, `{"type":"epic","title":"t","body":"b","draft":true,` + rid + `}`},
	"item.template":      {`{"type":"task"}`},
	"issue.list":         {`{"story":"--all"}`, `{"story":"T-0001"}`, `{"story":"S-1 --all"}`, `[]`, `{"open_stories":true,"story":"S-0198"}`, `{"open_stories":"--open-stories"}`},
	"issue.story":        {`{"id":"--help",` + rid + `}`, `{"id":"S-0001",` + rid + `}`, `{"id":"I-0001 --story=S-1",` + rid + `}`, `{"id":"I-0001","epic":"S-0001",` + rid + `}`, `{"id":"I-0001","epic":"--json",` + rid + `}`, `{"id":"I-0001","story":"T-0001",` + rid + `}`, `{"id":"I-0001","story":"S-1 --json",` + rid + `}`, `{"id":"I-0001","story":"../S-0001",` + rid + `}`, `{"id":"I-0001"}`},
	"accept.resolve":     {`{"id":"S-1 --yes",` + rid + `}`, `{"id":"E-0001",` + rid + `}`, `{"id":"--dry-run",` + rid + `}`},
	"accept.run":         {`{"id":"S-1 --no-push",` + rid + `}`, `{"id":"S-0001","by":"alex",` + rid + `}`, `{"id":"S-0001","verified":"abc1234",` + rid + `}`, `{"id":"S-0001","evidence":"Verdict: pass",` + rid + `}`},
	"stream.log":         {`{"id":"S-0001","entry":"  ",` + rid + `}`},
	"stream.open":        {`{"id":"--help",` + rid + `}`, `{"id":"T-0001",` + rid + `}`, `{"id":"E-0001",` + rid + `}`, `{"id":"S-0001 --no-branch",` + rid + `}`, `{` + rid + `}`, `{"id":["S-0001"],` + rid + `}`},
	"stream.answer":      {`{"id":"../../etc","question":"q","answer":"a",` + rid + `}`, `{"id":"S-0001","question":"  ","answer":"a",` + rid + `}`, `{"id":"S-0001","question":"q","answer":"  ",` + rid + `}`},
	"thread.new":         {`{"on":"../secret.md","title":"t","text":"x",` + rid + `}`, `{"on":"--by=eve","title":"t","text":"x",` + rid + `}`, `{"on":"S-0001","title":"","text":"x",` + rid + `}`, `{"on":"src/main.go","title":"t","text":"x",` + rid + `}`},
	"thread.reply":       {`{"id":"--by=eve","text":"x",` + rid + `}`, `{"id":"TH-0001","text":"",` + rid + `}`, `{"id":"TH-0001","text":"x","recommend":"--yes",` + rid + `}`},
	"thread.confirm":     {`{"id":"--by=eve",` + rid + `}`, `{"id":"TH-1; ls",` + rid + `}`, `{"id":"TH-0001"}`},
	"thread.resolve":     {`{"id":"TH-1; ls",` + rid + `}`},
	"doc.show":           {`{"path":"../../etc/passwd"}`, `{"path":"system-flow.yaml"}`, `{"path":"-rf.md"}`, `{"path":"src/notes.md"}`, `{"path":"design/x.md","story":"--help"}`, `{"path":"design/x.md","story":"T-0001"}`},
	"doc.save":           {`{"path":"design/x.md","content":"c","hash":"--force",` + rid + `}`, `{"path":".git/hooks/pre-push.md","content":"c","hash":"abcdef0123",` + rid + `}`, `{"path":"design/x.md","hash":"abcdef0123",` + rid + `}`, `{"path":"design/x.sh","content":"c","hash":"abcdef0123",` + rid + `}`, `{"path":"design/x.md","content":"c","hash":"abcdef0123","story":"S-1 --no-commit",` + rid + `}`, `{"path":"design/x.md","content":"c","hash":"abcdef0123","story":"E-0001",` + rid + `}`},
	"file.get":           {`{"path":"../../etc/passwd"}`, `{"path":"/etc/passwd"}`, `{"path":"system-flow.yaml"}`, `{"path":"-rf.json"}`, `{"path":"src/main.go"}`, `{"path":"design/system/overview.md"}`, `{"path":"wip/kanban/board.json"}`, `{"path":""}`, `{"path":"design/x.json","story":"--help"}`, `{"path":"design/x.json","story":"T-0001"}`},
	"file.save":          {`{"path":"design/x.json","content":"c","hash":"--force",` + rid + `}`, `{"path":".git/hooks/pre-push","content":"c","hash":"abcdef0123",` + rid + `}`, `{"path":"design/x.json","hash":"abcdef0123",` + rid + `}`, `{"content":"c","hash":"abcdef0123",` + rid + `}`, `{"path":"design/x.md","content":"c","hash":"abcdef0123",` + rid + `}`, `{"path":"../x.json","content":"c","hash":"abcdef0123",` + rid + `}`, `{"path":"design/x.json","content":"c","hash":"abcdef0123","story":"S-1 --no-commit",` + rid + `}`, `{"path":"design/x.json","content":"c","hash":"abcdef0123","story":"E-0001",` + rid + `}`, `{"path":"design/x.json","content":"c","hash":"abcdef0123"}`},
	"adr.new":            {`{"title":"t","body":"b","status":"final",` + rid + `}`, `{"title":"t","body":"b","refines":["--autocommit"],` + rid + `}`, `{"title":"t","body":"b","supersedes":["0"],` + rid + `}`},
	"adr.template":       {`[]`},
	"adr.accept":         {`{"id":"--trailer=x",` + rid + `}`},
	"publish.run":        {`"--force"`, `{}`},
	"dashboard.status":   {`"--force"`},
	"dashboard.check":    {`"--force"`},
	"dashboard.versions": {`"--force"`, `["--json"]`},
	"dashboard.restart":  {`"--force"`, `{}`},
	"dashboard.upgrade":  {`"--force"`, `{}`, `{"tag":"v0.4.0",` + rid + `}`, `{"tag":"0.4.0 --image=evil",` + rid + `}`},
	"dashboard.stop":     {`"--force"`, `{}`},
	"checks.status":      {`{"id":"--help"}`, `{"id":"../S-0001"}`},
	"host.status":        {`"--force"`},
	"host.check":         {`"--force"`},
	"host.versions":      {`"--force"`, `["--json"]`},
	"host.process": {`{"process":"--config=/tmp/x","action":"stop",` + rid + `}`, `{"process":"serve","action":"--help",` + rid + `}`,
		`{"process":"dashboard","action":"stop",` + rid + `}`, `{"process":"serve","action":"restart"}`},
	"host.upgrade":      {`"--force"`, `{}`, `{"version":"v1.2.0",` + rid + `}`, `{"version":"--help",` + rid + `}`},
	"host.autostart":    {`"--force"`, `{` + rid + `}`, `{"enabled":"true",` + rid + `}`, `{"enabled":1,` + rid + `}`, `{"enabled":null,` + rid + `}`, `{"enabled":true}`},
	"host.prune_list":   {`"--force"`, `["--json"]`},
	"host.prune":        {`"--force"`, `["--dry-run"]`, `{}`},
	"checks.tail":       {`{"id":"S-0001","from":-1}`, `{"id":"--help","from":0}`},
	"checks.run":        {`{"id":"--help",` + rid + `}`, `{"id":"S-0001"}`},
	"checks.cancel":     {`{"id":"--help",` + rid + `}`, `{"id":"S-0001"}`},
	"agent.restart":     {`{"id":"--help",` + rid + `}`, `{"id":"T-0001",` + rid + `}`, `{"id":"S-0001"}`},
	"agent.start":       {`{"id":"--help",` + rid + `}`, `{"id":"T-0001",` + rid + `}`, `{"id":"S-0001"}`},
	"agent.commit":      {`{"id":"--help",` + rid + `}`, `{"id":"T-0001",` + rid + `}`, `{"id":"S-0001"}`},
	"agent.stop":        {`{"id":"--help",` + rid + `}`, `{"id":"T-0001",` + rid + `}`, `{"id":"S-0001"}`},
	"plan.run":          {`{"id":"--help",` + rid + `}`, `{"id":"T-0001",` + rid + `}`, `{"id":"E-0001 --json",` + rid + `}`, `{"id":"E-0001"}`},
	"analyze.run":       {`{"focus":"--help",` + rid + `}`, `{"focus":"all",` + rid + `}`, `{"focus":["risk"],` + rid + `}`, `{"focus":"risk"}`},
	"curate.run":        {`{"since":"--help",` + rid + `}`, `{"since":"2026-10-01 --json",` + rid + `}`, `{"since":"yesterday",` + rid + `}`, `{"since":["2026-10-01"],` + rid + `}`, `{"since":"2026-10-01"}`},
	"orchestrate.stop":  {`"--force"`, `["--force"]`, `{}`},
	"orchestrate.start": {`"--force"`, `["--force"]`, `{}`},
	"settings.action": {`{"action":"settings","on":true,` + rid + `}`, `{"action":"settings","on":false,` + rid + `}`, `{"action":"--all-projects","on":true,` + rid + `}`,
		`{"action":"push",` + rid + `}`, `{"action":"push","on":true}`},
	"settings.default_agent": {`{"agent":{"harness":"--dangerously-skip-permissions"},` + rid + `}`, `{"agent":{"provider":"--x"},` + rid + `}`, `{"agent":{"harness":"claude-code","provider":"litellm"},` + rid + `}`, `{"agent":{"model":"m","config":{"Bad Key":"v"}},` + rid + `}`,
		`{"agent":{"model":"m","config":{"k":"a\nb"}},` + rid + `}`},
	"settings.agent": {`{"name":"--x",` + rid + `}`, `{"attended_minutes":10,` + rid + `}`, `{"command":[],` + rid + `}`, `{"command":["","x"],` + rid + `}`,
		`{"command":"claude -p",` + rid + `}`, `{"command":["claude","a\nb"],` + rid + `}`, `{` + rid + `}`},
	"settings.harness": {`{"name":"command","program":"x",` + rid + `}`, `{"name":"--help","program":"x",` + rid + `}`, `{"name":"claude-code",` + rid + `}`,
		`{"name":"claude-code","args":["a\nb"],` + rid + `}`, `{"name":"claude-code","args":"--x",` + rid + `}`, `{"name":"command","args":["x"],"guard":"none",` + rid + `}`,
		`{"name":"claude-code","guard":"off",` + rid + `}`, `{"name":"claude-code","guard":"--reset",` + rid + `}`, `{"name":"claude-code","deny_protected":"yes",` + rid + `}`,
		// S-0945: the provider's fields, each checked for its shape
		`{"name":"claude-code","api":"bedrock",` + rid + `}`, `{"name":"claude-code","base_url":"--help",` + rid + `}`, `{"name":"claude-code","base_url":"http://u:sk-x@h.example.com",` + rid + `}`,
		`{"name":"claude-code","key_env":"sk-0123 456",` + rid + `}`, `{"name":"claude-code","key_env":"X\n--reset",` + rid + `}`, `{"name":"claude-code","spend_key_env":"--help",` + rid + `}`,
		`{"name":"claude-code","models":{"opus=x":"y"},` + rid + `}`, `{"name":"claude-code","models":{"opus":"--help"},` + rid + `}`, `{"name":"claude-code","models":["opus=x"],` + rid + `}`,
		`{"name":"claude-code","api":7,` + rid + `}`, `{"name":"claude-code","reset":true,"api":"openai-chat",` + rid + `}`, `{"name":"claude-code","clone":"Copy","key_env":"K",` + rid + `}`},
	"settings.check":           {`{"name":"--x","command":["a"],` + rid + `}`, `{"name":"a","command":[],` + rid + `}`, `{"name":"a","command":[" "],` + rid + `}`},
	"settings.checks_timeout":  {`{"minutes":0,` + rid + `}`, `{"minutes":"20",` + rid + `}`},
	"settings.import":          {`{"folder":"relative/git","add":true,` + rid + `}`, `{"folder":"/a/../b","add":true,` + rid + `}`, `{"folder":"/a",` + rid + `}`},
	"settings.serve":           {`{"root":"blog",` + rid + `}`, `{"root":"/a/../b",` + rid + `}`, `{"root":"--help",` + rid + `}`, `{"root":"/a","key":"--x",` + rid + `}`, `{"root":"/a"}`},
	"settings.unserve":         {`{"key":"blog",` + rid + `}`, `{"root":"/a\nb",` + rid + `}`, `{"root":"/a","key":"a b",` + rid + `}`},
	"settings.mcp_token":       {`"--force"`, `{}`},
	"settings.dashboard_token": {`"--force"`, `{}`},
	"settings.dashboard_hosts": {`{` + rid + `}`, `{"hosts":null,` + rid + `}`, `{"hosts":["flow.example.com"],` + rid + `}`, `{"hosts":"https://flow.example.com",` + rid + `}`,
		`{"hosts":"flow.example.com\n--help",` + rid + `}`, `{"hosts":"flow.example.com:99999",` + rid + `}`, `{"hosts":"flow.example.com"}`},
	// S-1041: something to set or clear, never both, each value not blank, the URL an http or https webhook with a host
	"settings.notify": {`{` + rid + `}`, `{"clear":false,` + rid + `}`, `{"clear":true,"url":"https://ntfy.sh/t",` + rid + `}`, `{"clear":true,"command":"notify-send",` + rid + `}`,
		`{"url":"  ",` + rid + `}`, `{"command":" \t",` + rid + `}`, `{"url":"ftp://ntfy.sh/t",` + rid + `}`, `{"url":"ntfy.sh/t",` + rid + `}`, `{"url":"https://ntfy.sh/t\n--help",` + rid + `}`,
		`{"url":["https://ntfy.sh/t"],` + rid + `}`, `{"command":"a\u0000b",` + rid + `}`, `{"url":"https://ntfy.sh/t"}`},
	"settings.shared": {`{"action":"--add","pattern":"x",` + rid + `}`, `{"pattern":"x",` + rid + `}`, `{"action":"add","pattern":"  ",` + rid + `}`,
		`{"action":"remove","pattern":"a\nb",` + rid + `}`, `{"action":"add","pattern":["x"],` + rid + `}`, `{"action":"add","pattern":"x"}`},
	"settings.manifest": {`{` + rid + `}`, `{"set":{},"unset":[],` + rid + `}`, `{"set":"planning.replan=agent",` + rid + `}`, `{"set":{"planning.replan":"agent"}}`,
		`{"set":{"--autocommit":true},` + rid + `}`, `{"set":{"planning.currency":"EUR"},` + rid + `}`, `{"unset":["--json"],` + rid + `}`, `{"unset":[" planning.replan"],` + rid + `}`,
		`{"set":{"planning.replan":["agent"]},` + rid + `}`, `{"set":{"planning.replan":{"x":1}},` + rid + `}`, `{"set":{"planning.replan":null},` + rid + `}`,
		`{"set":{"planning.schedule":"0 6 * * *\n--unset=x"},` + rid + `}`, `{"set":{"planning.agent":"claude-sonnet-5"},` + rid + `}`,
		`{"set":{"planning.agent":{"harness":"--dangerously-skip-permissions"}},` + rid + `}`, `{"set":{"planning.agent":{"provider":"--x"}},` + rid + `}`, `{"set":{"planning.agent":{"modelname":"claude-sonnet-5"}},` + rid + `}`},
	// S-0491: an op from the list, a name, a kind to add, something to set, nothing but the name to remove, each value one line, each tag one word
	"settings.subproject": {`{"name":"web","kind":"go",` + rid + `}`, `{"op":"move","name":"web",` + rid + `}`, `{"op":"--help","name":"web",` + rid + `}`,
		`{"op":"add","kind":"go",` + rid + `}`, `{"op":"add","name":"  ","kind":"go",` + rid + `}`, `{"op":"add","name":"web",` + rid + `}`,
		`{"op":"add","name":"web","kind":"go","new_name":"site",` + rid + `}`, `{"op":"set","name":"web",` + rid + `}`, `{"op":"remove","name":"web","path":"web",` + rid + `}`,
		`{"op":"remove","name":"web","tags":[],` + rid + `}`, `{"op":"add","name":"web","kind":"go","tags":["a,b"],` + rid + `}`, `{"op":"add","name":"web","kind":"go","tags":["--x"],` + rid + `}`,
		`{"op":"add","name":"web","kind":"go","tags":"ui",` + rid + `}`, `{"op":"add","name":"web\n--help","kind":"go",` + rid + `}`, `{"op":"set","name":"web","path":"a\nb",` + rid + `}`,
		`{"op":"add","name":"web","kind":"go"}`},
	"settings.shared_check": {`{}`, `{"paths":[]}`, `{"paths":[" "]}`, `{"paths":["a\u0000b"]}`, `{"paths":["S-0001"]}`, `{"paths":"docs"}`,
		`{"story":"T-0001"}`, `{"story":"--help"}`, `{"story":"S-0001 --json"}`},
	// S-0946: a harness name config.CheckHarnessName takes, and nothing else
	"settings.harness_test": {`{}`, ``, `[]`, `{"name":""}`, `{"name":"--help"}`, `{"name":" claude-code"}`, `{"name":"a\nb"}`, `{"name":["claude-code"]}`,
		`{"name":"` + strings.Repeat("x", 65) + `"}`, `{"name":"claude-code","request_id":"req-00000001"}`, `{"name":"claude-code","model":"claude-sonnet-5"}`},
	// S-0275: an issue's ID, a story's ID, a class from the list, a duration, and a title or reason
	"issue.new": {
		`{"class":"defect",` + rid + `}`, `{"title":"  ","class":"defect",` + rid + `}`, `{"title":"t",` + rid + `}`, `{"title":"t","class":"bug",` + rid + `}`,
		`{"title":"t","class":"--json",` + rid + `}`, `{"title":"t","class":"defect","story":"T-0001",` + rid + `}`, `{"title":"t","class":"defect","story":"--help",` + rid + `}`,
		`{"title":"t","class":"defect","story":"S-1 --json",` + rid + `}`, `{"title":"t","class":"defect","cost":"soon",` + rid + `}`, `{"title":"t","class":"defect","cost":"-5m",` + rid + `}`,
		`{"title":"` + strings.Repeat("x", 201) + `","class":"defect",` + rid + `}`, `{"title":["t"],"class":"defect",` + rid + `}`, `{"title":"t","class":"defect"}`,
	},
	"issue.bump": {
		`{"id":"--help",` + rid + `}`, `{"id":"S-0001",` + rid + `}`, `{"id":"I-0001 --story=S-1",` + rid + `}`, `{"id":"I-0001","story":"E-0001",` + rid + `}`,
		`{"id":"I-0001","story":"--json",` + rid + `}`, `{"id":"I-0001","cost":"x",` + rid + `}`, `{` + rid + `}`, `{"id":"I-0001"}`,
	},
	// S-0984: a formula's name, each input's name one word and its value with no NUL, an epic's ID
	"formula.run": {
		`{` + rid + `}`, `{"name":"--help",` + rid + `}`, `{"name":"Release Check",` + rid + `}`, `{"name":"release-check --ready",` + rid + `}`,
		`{"name":["release-check"],` + rid + `}`, `{"name":"release-check","inputs":[{"name":"--epic","value":"E-1"}],` + rid + `}`,
		`{"name":"release-check","inputs":[{"name":"version=1","value":"2"}],` + rid + `}`, `{"name":"release-check","inputs":[{"name":"","value":"2"}],` + rid + `}`,
		`{"name":"release-check","inputs":[{"name":"version","value":"1\u0000"}],` + rid + `}`, `{"name":"release-check","inputs":{"version":"1"},` + rid + `}`,
		`{"name":"release-check","epic":"S-0001",` + rid + `}`, `{"name":"release-check","epic":"--json",` + rid + `}`, `{"name":"release-check","ready":"yes",` + rid + `}`,
		`{"name":"release-check"}`,
	},
	"issue.close": {
		`{"id":"--help","reason":"r",` + rid + `}`, `{"id":"I-1; ls","reason":"r",` + rid + `}`, `{"id":"S-0001","reason":"r",` + rid + `}`,
		`{"id":"I-0001",` + rid + `}`, `{"id":"I-0001","reason":" \n ",` + rid + `}`, `{"id":"I-0001","reason":["r"],` + rid + `}`, `{"id":"I-0001","reason":"r"}`,
	},
	// S-0954: a conversation's id as the store makes it, a message that is not blank, an RFC 3339 time, an
	// offset not negative; answered in flai serve's process, these never reach the store or the assistant
	"assistant.get":    {`{}`, `{"id":"../x"}`, `{"id":"c-1","offset":-1}`, `{"id":["c-1"]}`},
	"assistant.send":   {`{"text":" \n ",` + rid + `}`, `{"id":"a/b","text":"hi",` + rid + `}`, `{"text":"hi"}`, `{"text":["hi"],` + rid + `}`},
	"assistant.read":   {`{"id":"",` + rid + `}`, `{"id":"c-1","at":"yesterday",` + rid + `}`, `{"id":"c-1"}`},
	"assistant.delete": {`{` + rid + `}`, `{"id":"c 1",` + rid + `}`, `{"id":"c-1"}`},
	// S-1019: no field the method does not name, a path of the session from the project's root, a ref and
	// variables that are no flag, paths or all but not both, trailers of one line; refused before flai runs
	"upgrade.status": {`"--force"`, `[]`, `{"path":"CLAUDE.md"}`, `{` + rid + `}`},
	"upgrade.file": {`{}`, `{"path":""}`, `{"path":"../x"}`, `{"path":"a/../../x"}`, `{"path":"/etc/passwd"}`, `{"path":"-x"}`, `{"path":"a\nb"}`,
		`{"path":["CLAUDE.md"]}`, `{"path":"CLAUDE.md","all":true}`},
	"upgrade.start": {`{"ref":"--help",` + rid + `}`, `{"ref":"1.2.0 --force",` + rid + `}`, `{"ref":"a..b",` + rid + `}`, `{"vars":["team"],` + rid + `}`,
		`{"vars":["=billing"],` + rid + `}`, `{"vars":["--template=x=1"],` + rid + `}`, `{"vars":["team=a\nb"],` + rid + `}`, `{"vars":"team=billing",` + rid + `}`,
		`{"force":true,` + rid + `}`, `["--force"]`, `{"ref":"1.2.0"}`},
	"upgrade.approve": {`{` + rid + `}`, `{"paths":[],` + rid + `}`, `{"paths":["CLAUDE.md"],"all":true,` + rid + `}`, `{"paths":["../x"],` + rid + `}`,
		`{"paths":["/etc/passwd"],` + rid + `}`, `{"paths":[""],` + rid + `}`, `{"paths":["--all"],` + rid + `}`, `{"paths":"CLAUDE.md",` + rid + `}`,
		`{"all":"yes",` + rid + `}`, `{"all":true}`},
	"upgrade.finish": {`{"trailers":["not a trailer"],` + rid + `}`, `{"trailers":["Signed-off-by: a\nb"],` + rid + `}`, `{"trailers":["--no-verify: x"],` + rid + `}`,
		`{"trailers":"Signed-off-by: a",` + rid + `}`, `{"push":true,` + rid + `}`, `{}`},
	"upgrade.abandon": {`"--force"`, `{"keep":true,` + rid + `}`, `{}`},
	// S-1021: a path of the session, a block from 1, one of the three actions, text for say alone and not blank
	"upgrade.block": {`{"block":1,"action":"approve",` + rid + `}`, `{"path":"../x","block":1,"action":"approve",` + rid + `}`, `{"path":"-x","block":1,"action":"approve",` + rid + `}`,
		`{"path":"CLAUDE.md","action":"approve",` + rid + `}`, `{"path":"CLAUDE.md","block":0,"action":"approve",` + rid + `}`, `{"path":"CLAUDE.md","block":-1,"action":"approve",` + rid + `}`,
		`{"path":"CLAUDE.md","block":"1","action":"approve",` + rid + `}`, `{"path":"CLAUDE.md","block":1.5,"action":"approve",` + rid + `}`, `{"path":"CLAUDE.md","block":1,` + rid + `}`,
		`{"path":"CLAUDE.md","block":1,"action":"merge",` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"--restore",` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"say",` + rid + `}`,
		`{"path":"CLAUDE.md","block":1,"action":"say","text":" \n ",` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"say","text":"a\u0000b",` + rid + `}`,
		`{"path":"CLAUDE.md","block":1,"action":"restore","text":"why",` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"approve","text":"",` + rid + `}`,
		`{"path":"CLAUDE.md","block":1,"action":"approve","all":true,` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"approve"}`},
	// S-1027: a story's ID as flai writes it, a path of its merge, and the block's checks as upgrade.block's
	"merge.status": {`{}`, `{"story":"s-42"}`, `{"story":"S-0042 --json"}`, `{"story":"--help"}`, `{"story":"S-0042","path":"x"}`, `"S-0042"`},
	"merge.file": {`{"path":"CLAUDE.md"}`, `{"story":"S-0042"}`, `{"story":"S-0042","path":"../x"}`, `{"story":"S-0042","path":"-x"}`,
		`{"story":"../S-0042","path":"CLAUDE.md"}`, `{"story":"S-0042","path":"CLAUDE.md","block":1}`},
	"merge.block": {`{"path":"CLAUDE.md","block":1,"action":"approve",` + rid + `}`, `{"story":"--all","path":"CLAUDE.md","block":1,"action":"approve",` + rid + `}`,
		`{"story":"S-0042","path":"../x","block":1,"action":"approve",` + rid + `}`, `{"story":"S-0042","path":"CLAUDE.md","block":0,"action":"approve",` + rid + `}`,
		`{"story":"S-0042","path":"CLAUDE.md","block":1,"action":"merge",` + rid + `}`, `{"story":"S-0042","path":"CLAUDE.md","block":1,"action":"say","text":" ",` + rid + `}`,
		`{"story":"S-0042","path":"CLAUDE.md","block":1,"action":"restore","text":"why",` + rid + `}`, `{"story":"S-0042","path":"CLAUDE.md","block":1,"action":"approve"}`},
	// S-0417: a role's name in kebab case, an item's ID, each input's name one word and its value one line, inputs in a list
	"role.run": {
		`{"name":"--help",` + rid + `}`, `{"name":"Reviewer",` + rid + `}`, `{"item":"S-0001",` + rid + `}`, `{"name":"reviewer","item":"--help",` + rid + `}`,
		`{"name":"reviewer","item":"S-0001 --json",` + rid + `}`, `{"name":"reviewer","inputs":[{"name":"--x","value":"v"}],` + rid + `}`,
		`{"name":"reviewer","inputs":[{"name":"a=b","value":"v"}],` + rid + `}`, `{"name":"reviewer","inputs":[{"name":"focus","value":"a\n--help"}],` + rid + `}`,
		`{"name":"reviewer","inputs":{"focus":"docs"},` + rid + `}`, `{"name":"reviewer"}`,
	},
	// S-1040: a root that is not absolute or not one line, roots not a list, and no request ID; clear takes no params
	"settings.checks_move":  {`{"to":["blog"],` + rid + `}`, `{"to":["/a","./b"],` + rid + `}`, `{"to":["/a\n--help"],` + rid + `}`, `{"to":["/a\u0000"],` + rid + `}`, `{"to":"/home/me/git/blog",` + rid + `}`, `{"to":["/home/me/git/blog"]}`},
	"settings.checks_clear": {`"--force"`, `["--host-wide"]`, `{}`},
	// S-1044: usage.measure's params are an object, and it needs a request ID
	"usage.measure": {`"--force"`, `["--all"]`, `{}`},
	// S-1045: topics that are topic words, sub-projects the manifest lists (the harbour's lists none), no
	// other field, and a request ID
	"design.init": {`{"topics":["--json"],` + rid + `}`, `{"topics":["a,b"],` + rid + `}`, `{"topics":["two words"],` + rid + `}`, `{"topics":"ui",` + rid + `}`,
		`{"projects":["--trailer=x"],` + rid + `}`, `{"projects":["web"],` + rid + `}`, `{"force":true,` + rid + `}`, `["--force"]`, `{"topics":["ui"]}`},
}

type recorder struct {
	runs []Run
	ran  Ran
}

func (r *recorder) run(_ context.Context, run Run) (Ran, error) {
	r.runs = append(r.runs, run)
	if run.OnEvent != nil {
		for _, ev := range r.ran.Events {
			run.OnEvent(ev)
		}
	}
	return r.ran, nil
}

// hostFor is a host nobody has touched, except for a method that is itself a
// host action, which can only show what it runs with that action enabled.
func hostFor(name string) Host {
	action := coveredSpecs()[name].action
	if action == "" {
		return Host{}
	}
	return Host{Enabled: func(a, _ string) bool { return a == action }}
}

// coveredSpecs are the methods good and refused cover with every call: the
// specs, the formulas' (S-0984), the template upgrade's (S-1019), the
// host-wide checks' (S-1040), the usage measure's (S-1044), and the design
// system's (S-1045).
func coveredSpecs() map[string]spec {
	out := specs()
	maps.Copy(out, formulaSpecs())
	maps.Copy(out, upgradeSpecs(systemGit))
	maps.Copy(out, checksStateSpecs())
	maps.Copy(out, usageSpecs())
	maps.Copy(out, designSpecs())
	return out
}

func TestEveryWriteIsCovered(t *testing.T) {
	covered := coveredSpecs()
	for name := range covered {
		if _, ok := good[name]; !ok {
			t.Errorf("%s has no valid call in good: add one with the command line it must become", name)
		}
		if len(refused[name]) == 0 {
			t.Errorf("%s has no refusals in refused: say what must never reach its command line", name)
		}
	}
	if len(good) != len(covered) {
		t.Errorf("good names %d methods, there are %d", len(good), len(covered))
	}
}

func TestWritesBecomeTheCommandLinesTheDashboardUsedToRun(t *testing.T) {
	p := withStoryInProgress(t) // owner: olive
	for name, c := range good {
		if coveredSpecs()[name].do != nil {
			continue // answered in flai serve's process, with no command line; its own test covers it
		}
		rec := &recorder{ran: Ran{Stdout: []byte(`{"ok":true}`)}}
		res, rerr := writeMethods(rec.run, time.Now, hostFor(name))[name](context.Background(), p, json.RawMessage(c.params))
		if rerr != nil {
			t.Errorf("%s: %+v", name, rerr)
			continue
		}
		want := strings.ReplaceAll(c.args, "{root}", p.Root)
		if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != want || rec.runs[0].Stdin != c.stdin || rec.runs[0].Dir != p.Root {
			t.Errorf("%s ran\n  %q\nwant\n  %q (stdin %q, dir %s)", name, strings.Join(rec.runs[0].Args, " "), want, rec.runs[0].Stdin, rec.runs[0].Dir)
		}
		answer := `{"ok":true}`
		if name == "settings.notify" {
			// S-1041: answered the channel with no secret in it, not flai's answer; its own test covers it
			answer = `{"url_set":false,"url_host":"","command_set":false,"command_program":""}`
		}
		if w, ok := res.(Written); !ok || string(w.Data) != answer || w.Warnings == nil {
			t.Errorf("%s answered %#v", name, res)
		}
	}
}

// A story need not belong to an epic (S-0092): item.new leaves out --epic
// entirely rather than refusing for a missing parent.
func TestItemNewStoryWithNoEpic(t *testing.T) {
	p := withDocs(t)
	rec := &recorder{ran: Ran{Stdout: []byte(`{"ok":true}`)}}
	params := `{"type":"story","title":"Standalone","body":"## Goal\nx\n",` + rid + `}`
	_, rerr := writeMethods(rec.run, time.Now, hostFor("item.new"))["item.new"](context.Background(), p, json.RawMessage(params))
	if rerr != nil {
		t.Fatalf("story with no epic: %+v", rerr)
	}
	if len(rec.runs) != 1 {
		t.Fatalf("ran %d commands", len(rec.runs))
	}
	args := strings.Join(rec.runs[0].Args, " ")
	if strings.Contains(args, "--epic") {
		t.Errorf("a story with no parent should not carry --epic: %s", args)
	}
	if !strings.HasPrefix(args, "story new --nature=feature --owner=olive --body-stdin") {
		t.Errorf("ran %s", args)
	}
}

// I-0071: item.new and item.edit pass on a touch that starts with a dot, as
// flai takes it, and refuse one that leaves the repository, saying what a
// touch may be, before anything runs.
func TestItemWritesTakeATouchStartingWithADot(t *testing.T) {
	p := withDocs(t)
	hash := `"hash":"` + strings.Repeat("a", 64) + `",`
	for name, c := range map[string]struct{ params, want string }{
		"item.new":  {`{"type":"story","title":"t","body":"b","touches":[".claude/agents/planner.md"," .github/workflows/ "],` + rid + `}`, " --touches=.claude/agents/planner.md --touches=.github/workflows/ "},
		"item.edit": {`{"id":"S-0001",` + hash + `"touches":[".claude/agents"],` + rid + `}`, " --touches=.claude/agents "},
	} {
		rec := &recorder{ran: Ran{Stdout: []byte(`{"ok":true}`)}}
		if _, e := writeMethods(rec.run, time.Now, Host{})[name](context.Background(), p, json.RawMessage(c.params)); e != nil {
			t.Fatalf("%s: %+v", name, e)
		}
		if got := strings.Join(rec.runs[0].Args, " "); !strings.Contains(got, c.want) {
			t.Errorf("%s ran %q, want %q in it", name, got, c.want)
		}
	}
	for name, params := range map[string]string{
		"item.new":  `{"type":"story","title":"t","body":"b","touches":["../x"],` + rid + `}`,
		"item.edit": `{"id":"S-0001",` + hash + `"touches":["a/../../b"],` + rid + `}`,
	} {
		rec := &recorder{}
		_, e := writeMethods(rec.run, time.Now, Host{})[name](context.Background(), p, json.RawMessage(params))
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "give a repository path or component name") || len(rec.runs) != 0 {
			t.Errorf("%s: error %+v, ran %d command(s)", name, e, len(rec.runs))
		}
	}
}

// S-0198: issue.list without a story lists every issue, issue.story without
// an epic makes a story under none, from the main checkout's issue without a
// recording story, and a story flai check refuses is
// Refused, as item.new's is.
func TestIssueMethodsWithTheirOptionsLeftOut(t *testing.T) {
	p := withDocs(t)
	for name, c := range map[string]struct{ params, args string }{
		"issue.list":  {`{}`, "issue list --json"},
		"issue.story": {`{"id":"I-12",` + rid + `}`, "issue story I-12 --owner=olive --autocommit --trailer=" + Trailer + " --json"},
	} {
		rec := &recorder{ran: Ran{Stdout: []byte(`[]`)}}
		if _, e := writeMethods(rec.run, time.Now, Host{})[name](context.Background(), p, json.RawMessage(c.params)); e != nil {
			t.Fatalf("%s: %+v", name, e)
		}
		if got := strings.Join(rec.runs[0].Args, " "); got != c.args {
			t.Errorf("%s ran %q, want %q", name, got, c.args)
		}
	}
	rec := &recorder{ran: Ran{Exit: 4, Stdout: []byte(`{"refused":{"findings":[{"rule":"item.heading"}]}}`), Events: []map[string]any{{"level": "FATAL", "err": "refused: flai check has 1 finding(s)"}}}}
	_, e := writeMethods(rec.run, time.Now, Host{})["issue.story"](context.Background(), p, json.RawMessage(good["issue.story"].params))
	if e == nil || e.Code != Refused || e.Data.(map[string]any)["findings"] == nil {
		t.Errorf("a refusal: %+v", e)
	}
}

// S-0900: issue.list with open_stories passes --open-stories, so the
// dashboard lists the issues the open stories recorded on their branches
// beside main's; with story beside it, it is refused before flai runs, as
// flai refuses --open-stories with --story.
func TestIssueListWithOpenStories(t *testing.T) {
	p := withDocs(t)
	for params, want := range map[string]string{
		`{"open_stories":true}`:                   "issue list --open-stories --json",
		`{"open_stories":false,"story":"S-0198"}`: "issue list --story=S-0198 --json",
	} {
		rec := &recorder{ran: Ran{Stdout: []byte(`[]`)}}
		if _, e := writeMethods(rec.run, time.Now, Host{})["issue.list"](context.Background(), p, json.RawMessage(params)); e != nil {
			t.Fatalf("%s: %+v", params, e)
		}
		if got := strings.Join(rec.runs[0].Args, " "); got != want {
			t.Errorf("%s ran %q, want %q", params, got, want)
		}
	}
	rec := &recorder{}
	_, e := writeMethods(rec.run, time.Now, Host{})["issue.list"](context.Background(), p, json.RawMessage(`{"open_stories":true,"story":"S-0198"}`))
	if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "open_stories") || !strings.Contains(e.Message, "story") || len(rec.runs) != 0 {
		t.Errorf("open_stories with story: error %+v, ran %d command(s)", e, len(rec.runs))
	}
}

// S-0275: issue.new and issue.bump with only what they need leave out the
// occurrence's flags, issue.close takes no story, and an exit 4 from any of
// them is Refused with flai's data, as issue.story's is.
func TestIssueWritesWithTheirOptionsLeftOutAndRefused(t *testing.T) {
	p := withDocs(t)
	for name, c := range map[string]struct{ params, args string }{
		"issue.new":   {`{"title":"Lint is slow","class":"efficiency",` + rid + `}`, "issue new --class=efficiency --autocommit --trailer=" + Trailer + " --json -- Lint is slow"},
		"issue.bump":  {`{"id":"I-12",` + rid + `}`, "issue bump I-12 --autocommit --trailer=" + Trailer + " --json"},
		"issue.close": {`{"id":"I-12","reason":"gone",` + rid + `}`, "issue close I-12 --reason=gone --autocommit --trailer=" + Trailer + " --json"},
	} {
		rec := &recorder{ran: Ran{Stdout: []byte(`{"id":"I-0012","committed":true,"commit":"abc1234"}`)}}
		if _, e := writeMethods(rec.run, time.Now, Host{})[name](context.Background(), p, json.RawMessage(c.params)); e != nil {
			t.Fatalf("%s: %+v", name, e)
		}
		if got := strings.Join(rec.runs[0].Args, " "); got != c.args || rec.runs[0].Dir != p.Root {
			t.Errorf("%s ran %q in %s, want %q in the main checkout %s", name, got, rec.runs[0].Dir, c.args, p.Root)
		}
		refusal := Ran{Exit: 4, Stdout: []byte(`{"refused":{"findings":[{"rule":"issues.front-matter"}]}}`), Events: []map[string]any{{"level": "FATAL", "err": "refused: flai check has 1 finding(s)"}}}
		rec = &recorder{ran: refusal}
		_, e := writeMethods(rec.run, time.Now, Host{})[name](context.Background(), p, json.RawMessage(good[name].params))
		if e == nil || e.Code != Refused || e.Data.(map[string]any)["findings"] == nil {
			t.Errorf("%s: exit 4 should be Refused with the findings: %+v", name, e)
		}
	}
}

func TestWhatIsNotDataNeverReachesACommandLine(t *testing.T) {
	p := withDocs(t)
	for name, list := range refused {
		for _, params := range list {
			rec := &recorder{}
			_, rerr := writeMethods(rec.run, time.Now, Host{})[name](context.Background(), p, json.RawMessage(params))
			if rerr == nil || rerr.Code != channel.CodeInvalidParams || len(rec.runs) != 0 {
				t.Errorf("%s %s: error %+v, ran %d command(s)", name, params, rerr, len(rec.runs))
			}
		}
	}
}

func TestARepeatedWriteIsAnsweredFromTheJournal(t *testing.T) {
	p := withStoryInProgress(t)
	now := time.Date(2026, 9, 20, 9, 0, 0, 0, time.UTC)
	for name, c := range good {
		if coveredSpecs()[name].reads {
			continue
		}
		rec := &recorder{ran: Ran{Stdout: []byte(`{"n":1}`)}}
		m := writeMethods(rec.run, func() time.Time { return now }, hostFor(name))[name]
		first, e1 := m(context.Background(), p, json.RawMessage(c.params))
		rec.ran = Ran{Stdout: []byte(`{"n":2}`)}
		second, e2 := m(context.Background(), p, json.RawMessage(c.params))
		if e1 != nil || e2 != nil || len(rec.runs) != 1 || string(first.(Written).Data) != string(second.(Written).Data) {
			t.Errorf("%s: ran %d times; %v %v", name, len(rec.runs), e1, e2)
		}
		// another request ID is another write, and an old entry is forgotten
		other := strings.Replace(c.params, "req-00000001", "req-00000002", 1)
		if _, e := m(context.Background(), p, json.RawMessage(other)); e != nil || len(rec.runs) != 2 {
			t.Errorf("%s: a new request ID must run: %d %v", name, len(rec.runs), e)
		}
		now = now.Add(journalKeeps + time.Minute)
		if _, e := m(context.Background(), p, json.RawMessage(c.params)); e != nil || len(rec.runs) != 3 {
			t.Errorf("%s: a forgotten request ID must run: %d %v", name, len(rec.runs), e)
		}
	}
}

func TestOutcomes(t *testing.T) {
	p := withDocs(t)
	call := func(name string, ran Ran) (any, *channel.Error) {
		rec := &recorder{ran: ran}
		return writeMethods(rec.run, time.Now, Host{})[name](context.Background(), p, json.RawMessage(good[name].params))
	}
	fatal := func(msg string) []map[string]any { return []map[string]any{{"level": "FATAL", "err": msg}} }

	res, _ := call("item.move", Ran{Stdout: []byte(`{"id":"S-0001"}`), Events: []map[string]any{{"level": "WARN", "msg": "policy", "detail": "WIP limit for ready is 5, this makes 6"}, {"level": "INFO", "msg": "x"}}})
	if w := res.(Written); len(w.Warnings) != 1 || w.Warnings[0] != "WIP limit for ready is 5, this makes 6" {
		t.Errorf("warnings: %+v", w)
	}
	if _, e := call("item.move", Ran{Exit: 1, Events: fatal("rule: S-0001 cannot go from review to cancelled")}); e == nil || e.Code != Rule || e.Message != "S-0001 cannot go from review to cancelled" {
		t.Errorf("a rule: %+v", e)
	}
	if _, e := call("item.move", Ran{Exit: 1, Events: fatal("disk full")}); e == nil || e.Code != channel.CodeInternal || e.Message != "disk full" {
		t.Errorf("a failure: %+v", e)
	}
	// S-0077: a write aimed at an item that is not there is 404, as a read is,
	// not a failure of flai's. The words are workitem's own, taken from the
	// lookup itself, so a change of wording fails here and not in a dashboard.
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	_, missing := repo.Get("S-9999")
	if missing == nil {
		t.Fatal("S-9999 should not exist in the fixture")
	}
	for _, said := range []string{missing.Error(), "move: " + missing.Error()} {
		if _, e := call("item.move", Ran{Exit: 1, Events: fatal(said)}); e == nil || e.Code != NotFound || e.Message != said {
			t.Errorf("a missing item, said as %q: %+v", said, e)
		}
	}
	if _, e := call("item.move", Ran{Exit: 1, Events: fatal("the remote was not found")}); e == nil || e.Code != channel.CodeInternal {
		t.Errorf("only an item's absence is a 404: %+v", e)
	}
	_, e := call("doc.save", Ran{Exit: 3, Stdout: []byte(`{"conflict":{"hash":"h2","current":"# theirs\n"}}`), Events: fatal("conflict: the file changed")})
	if e == nil || e.Code != Conflict || e.Message != "the file changed" || e.Data.(map[string]any)["hash"] != "h2" {
		t.Errorf("a conflict: %+v", e)
	}
	_, e = call("item.new", Ran{Exit: 4, Stdout: []byte(`{"refused":{"findings":[{"rule":"item.heading"}]}}`), Events: fatal("refused: flai check has 1 finding(s)")})
	if e == nil || e.Code != Refused || e.Data.(map[string]any)["findings"] == nil {
		t.Errorf("a refusal: %+v", e)
	}
	if _, e := call("item.move", Ran{Stdout: []byte("not json")}); e == nil || !strings.Contains(e.Message, "not JSON") {
		t.Errorf("output that is not JSON: %+v", e)
	}
	if res, e := call("item.unblock", Ran{}); e != nil || string(res.(Written).Data) != "null" {
		t.Errorf("no output: %+v %+v", res, e)
	}
}

// ADR-0402 § 2: a write whose command's fatal event names actions is refused
// with them served in its data, each with its host action and whether it is
// on, and a repeat of the request is answered with the same served refusal.
func TestAWriteIsRefusedWithTheActionsItsCommandEmitted(t *testing.T) {
	p := withDocs(t)
	rec := &recorder{ran: Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": "rule: S-0001 waits on its checks",
		"actions": []any{
			map[string]any{"method": "settings.action", "params": map[string]any{"action": "checks", "on": true}, "label": "Turn on checks", "follow": map[string]any{"kind": "answer"}},
			map[string]any{"method": "checks.run", "params": map[string]any{"id": "S-0001"}, "label": "Run the checks", "follow": map[string]any{"kind": "checks", "story": "S-0001"}},
		}}}}}
	host := Host{Enabled: func(action, root string) bool { return action == ActionSettings && root == p.Root }}
	m := writeMethods(rec.run, time.Now, host)["item.move"]
	for _, try := range []string{"first", "repeat"} {
		_, e := m(context.Background(), p, json.RawMessage(good["item.move"].params))
		if e == nil || e.Code != Rule || e.Message != "S-0001 waits on its checks" {
			t.Fatalf("%s: a rule: %+v", try, e)
		}
		acts, _ := e.Data.(map[string]any)["actions"].([]ServedAction)
		if len(acts) != 2 || acts[0].Method != "settings.action" || acts[0].HostAction != ActionSettings || !acts[0].Enabled ||
			acts[1].Method != "checks.run" || acts[1].HostAction != ActionChecks || acts[1].Enabled || acts[1].Follow.Story != "S-0001" {
			t.Errorf("%s: the actions are served: %+v", try, e.Data)
		}
	}
	if len(rec.runs) != 1 {
		t.Errorf("the repeat is answered from the journal, not run again: %d runs", len(rec.runs))
	}
}

// S-0433: the dashboard's answer on a thread runs flai thread reply or
// confirm as the owner, whose code writes the answer's digest entry, and the
// entry it names under digest, or the warning that none could be written,
// reaches the dashboard as flai printed it.
func TestTheDashboardsAnswerCarriesItsDigestEntry(t *testing.T) {
	p := withDocs(t) // owner: olive
	written := `{"id":"TH-0001","status":"answered","digest":{"id":"D-0007","path":"design/digest/D-0007-how-deep-nine.md","action":"written"}}`
	warned := `{"id":"TH-0001","status":"answered","digest":{"warning":"no digest entry was written for the operator's answer on TH-0001 at 2026-10-24T20:00:00Z: it has a secret's shape (rule digest.secret)"}}`
	for _, name := range []string{"thread.reply", "thread.confirm"} {
		for _, out := range []string{written, warned} {
			ran := Ran{Stdout: []byte(out)}
			if out == warned {
				ran.Events = []map[string]any{{"level": "WARN", "msg": "operator's answer not written to the digest", "detail": "no digest entry was written"}}
			}
			rec := &recorder{ran: ran}
			res, rerr := writeMethods(rec.run, time.Now, hostFor(name))[name](context.Background(), p, json.RawMessage(good[name].params))
			if rerr != nil {
				t.Fatalf("%s: %+v", name, rerr)
			}
			if args := strings.Join(rec.runs[0].Args, " "); !strings.Contains(args, "--by=olive") || !strings.Contains(args, "--json") {
				t.Errorf("%s ran %q, not as the owner with --json", name, args)
			}
			w, ok := res.(Written)
			if !ok || string(w.Data) != out {
				t.Errorf("%s answered %#v, want flai's JSON %s", name, res, out)
			}
			if out == warned && (len(w.Warnings) != 1 || w.Warnings[0] != "no digest entry was written") {
				t.Errorf("%s: the digest warning should reach the dashboard: %+v", name, w.Warnings)
			}
		}
	}
}

func TestAcceptanceSendsEachStepAsProgress(t *testing.T) {
	p := withDocs(t)
	rec := &recorder{ran: Ran{Stdout: []byte(`{"id":"S-0001"}`), Events: []map[string]any{{"level": "INFO", "msg": "story branch merged"}, {"level": "INFO", "msg": "archived"}}}}
	var steps []string
	ctx := channel.WithProgress(context.Background(), func(v any) { steps = append(steps, v.(map[string]any)["msg"].(string)) })
	if _, e := writeMethods(rec.run, time.Now, Host{})["accept.run"](ctx, p, json.RawMessage(good["accept.run"].params)); e != nil {
		t.Fatal(e)
	}
	if strings.Join(steps, "|") != "story branch merged|archived" {
		t.Errorf("steps: %v", steps)
	}
	// a move is not streamed
	steps = nil
	_, _ = writeMethods(rec.run, time.Now, Host{})["item.move"](ctx, p, json.RawMessage(good["item.move"].params))
	if len(steps) != 0 {
		t.Errorf("a move sent progress: %v", steps)
	}
}

// S-0378: flai accept's refusal for lint the fix left, exit 4, is Refused
// with each finding, a main checkout's and a story branch's, as the error's
// data, and its progress still ends with the error event.
func TestAcceptRunRefusedForUnfixedLintCarriesTheFindings(t *testing.T) {
	p := withDocs(t)
	reason := "S-0001 cannot be accepted: the files story/S-0001 changes hold lint the fix of the markdown tier could not fix:\n  markdown: docs/a.md:2:3 error MD009/no-trailing-spaces Trailing spaces\ncorrect them in .flai-cache/worktrees/S-0001, commit them on story/S-0001, and run flai accept S-0001 again"
	stdout := `{"refused":{"id":"S-0001","reason":` + strconv.Quote(reason) + `,"findings":[` +
		`{"tier":"markdown","checkout":"main","path":"wip/notes/n.md","line":1,"rule":"MD041","alias":"first-line-heading","message":"First line in a file should be a top-level heading"},` +
		`{"tier":"markdown","checkout":"story","story":"S-0001","path":"docs/a.md","line":2,"column":3,"level":"error","rule":"MD009","alias":"no-trailing-spaces","message":"Trailing spaces"}]}}`
	rec := &recorder{ran: Ran{Exit: 4, Stdout: []byte(stdout), Events: []map[string]any{
		{"level": "INFO", "msg": "acceptance step"},
		{"level": "FATAL", "msg": "command failed", "err": "rule: " + reason},
	}}}
	var steps []string
	ctx := channel.WithProgress(context.Background(), func(v any) { steps = append(steps, v.(map[string]any)["msg"].(string)) })
	_, e := writeMethods(rec.run, time.Now, Host{})["accept.run"](ctx, p, json.RawMessage(good["accept.run"].params))
	if e == nil || e.Code != Refused || e.Message != reason {
		t.Fatalf("exit 4 should be Refused with flai's reason: %+v", e)
	}
	data, _ := e.Data.(map[string]any)
	findings, _ := data["findings"].([]any)
	if data["id"] != "S-0001" || data["reason"] != reason || len(findings) != 2 {
		t.Fatalf("the error's data: %+v", e.Data)
	}
	inMain, story := findings[0].(map[string]any), findings[1].(map[string]any)
	if inMain["checkout"] != "main" || inMain["path"] != "wip/notes/n.md" || inMain["line"] != float64(1) || inMain["rule"] != "MD041" || inMain["story"] != nil {
		t.Errorf("the main checkout's finding: %+v", inMain)
	}
	if story["checkout"] != "story" || story["story"] != "S-0001" || story["path"] != "docs/a.md" || story["line"] != float64(2) || story["rule"] != "MD009" || story["message"] != "Trailing spaces" {
		t.Errorf("the story branch's finding: %+v", story)
	}
	if strings.Join(steps, "|") != "acceptance step|command failed" {
		t.Errorf("progress should end with the error event: %v", steps)
	}
}

// I-0145: item.move to done runs flai move --json, and its refusal for lint
// the fix left, exit 4, is Refused with the refused object as data, as
// accept.run's is.
func TestItemMoveToDoneRefusedCarriesTheRefusal(t *testing.T) {
	p := withDocs(t)
	reason := "S-0001 cannot be accepted: the main checkout's uncommitted files hold lint the fix of the markdown tier could not fix:\n  wip/notes/n.md:1: First line (markdown, MD041)\ncorrect them in the main checkout and run flai accept S-0001 again"
	unfixed := Ran{Exit: 4, Stdout: []byte(`{"refused":{"id":"S-0001","reason":` + strconv.Quote(reason) + `,"findings":[` +
		`{"tier":"markdown","checkout":"main","path":"wip/notes/n.md","line":1,"rule":"MD041","message":"First line"},` +
		`{"tier":"markdown","checkout":"story","story":"S-0001","path":"docs/a.md","line":2,"rule":"MD009","message":"Trailing spaces"}]}}`),
		Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": "rule: " + reason}}}
	rec := &recorder{ran: unfixed}
	_, e := writeMethods(rec.run, time.Now, Host{})["item.move"](context.Background(), p, json.RawMessage(`{"id":"S-0001","to":"done",`+rid+`}`))
	if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "move S-0001 done --by=olive --json" {
		t.Fatalf("item.move must run flai move with --json: %+v", rec.runs)
	}
	if e == nil || e.Code != Refused || e.Message != reason {
		t.Fatalf("exit 4 should be Refused with flai's reason: %+v", e)
	}
	data, _ := e.Data.(map[string]any)
	findings, _ := data["findings"].([]any)
	if data["id"] != "S-0001" || data["reason"] != reason || len(findings) != 2 {
		t.Fatalf("the error's data: %+v", e.Data)
	}
	if inMain, story := findings[0].(map[string]any), findings[1].(map[string]any); inMain["checkout"] != "main" || inMain["path"] != "wip/notes/n.md" ||
		story["checkout"] != "story" || story["story"] != "S-0001" || story["path"] != "docs/a.md" {
		t.Errorf("each finding's checkout: %+v %+v", inMain, story)
	}
}

// S-0221, ADR-0093: accept.run given by: orchestrator is the orchestrator's
// acceptance. It is refused, running nothing, while the project's
// accept_reviews is off, naming the permission; with it on, the commit and
// the evidence reach flai as a flag and on standard input.
func TestAcceptRunByTheOrchestratorNeedsAcceptReviews(t *testing.T) {
	p := withDocs(t)
	call := func(params string) (*recorder, *channel.Error) {
		rec := &recorder{ran: Ran{Stdout: []byte(`{"id":"S-0001"}`)}}
		_, e := writeMethods(rec.run, time.Now, Host{})["accept.run"](context.Background(), p, json.RawMessage(params))
		return rec, e
	}
	params := `{"id":"S-0001","by":"orchestrator","verified":"abc1234","evidence":"Verdict: pass\n- 1: x.go",` + rid + `}`
	rec, e := call(params)
	if e == nil || e.Code != Rule || len(rec.runs) != 0 {
		t.Fatalf("with accept_reviews off the orchestrator's acceptance is a rule and runs nothing: %+v, ran %d", e, len(rec.runs))
	}
	if want := "the orchestrator accepts a story only with orchestration.permissions.accept_reviews, which is off: ask the operator with thread_open on S-0001"; e.Message != want {
		t.Errorf("the refusal must name the permission:\n got %q\nwant %q", e.Message, want)
	}

	path := filepath.Join(p.Root, "system-flow.yaml")
	m, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(m, "orchestration:\n  permissions:\n    accept_reviews: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	rec, e = call(params)
	if e != nil || len(rec.runs) != 1 {
		t.Fatalf("with accept_reviews on: %+v, ran %d", e, len(rec.runs))
	}
	if got, want := strings.Join(rec.runs[0].Args, " "), "accept S-0001 --by=orchestrator --verified=abc1234 --evidence=- --json"; got != want || rec.runs[0].Stdin != "Verdict: pass\n- 1: x.go" {
		t.Errorf("ran %q with stdin %q, want %q with the evidence", got, rec.runs[0].Stdin, want)
	}
	if rec, e = call(`{"id":"S-0001","by":"orchestrator","verified":"--force",` + rid + `}`); e == nil || e.Code != channel.CodeInvalidParams || len(rec.runs) != 0 {
		t.Errorf("a verified commit that is not hex is refused: %+v", e)
	}
}

// S-0397, ADR-0170: under pull-request acceptance the dashboard's acceptance
// merges the story's pull request on the forge, so it is the forge host
// action. While that is off it is refused, running nothing, naming what
// enables it, and journalled; the orchestrator's is refused for its
// permission first. With it on, flai accept runs as it always has. Under
// local acceptance the forge action gates nothing.
func TestAcceptRunUnderPullRequestAcceptanceNeedsTheForgeAction(t *testing.T) {
	p := withDocs(t) // owner: olive
	var journal []Entry
	on := false
	host := Host{
		Enabled: func(action, root string) bool { return on && action == ActionForge && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	call := func(params string) (*recorder, *channel.Error) {
		rec := &recorder{ran: Ran{Stdout: []byte(`{"id":"S-0001"}`)}}
		_, e := writeMethods(rec.run, time.Now, host)["accept.run"](context.Background(), p, json.RawMessage(params))
		return rec, e
	}
	appendManifest := func(yaml string) {
		path := filepath.Join(p.Root, "system-flow.yaml")
		m, _ := os.ReadFile(path)
		if err := os.WriteFile(path, append(m, yaml...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	operator := `{"id":"S-0001",` + rid + `}`
	orchestrator := `{"id":"S-0001","by":"orchestrator","verified":"abc1234",` + rid + `}`

	if rec, e := call(operator); e != nil || len(rec.runs) != 1 || len(journal) != 0 {
		t.Fatalf("under local acceptance the forge action off gates nothing: %+v, ran %d, journal %+v", e, len(rec.runs), journal)
	}

	appendManifest("acceptance:\n  mode: pull-request\n")
	rec, e := call(operator)
	if e == nil || e.Code != Disabled || len(rec.runs) != 0 {
		t.Fatalf("with the forge action off the acceptance is refused and runs nothing: %+v, ran %d", e, len(rec.runs))
	}
	if want := `the host action "forge" is not enabled for this project. On the host, in the project, run: flai serve enable forge`; e.Message != want {
		t.Errorf("the refusal must name the host action:\n got %q\nwant %q", e.Message, want)
	}
	if data, _ := e.Data.(map[string]any); data["action"] != ActionForge || data["enable"] != "flai serve enable forge" {
		t.Errorf("the refusal's data says what enables it: %+v", e.Data)
	}
	if len(journal) != 1 || journal[0].Method != "accept.run" || journal[0].Action != ActionForge || journal[0].Outcome != "disabled" || journal[0].By != "olive" || journal[0].Root != p.Root {
		t.Errorf("the refusal is journalled: %+v", journal)
	}
	journal = nil
	if rec, e = call(orchestrator); e == nil || e.Code != Rule || len(rec.runs) != 0 || len(journal) != 0 {
		t.Errorf("the orchestrator's acceptance is refused for accept_reviews before the forge action: %+v, ran %d, journal %+v", e, len(rec.runs), journal)
	}
	appendManifest("orchestration:\n  permissions:\n    accept_reviews: true\n")
	if rec, e = call(orchestrator); e == nil || e.Code != Disabled || len(rec.runs) != 0 || len(journal) != 1 {
		t.Errorf("with accept_reviews on, the orchestrator's acceptance is refused for the forge action: %+v, ran %d, journal %+v", e, len(rec.runs), journal)
	}

	on, journal = true, nil
	for params, want := range map[string]string{
		operator:     "accept S-0001 --by=olive --json",
		orchestrator: "accept S-0001 --by=orchestrator --verified=abc1234 --json",
	} {
		rec, e = call(params)
		if e != nil || len(rec.runs) != 1 {
			t.Fatalf("with the forge action on, %s: %+v, ran %d", params, e, len(rec.runs))
		}
		if got := strings.Join(rec.runs[0].Args, " "); got != want || rec.runs[0].Dir != p.Root {
			t.Errorf("ran %q in %s, want %q in the project", got, rec.runs[0].Dir, want)
		}
	}
	if len(journal) != 0 {
		t.Errorf("an acceptance the forge action allows is not journalled here: %+v", journal)
	}
}

// S-0397, ADR-0170: the dashboard's flai accept runs in flai serve's own
// environment, so the forge token's variable reaches it and it merges on
// the forge directly, as flaiover, which never hands the merge off.
func TestTheDashboardsAcceptanceRunsWithServesEnvironment(t *testing.T) {
	p := withDocs(t) // owner: olive
	path := filepath.Join(p.Root, "system-flow.yaml")
	m, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(m, "acceptance:\n  mode: pull-request\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_TOKEN", "the-token")
	t.Setenv("FLAI_AGENT", "agent-S-0001")
	exe := filepath.Join(t.TempDir(), "flai")
	script := "#!/bin/sh\nprintf '{\"args\":\"%s\",\"token\":\"%s\",\"agent\":\"%s\"}' \"$*\" \"$GITHUB_TOKEN\" \"$FLAI_AGENT\"\n"
	if err := os.WriteFile(exe, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	host := Host{Enabled: func(action, root string) bool { return action == ActionForge && root == p.Root }}
	run := func(ctx context.Context, r Run) (Ran, error) { return runFlai(ctx, exe, r) }
	res, e := writeMethods(run, time.Now, host)["accept.run"](context.Background(), p, json.RawMessage(`{"id":"S-0001",`+rid+`}`))
	if e != nil {
		t.Fatal(e)
	}
	var said struct{ Args, Token, Agent string }
	if err := json.Unmarshal(res.(Written).Data, &said); err != nil {
		t.Fatalf("%v: %s", err, res.(Written).Data)
	}
	if said.Args != "accept S-0001 --by=olive --json" || said.Token != "the-token" || said.Agent != "flaiover" {
		t.Errorf("flai accept ran with %+v, want its arguments, serve's token, and FLAI_AGENT=flaiover", said)
	}
}

// S-0078, I-0028: flai runs on the host as the operator. What a dashboard may
// make it do with their credentials is off until they enable it by name, and
// every such request is written down, whatever became of it.
func TestHostActionsAreOffUntilEnabledAndJournalled(t *testing.T) {
	p := withDocs(t) // owner: olive
	var journal []Entry
	on := false
	host := Host{
		Enabled: func(action, root string) bool { return on && action == ActionPush && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	at := time.Date(2026, 9, 20, 13, 0, 0, 0, time.UTC)
	call := func(name string, ran Ran) ([]string, *channel.Error) {
		rec := &recorder{ran: ran}
		_, e := writeMethods(rec.run, func() time.Time { return at }, host)[name](context.Background(), p, json.RawMessage(good[name].params))
		var lines []string
		for _, r := range rec.runs {
			lines = append(lines, strings.Join(r.Args, " "))
		}
		return lines, e
	}

	// off: an acceptance never pushes or tags either way (S-0087); the push
	// action governs publish.run, not accept.run
	ran, e := call("accept.run", Ran{Stdout: []byte(`{"id":"S-0001"}`)})
	if e != nil || len(ran) != 1 {
		t.Fatalf("an acceptance with the action off: %v %+v", ran, e)
	}
	if len(journal) != 0 {
		t.Errorf("acceptance is no host action: %+v", journal)
	}
	ran, e = call("publish.run", Ran{})
	if e == nil || e.Code != Disabled || len(ran) != 0 || !strings.Contains(e.Message, "flai serve enable push") || e.Data.(map[string]any)["enable"] != "flai serve enable push" {
		t.Fatalf("a disabled action runs nothing and says what to run: %v %+v", ran, e)
	}
	if len(journal) != 1 || journal[0].Outcome != "disabled" || journal[0].Action != ActionPush || journal[0].By != "olive" || journal[0].Project != p.Key || journal[0].Root != p.Root || journal[0].At != "2026-09-20T13:00:00Z" || journal[0].RequestID == "" {
		t.Errorf("the refusal is journalled: %+v", journal)
	}

	// on: the same command line either way
	on, journal = true, nil
	ran, e = call("accept.run", Ran{Stdout: []byte(`{"id":"S-0001"}`)})
	if e != nil || len(ran) != 1 {
		t.Fatalf("an acceptance with the action on: %v %+v", ran, e)
	}
	ran, e = call("publish.run", Ran{Stdout: []byte(`{"pushed":true,"tags":["cli/v1.1.0"],"published":["origin v1.1.0 (abc1234)"]}`)})
	if e != nil || len(ran) != 1 || ran[0] != "release --pending --json" {
		t.Fatalf("publish.run: %v %+v", ran, e)
	}
	_, _ = call("publish.run", Ran{Stdout: []byte(`{"pushed":false,"reason":"nothing pending"}`)})
	_, _ = call("publish.run", Ran{Stdout: []byte(`{"pushed":false,"tags":["cli/v1.1.0"],"push_error":"rejected"}`)})
	_, e = call("publish.run", Ran{Exit: 3, Events: []map[string]any{{"level": "FATAL", "err": "conflict: main and origin/main have diverged"}}})
	if e == nil || e.Code != Conflict || e.Message != "main and origin/main have diverged" {
		t.Errorf("a remote that moved is a conflict with its reason: %+v", e)
	}
	// accept.run is never journalled as a host action (S-0087): it never
	// pushes, so it never uses the push action.
	want := []struct{ method, outcome, detail string }{
		{"publish.run", "done", "pushed with tags cli/v1.1.0; published origin v1.1.0 (abc1234)"},
		{"publish.run", "done", "nothing pushed: nothing pending"},
		{"publish.run", "failed", "not pushed: rejected"},
		{"publish.run", "failed", "main and origin/main have diverged"},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i, w := range want {
		if got := journal[i]; got.Method != w.method || got.Outcome != w.outcome || got.Detail != w.detail || got.Action != ActionPush {
			t.Errorf("entry %d: %+v, want %+v", i, got, w)
		}
	}
}

// S-0222: Publisher publishes as publish.run does, for the orchestrator's
// release_publish: nothing runs while the push action is off, publish.run's
// command line with --require-pending runs while it is on (ADR-0316 §2),
// exit 3 is a conflict with flai's words, exit 2, another publish having
// released what was pending, is flai's answer naming covered_by and no
// refusal, and the journal names who asked and why, apart from the
// operator's runs.
func TestPublisherPublishesAsPublishRunDoes(t *testing.T) {
	p := withDocs(t) // owner: olive
	var journal []Entry
	on := false
	at := time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)
	rec := &recorder{}
	pb := Publisher{Run: rec.run, Now: func() time.Time { return at }, Host: Host{
		Enabled: func(action, root string) bool { return on && action == ActionPush && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	}}
	publish := func(ran Ran) (Written, *channel.Error) {
		rec.ran = ran
		return pb.Publish(context.Background(), p, "mcp.release_publish", "orchestrator (claude)", "threshold: the count, 2, is at or over 2")
	}

	_, e := publish(Ran{Stdout: []byte(`{"pushed":true}`)})
	if e == nil || e.Code != Disabled || len(rec.runs) != 0 || !strings.Contains(e.Message, "flai serve enable push") {
		t.Fatalf("with push off nothing runs, and it says what enables it: %+v, ran %d", e, len(rec.runs))
	}
	if len(journal) != 1 || journal[0] != (Entry{At: "2026-10-06T09:00:00Z", Action: ActionPush, Method: "mcp.release_publish", Project: p.Key, Root: p.Root, By: "orchestrator (claude)", Outcome: "disabled", Detail: "threshold: the count, 2, is at or over 2"}) {
		t.Errorf("the refusal is journalled with who asked and why: %+v", journal)
	}

	on, journal = true, nil
	w, e := publish(Ran{Stdout: []byte(`{"pushed":true,"tags":["cli/v1.1.0"],"plans":[]}`)})
	if e != nil || len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "release --pending --require-pending --json" || rec.runs[0].Dir != p.Root || !strings.Contains(string(w.Data), "cli/v1.1.0") {
		t.Fatalf("publish.run's command line with --require-pending, in the project: %+v %+v %s", e, rec.runs, w.Data)
	}
	if good["publish.run"].args != "release --pending --json" {
		t.Errorf("publish.run's own command line is unchanged (ADR-0316 §6): %q", good["publish.run"].args)
	}
	w, e = publish(Ran{Exit: 2, Stdout: []byte(`{"plans":[],"tags":[],"pushed":false,"reason":"nothing pending","covered_by":[{"component":"cli","version":"1.1.0","tag":"cli/v1.1.0","commit":"abc1234"}]}`),
		Events: []map[string]any{{"level": "FATAL", "err": "nothing pending: another publish released it, cli/v1.1.0 at abc1234"}}})
	if e != nil || !strings.Contains(string(w.Data), `"covered_by"`) {
		t.Errorf("exit 2 is flai's answer, naming covered_by, not a refusal: %+v %s", e, w.Data)
	}
	_, e = publish(Ran{Exit: 3, Events: []map[string]any{{"level": "FATAL", "err": "conflict: refusing to publish: origin has cli/v1.4.0 (here cli/v1.0.0)"}}})
	if e == nil || e.Code != Conflict || e.Message != "refusing to publish: origin has cli/v1.4.0 (here cli/v1.0.0)" {
		t.Errorf("exit 3 is a conflict with flai's words: %+v", e)
	}
	want := []Entry{
		{At: "2026-10-06T09:00:00Z", Action: ActionPush, Method: "mcp.release_publish", Project: p.Key, Root: p.Root, By: "orchestrator (claude)", Outcome: "done", Detail: "threshold: the count, 2, is at or over 2: pushed with tags cli/v1.1.0"},
		{At: "2026-10-06T09:00:00Z", Action: ActionPush, Method: "mcp.release_publish", Project: p.Key, Root: p.Root, By: "orchestrator (claude)", Outcome: "done", Detail: "threshold: the count, 2, is at or over 2: nothing pushed: nothing pending; covered by cli/v1.1.0"},
		{At: "2026-10-06T09:00:00Z", Action: ActionPush, Method: "mcp.release_publish", Project: p.Key, Root: p.Root, By: "orchestrator (claude)", Outcome: "failed", Detail: "threshold: the count, 2, is at or over 2: refusing to publish: origin has cli/v1.4.0 (here cli/v1.0.0)"},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i := range want {
		if journal[i] != want[i] {
			t.Errorf("entry %d:\n got %+v\nwant %+v", i, journal[i], want[i])
		}
	}
}

// S-0811: a publish a tier of verify_at.publish's suites failed (exit 5,
// ADR-0312 §6) answers the dashboard's publish.run and the orchestrator's
// release_publish alike with Refused, carrying flai's message, which names
// the suite, the tier, and the log, and the run's publish_suites as data; the
// journal records it as refused, apart from a conflict (exit 3, failed) and
// from a push the host action held (disabled).
func TestAPublishAFailedSuiteRefusedSaysWhichAndIsJournalledApart(t *testing.T) {
	p := withDocs(t) // owner: olive
	var journal []Entry
	on := false
	host := Host{
		Enabled: func(action, root string) bool { return on && action == ActionPush && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	at := time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC)
	const said = "publish refused: tier unit of suite flai failed at abc1234, which verify_at.publish in design/workflows/workflow.yaml runs before a release, so nothing was applied, committed, tagged, or pushed; its whole output is in /p/.flai-cache/publish/20261118T090000Z/unit.log: fix it on the main branch, then run flai release --pending again"
	suiteFailed := Ran{Exit: 5,
		Stdout: []byte(`{"plans":[],"tags":[],"pushed":false,"publish_suites":{"suites":["flai"],"head":"abc1234","log":"/p/.flai-cache/publish/20261118T090000Z","passed":false,"tiers":[{"suite":"flai","name":"unit","state":"failed"}]}}`),
		Events: []map[string]any{{"level": "FATAL", "err": said}}}
	conflict := Ran{Exit: 3, Events: []map[string]any{{"level": "FATAL", "err": "conflict: main and origin/main have diverged"}}}

	refusedWithFlaisWords := func(who string, e *channel.Error) {
		t.Helper()
		if e == nil || e.Code != Refused || e.Message != said {
			t.Fatalf("%s: a failed suite is Refused with flai's message, naming the suite, the tier, and the log: %+v", who, e)
		}
		data, _ := e.Data.(map[string]any)
		suites, _ := data["publish_suites"].(map[string]any)
		if suites["passed"] != false || suites["log"] != "/p/.flai-cache/publish/20261118T090000Z" || data["pushed"] != false {
			t.Errorf("%s: the run's publish_suites is the refusal's data: %+v", who, e.Data)
		}
	}

	// the dashboard's publish.run
	dashboard := func(ran Ran) *channel.Error {
		rec := &recorder{ran: ran}
		_, e := writeMethods(rec.run, func() time.Time { return at }, host)["publish.run"](context.Background(), p, json.RawMessage(good["publish.run"].params))
		return e
	}
	if e := dashboard(Ran{}); e == nil || e.Code != Disabled {
		t.Fatalf("publish.run with push off is Disabled: %+v", e)
	}
	on = true
	refusedWithFlaisWords("publish.run", dashboard(suiteFailed))
	if e := dashboard(conflict); e == nil || e.Code != Conflict {
		t.Errorf("publish.run: exit 3 is still a conflict: %+v", e)
	}

	// the orchestrator's release_publish
	on = false
	pb := Publisher{Run: (&recorder{ran: suiteFailed}).run, Now: func() time.Time { return at }, Host: host}
	if _, e := pb.Publish(context.Background(), p, "mcp.release_publish", "orchestrator (claude)", "threshold"); e == nil || e.Code != Disabled {
		t.Fatalf("release_publish with push off is Disabled: %+v", e)
	}
	on = true
	_, e := pb.Publish(context.Background(), p, "mcp.release_publish", "orchestrator (claude)", "threshold")
	refusedWithFlaisWords("release_publish", e)
	pb.Run = (&recorder{ran: conflict}).run
	if _, e := pb.Publish(context.Background(), p, "mcp.release_publish", "orchestrator (claude)", "threshold"); e == nil || e.Code != Conflict {
		t.Errorf("release_publish: exit 3 is still a conflict: %+v", e)
	}

	want := []struct{ method, outcome, detail string }{
		{"publish.run", "disabled", ""},
		{"publish.run", "refused", said},
		{"publish.run", "failed", "main and origin/main have diverged"},
		{"mcp.release_publish", "disabled", "threshold"},
		{"mcp.release_publish", "refused", "threshold: " + said},
		{"mcp.release_publish", "failed", "threshold: main and origin/main have diverged"},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i, w := range want {
		if got := journal[i]; got.Method != w.method || got.Outcome != w.outcome || got.Detail != w.detail || got.Action != ActionPush {
			t.Errorf("entry %d: %+v, want %+v", i, got, w)
		}
	}
}

// Nothing a dashboard can ask for changes the host's settings unless the
// operator turned on the settings action in a shell (ADR-0029, S-0105), and
// nothing it can ask for turns that action on or off, or reads the journal
// or the rest of the configuration. The one key it sets, the hosts the
// dashboard accepts (S-0489), it sets only under the settings action on for
// every project.
func TestOnlySettingsTouchesTheHostConfiguration(t *testing.T) {
	for name := range Methods("test", nil) {
		for _, word := range []string{"config", "journal", "enable", "disable"} {
			if strings.Contains(name, word) {
				t.Errorf("%s: the host's configuration and journal are the operator's, on the host", name)
			}
		}
	}
	for name, sp := range specs() {
		args, _, e := sp.build(channel.Project{Root: t.TempDir()}, json.RawMessage(good[name].params))
		if e != nil || len(args) == 0 {
			continue
		}
		// S-0489: the one key the dashboard sets, under the settings action on
		// for every project; no method reads the configuration or sets another key
		hosts := name == "settings.dashboard_hosts" && sp.action == ActionSettings && sp.hostwide && len(args) == 5 &&
			strings.Join(args[:4], " ") == "config set -- dashboard.allowed_hosts"
		if args[0] == "config" && !hosts {
			t.Errorf("%s runs flai config", name)
		}
		host := args[0] == "serve" || args[0] == "agent" || (len(args) > 1 && args[1] == "token" && (args[0] == "dashboard" || args[0] == "mcp"))
		// S-0116, S-0115: starting a story's agent is the agent action's, and changes no setting; so is stopping it (S-0170)
		now := (name == "agent.restart" || name == "agent.start" || name == "agent.commit" || name == "agent.stop") && sp.action == ActionAgent && strings.Join(args[:3], " ") == "serve "+strings.Replace(name, ".", " ", 1)
		// S-0228: stopping and starting the orchestrator is the orchestrate action's, and changes no setting
		now = now || ((name == "orchestrate.stop" || name == "orchestrate.start") && sp.action == ActionOrchestrate && strings.Join(args[:3], " ") == "serve "+strings.Replace(name, ".", " ", 1))
		// S-0946: probing a harness is a read, and changes no setting
		now = now || (name == "settings.harness_test" && sp.reads && len(args) == 5 && strings.Join(args[:4], " ") == "serve agent harness test")
		if host && !now && sp.action != ActionSettings {
			t.Errorf("%s runs flai %s without the settings action", name, strings.Join(args[:2], " "))
		}
		// a read changes nothing, so, as settings.get, it needs no action (S-0295: settings.shared_check)
		if strings.HasPrefix(name, "settings.") && !sp.reads && sp.action != ActionSettings {
			t.Errorf("%s is not gated by the settings action", name)
		}
	}
	if info := enabledActions(Host{}, "/x"); len(info) != len(Actions)-len(shellOnly) || info[ActionPush] {
		t.Errorf("project.info names every action a dashboard sees and says none is on: %+v", info)
	}
}

// ADR-0067: publishing is the one way accepted work reaches the remote. No
// method pushes accepted work or says what a push would send; publish.run
// stays under the push action; and auto-publish, the operator's shell tool,
// is neither shown to a dashboard nor turned on or off by one.
func TestTheDashboardPublishesAndNeverPushes(t *testing.T) {
	p := withDocs(t)
	host := Host{Enabled: func(string, string) bool { return true }}
	table := MethodsFor("test", nil, host)
	for _, name := range []string{"push.run", "push.pending"} {
		if _, ok := table[name]; ok {
			t.Errorf("%s is still a method: the dashboard publishes, it does not push", name)
		}
	}
	if _, ok := table["publish.run"]; !ok || specs()["publish.run"].action != ActionPush {
		t.Errorf("publish.run is a method under the push action: %+v", specs()["publish.run"])
	}
	if info := enabledActions(host, p.Root); !info[ActionPush] {
		t.Errorf("project.info says the push action is on: %+v", info)
	} else if _, ok := info[ActionAutoPublish]; ok {
		t.Errorf("project.info names auto-publish: %+v", info)
	}
	if DashboardSees(ActionAutoPublish) || !DashboardSees(ActionPush) || DashboardSees("pull") {
		t.Error("a dashboard sees push, and neither auto-publish nor what is no host action")
	}
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, host)
	for i, on := range []string{"true", "false"} {
		params := fmt.Sprintf(`{"action":"auto-publish","on":%s,"request_id":"req-0000000%d"}`, on, i+2)
		_, e := m["settings.action"](context.Background(), p, json.RawMessage(params))
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "flai serve enable auto-publish") || !strings.Contains(e.Message, "flai serve disable auto-publish") || !strings.Contains(e.Message, "ADR-0067") {
			t.Errorf("settings.action %s: %+v, want a refusal naming what to run in a shell", params, e)
		}
	}
	if len(rec.runs) != 0 {
		t.Errorf("a refused setting ran %+v", rec.runs)
	}
}

// S-0393: forge is a host action, off by default, that a dashboard sees and
// that says what it has flai serve do: push a story under pull-request
// acceptance and open its pull request with the token the host names,
// which no agent holds. No method asks for it.
func TestForgeIsAHostActionOffByDefault(t *testing.T) {
	means, ok := Actions[ActionForge]
	if !ok || ActionForge != "forge" || !DashboardSees(ActionForge) {
		t.Fatalf("forge is a host action a dashboard sees: %q", means)
	}
	for _, want := range []string{"pull-request", "origin", "pull request", "flai serve forge", "GITHUB_TOKEN", "never get the token's variable", "flai forge push", "acceptance.mode local, nothing is pushed"} {
		if !strings.Contains(means, want) {
			t.Errorf("forge's text lacks %q: %q", want, means)
		}
	}
	if EnableCommand(ActionForge) != "flai serve enable forge" {
		t.Errorf("enabled with %q", EnableCommand(ActionForge))
	}
	if on, ok := enabledActions(Host{}, "/x")[ActionForge]; !ok || on {
		t.Errorf("project.info names forge, off with nothing enabled: %v %v", on, ok)
	}
	for name, sp := range specs() {
		if sp.action == ActionForge {
			t.Errorf("%s asks for the forge action, which flai serve takes alone", name)
		}
	}
}

// S-0257: auto-approve, which has permission_prompt allow a flai serve
// agent's write under .claude/ without asking, is the operator's shell tool
// as auto-publish is (ADR-0067): a dashboard is neither told of it nor turns
// it on or off, even with every action and the settings action on.
func TestAutoApproveIsTheShellsAlone(t *testing.T) {
	p := withDocs(t)
	if !strings.Contains(Actions[ActionAutoApprove], "permission_prompt") || !strings.Contains(Actions[ActionAutoApprove], ".claude/") {
		t.Errorf("auto-approve says what it has flai do: %q", Actions[ActionAutoApprove])
	}
	host := Host{Enabled: func(string, string) bool { return true }}
	if info := enabledActions(host, p.Root); !info[ActionPush] {
		t.Errorf("project.info says the push action is on: %+v", info)
	} else if _, ok := info[ActionAutoApprove]; ok {
		t.Errorf("project.info names auto-approve: %+v", info)
	}
	if DashboardSees(ActionAutoApprove) {
		t.Error("a dashboard sees auto-approve")
	}
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, host)
	for i, on := range []string{"true", "false"} {
		params := fmt.Sprintf(`{"action":"auto-approve","on":%s,"request_id":"req-0000001%d"}`, on, i+2)
		_, e := m["settings.action"](context.Background(), p, json.RawMessage(params))
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "flai serve enable auto-approve") || !strings.Contains(e.Message, "flai serve disable auto-approve") || !strings.Contains(e.Message, "ADR-0067") {
			t.Errorf("settings.action %s: %+v, want a refusal naming what to run in a shell", params, e)
		}
	}
	if len(rec.runs) != 0 {
		t.Errorf("a refused setting ran %+v", rec.runs)
	}
}

// S-0387, ADR-0158: auto-upgrade, which has flai serve upgrade the flai on
// the host, is the operator's shell tool as auto-approve is (ADR-0067): a
// dashboard is neither told of it nor turns it on or off, even with every
// action and the settings action on.
func TestAutoUpgradeIsTheShellsAlone(t *testing.T) {
	p := withDocs(t)
	if !strings.Contains(Actions[ActionAutoUpgrade], "flai host") || !strings.Contains(Actions[ActionAutoUpgrade], "thread") {
		t.Errorf("auto-upgrade says what it has flai do: %q", Actions[ActionAutoUpgrade])
	}
	host := Host{Enabled: func(string, string) bool { return true }}
	if info := enabledActions(host, p.Root); !info[ActionPush] {
		t.Errorf("project.info says the push action is on: %+v", info)
	} else if _, ok := info[ActionAutoUpgrade]; ok {
		t.Errorf("project.info names auto-upgrade: %+v", info)
	}
	if DashboardSees(ActionAutoUpgrade) {
		t.Error("a dashboard sees auto-upgrade")
	}
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, host)
	for i, on := range []string{"true", "false"} {
		params := fmt.Sprintf(`{"action":"auto-upgrade","on":%s,"request_id":"req-0000002%d"}`, on, i+2)
		_, e := m["settings.action"](context.Background(), p, json.RawMessage(params))
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "flai serve enable auto-upgrade") || !strings.Contains(e.Message, "flai serve disable auto-upgrade") {
			t.Errorf("settings.action %s: %+v, want a refusal naming what to run in a shell", params, e)
		}
	}
	if len(rec.runs) != 0 {
		t.Errorf("a refused setting ran %+v", rec.runs)
	}
}

// ADR-0158: flai serve asks for no upgrade while a dashboard write runs in
// its process, which a restart would cut: WritesRunning counts a write for
// as long as its flai command runs, and a read not at all.
func TestWritesRunningCountsAWriteWhileItRuns(t *testing.T) {
	p := withDocs(t)
	var during []int
	run := func(context.Context, Run) (Ran, error) {
		during = append(during, WritesRunning())
		return Ran{Stdout: []byte(`{"id":"S-0001"}`)}, nil
	}
	m := writeMethods(run, time.Now, Host{})
	if WritesRunning() != 0 {
		t.Fatalf("before any write: %d", WritesRunning())
	}
	if _, e := m["item.move"](context.Background(), p, json.RawMessage(good["item.move"].params)); e != nil {
		t.Fatalf("item.move: %+v", e)
	}
	if len(during) != 1 || during[0] != 1 || WritesRunning() != 0 {
		t.Errorf("a write counts while it runs and not after: during %v, after %d", during, WritesRunning())
	}
	reads := map[string]spec{"x.read": {reads: true, build: func(channel.Project, json.RawMessage) ([]string, string, *channel.Error) {
		return []string{"show", "S-0001"}, "", nil
	}}}
	during = nil
	if _, e := methodsFrom(reads, run, time.Now, Host{})["x.read"](context.Background(), p, json.RawMessage(`{}`)); e != nil {
		t.Fatalf("a read: %+v", e)
	}
	if len(during) != 1 || during[0] != 0 {
		t.Errorf("a read is not a write: during %v", during)
	}
}

// S-0105: a setting kept for every project needs the settings action on for
// every project; one of this project's needs it here; either refusal says
// what the operator runs, and is journalled.
func TestSettingsNeedTheShellsConsent(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	here := Host{Enabled: func(a, root string) bool { return a == ActionSettings && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"ok":true}`)}}
	m := writeMethods(rec.run, time.Now, here)
	if _, e := m["settings.action"](context.Background(), p, json.RawMessage(good["settings.action"].params)); e != nil {
		t.Fatalf("a project's own setting, enabled here: %+v", e)
	}
	_, e := m["settings.check"](context.Background(), p, json.RawMessage(good["settings.check"].params))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable settings --all-projects") || e.Data.(map[string]any)["hostwide"] != true {
		t.Fatalf("a host-wide setting, enabled here only: %+v", e)
	}
	_, e = writeMethods(rec.run, time.Now, Host{})["settings.action"](context.Background(), p, json.RawMessage(`{"action":"agent","on":true,"request_id":"req-00000002"}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable settings") {
		t.Fatalf("not enabled: %+v", e)
	}
	if len(rec.runs) != 1 {
		t.Errorf("ran %d commands, want the one allowed", len(rec.runs))
	}
	if len(journal) != 2 || journal[0].Outcome != "done" || journal[0].Action != ActionSettings || journal[0].Detail != "flai serve enable push" || journal[1].Outcome != "disabled" {
		t.Errorf("journal: %+v", journal)
	}
}

// ADR-0261: the host's agent command, name, and harnesses are this
// project's unless the call says everywhere, so settings.agent and
// settings.harness need the settings action on here alone for this
// project's entry, and on for every project for the host-wide fallback.
func TestSettingsAgentAndHarnessAreThisProjectsUnlessEverywhere(t *testing.T) {
	p := withDocs(t)
	everywhere := false
	host := Host{Enabled: func(a, root string) bool {
		return a == ActionSettings && (root == p.Root || (everywhere && root == config.AllProjects))
	}}
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, host)
	call := func(method, params string) *channel.Error {
		_, e := m[method](context.Background(), p, json.RawMessage(params))
		return e
	}
	for i, c := range []struct{ method, params, want string }{
		{"settings.agent", `{"command":["claude","-p"]`, "serve agent set --json -- claude -p"},
		{"settings.harness", `{"name":"claude-code","program":"/opt/claude"`, "serve agent harness claude-code --program=/opt/claude --json"},
	} {
		n := len(rec.runs)
		if e := call(c.method, fmt.Sprintf(`%s,"request_id":"req-%08d"}`, c.params, 71+i)); e != nil {
			t.Fatalf("%s for this project, with settings on here only: %+v", c.method, e)
		}
		if len(rec.runs) != n+1 || strings.Join(rec.runs[n].Args, " ") != c.want {
			t.Errorf("%s ran %v, want %q", c.method, rec.runs[n:], c.want)
		}
		n = len(rec.runs)
		e := call(c.method, fmt.Sprintf(`%s,"everywhere":true,"request_id":"req-%08d"}`, c.params, 81+i))
		if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable settings --all-projects") {
			t.Errorf("%s for every project, with settings on here only: %+v", c.method, e)
		}
		if len(rec.runs) != n {
			t.Errorf("%s for every project ran %v while refused", c.method, rec.runs[n:])
		}
	}
	everywhere = true
	n := len(rec.runs)
	if e := call("settings.harness", `{"name":"claude-code","program":"/opt/claude","everywhere":true,"request_id":"req-00000091"}`); e != nil {
		t.Fatalf("settings.harness for every project, with settings on everywhere: %+v", e)
	}
	if got := strings.Join(rec.runs[n].Args, " "); got != "serve agent harness claude-code --all-projects --program=/opt/claude --json" {
		t.Errorf("ran %q", got)
	}
}

// S-0295, ADR-0096: settings.shared adds or removes one pattern through flai
// shared, under this project's settings action, and is journalled as the
// command it ran; flai's refusal of a pattern is a rule with flai's reason;
// with the action off nothing runs and the refusal says what enables it.
func TestSettingsSharedAddsAndRemovesThroughFlaiShared(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	on := true
	host := Host{Enabled: func(a, root string) bool { return on && a == ActionSettings && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{}
	m := writeMethods(rec.run, time.Now, host)["settings.shared"]
	call := func(params string, ran Ran) (any, *channel.Error) {
		rec.ran = ran
		return m(context.Background(), p, json.RawMessage(params))
	}

	res, e := call(`{"action":"add","pattern":"design/adrs","request_id":"req-00000041"}`, Ran{Stdout: []byte(`{"added":["design/adrs"],"shared":["design/adrs"]}`)})
	if e != nil || string(res.(Written).Data) != `{"added":["design/adrs"],"shared":["design/adrs"]}` {
		t.Fatalf("add answers flai's change: %+v %+v", res, e)
	}
	res, e = call(`{"action":"remove","pattern":"design/adrs","request_id":"req-00000042"}`, Ran{Stdout: []byte(`{"removed":["design/adrs"],"shared":[]}`)})
	if e != nil || string(res.(Written).Data) != `{"removed":["design/adrs"],"shared":[]}` {
		t.Fatalf("remove answers flai's change: %+v %+v", res, e)
	}
	why := `/p/system-flow.yaml: cannot add "design/adrs" to claims.shared: it is in the list already; nothing to add`
	_, e = call(`{"action":"add","pattern":"design/adrs","request_id":"req-00000043"}`, Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": why}}})
	if e == nil || e.Code != Rule || e.Message != why {
		t.Errorf("flai's refusal is a rule with its reason: %+v", e)
	}
	ran := []string{"shared add --autocommit --trailer=Co-Authored-By: flaiover <flaiover@localhost> --json -- design/adrs", "shared remove --autocommit --trailer=Co-Authored-By: flaiover <flaiover@localhost> --json -- design/adrs", "shared add --autocommit --trailer=Co-Authored-By: flaiover <flaiover@localhost> --json -- design/adrs"}
	if len(rec.runs) != len(ran) {
		t.Fatalf("ran %d commands, want %d", len(rec.runs), len(ran))
	}
	for i, want := range ran {
		if got := strings.Join(rec.runs[i].Args, " "); got != want || rec.runs[i].Dir != p.Root {
			t.Errorf("run %d: %q in %s, want %q in %s", i, got, rec.runs[i].Dir, want, p.Root)
		}
	}

	on = false
	_, e = call(`{"action":"add","pattern":"docs/users/*.md","request_id":"req-00000044"}`, Ran{Stdout: []byte(`{}`)})
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable settings") || len(rec.runs) != len(ran) {
		t.Errorf("with the settings action off nothing runs, and it says what enables it: %+v, ran %d", e, len(rec.runs))
	}

	want := []struct{ outcome, detail string }{
		{"done", "flai shared add --autocommit -- design/adrs"},
		{"done", "flai shared remove --autocommit -- design/adrs"},
		{"failed", why},
		{"disabled", ""},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i, w := range want {
		if got := journal[i]; got.Action != ActionSettings || got.Method != "settings.shared" || got.Outcome != w.outcome || got.Detail != w.detail {
			t.Errorf("entry %d: %+v, want %+v", i, got, w)
		}
	}
}

// S-0945, ADR-0369 § 1: settings.harness sets the provider a harness
// carries through flai serve agent harness's --api, --base-url, --key-env,
// --spend-key-env, and --model, on a project's harness, one it adds, and
// every project's alike, "" and {} clearing; what it refuses itself says
// why, never repeating a key pasted for a variable's name, and flai's
// refusal, such as a provider that is not whole, is a rule with flai's
// reason. settings.provider is gone.
func TestSettingsHarnessCarriesAProvider(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	host := Host{Enabled: func(a, _ string) bool { return a == ActionSettings }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{}
	methods := writeMethods(rec.run, time.Now, host)
	if _, ok := methods["settings.provider"]; ok {
		t.Error("settings.provider is retired (ADR-0369)")
	}
	m := methods["settings.harness"]
	call := func(params string, ran Ran) (any, *channel.Error) {
		rec.ran = ran
		return m(context.Background(), p, json.RawMessage(params))
	}
	for _, params := range []string{
		`{"name":"Claude Code (Default)","api":"anthropic-messages","base_url":"http://127.0.0.1:4000","key_env":"LITELLM_API_KEY","spend_key_env":"LITELLM_MASTER_KEY","models":{"sonnet":"anthropic/claude-sonnet-5","opus":"anthropic/claude-opus-5-5"},"request_id":"req-00000051"}`,
		`{"name":"LiteLLM","add":true,"type":"opencode","api":"openai-chat","base_url":"https://litellm.example.com","key_env":"LITELLM_API_KEY","request_id":"req-00000052"}`,
		`{"name":"LiteLLM","base_url":"","spend_key_env":"","models":{},"request_id":"req-00000053"}`,
		`{"name":"claude-code","key_env":"OTHER_KEY","everywhere":true,"request_id":"req-00000054"}`,
	} {
		if _, e := call(params, Ran{Stdout: []byte(`{}`)}); e != nil {
			t.Fatalf("%s: %+v", params, e)
		}
	}
	why := "agent.harnesses.LiteLLM has no base_url; set it with flai serve agent harness LiteLLM --base-url <base_url> (such as https://litellm.example.com)"
	_, e := call(`{"name":"LiteLLM","api":"openai-chat","request_id":"req-00000055"}`, Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": why}}})
	if e == nil || e.Code != Rule || e.Message != why {
		t.Errorf("flai's refusal is a rule with its reason: %+v", e)
	}
	ran := []string{
		"serve agent harness Claude Code (Default) --api=anthropic-messages --base-url=http://127.0.0.1:4000 --key-env=LITELLM_API_KEY --spend-key-env=LITELLM_MASTER_KEY --model=opus=anthropic/claude-opus-5-5 --model=sonnet=anthropic/claude-sonnet-5 --json",
		"serve agent harness LiteLLM --add --type=opencode --api=openai-chat --base-url=https://litellm.example.com --key-env=LITELLM_API_KEY --json",
		"serve agent harness LiteLLM --base-url= --spend-key-env= --model= --json",
		"serve agent harness claude-code --all-projects --key-env=OTHER_KEY --json",
		"serve agent harness LiteLLM --api=openai-chat --json",
	}
	if len(rec.runs) != len(ran) {
		t.Fatalf("ran %d commands, want %d", len(rec.runs), len(ran))
	}
	for i, want := range ran {
		if got := strings.Join(rec.runs[i].Args, " "); got != want {
			t.Errorf("run %d: %q, want %q", i, got, want)
		}
	}
	for _, c := range []struct{ params, want string }{
		{`{"name":"LiteLLM","api":"bedrock","request_id":"req-00000056"}`, `agent.harnesses.LiteLLM.api "bedrock" is not an API flai speaks`},
		{`{"name":"LiteLLM","key_env":"sk-never-shown","request_id":"req-00000057"}`, "agent.harnesses.LiteLLM.key_env is not the name of an environment variable"},
		{`{"name":"LiteLLM","reset":true,"base_url":"https://x.example.com","request_id":"req-00000058"}`, "reset clears the provider with the rest"},
		{`{"name":"LiteLLM","clone":"Copy","models":{"opus":"o"},"request_id":"req-00000059"}`, "clone takes no program, args, guard, deny_protected, or provider field"},
		{`{"name":"LiteLLM","request_id":"req-00000060"}`, "nothing to set: give program, args, guard, deny_protected, api, base_url, key_env, spend_key_env, models, or reset"},
	} {
		_, e := call(c.params, Ran{Stdout: []byte(`{}`)})
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, c.want) {
			t.Errorf("%s: %+v, want a refusal saying %q", c.params, e, c.want)
		}
		if e != nil && strings.Contains(e.Message, "sk-never-shown") {
			t.Errorf("a key pasted for key_env is in the refusal: %s", e.Message)
		}
	}
	if len(rec.runs) != len(ran) {
		t.Errorf("a refused call ran: %d commands", len(rec.runs))
	}
	if len(journal) < 5 || journal[0].Method != "settings.harness" || journal[0].Outcome != "done" ||
		journal[0].Detail != "flai "+strings.TrimSuffix(ran[0], " --json") || journal[4].Outcome != "failed" || journal[4].Detail != why {
		t.Errorf("journalled as the command it ran: %+v", journal)
	}
}

// S-0489, ADR-0193: settings.dashboard_hosts sets and clears the hosts the
// dashboard accepts through flai config set, host-wide, journalled as the
// command it ran; an entry that is not a host name is refused before flai
// runs, naming it, and flai's own refusal is a rule with flai's reason.
func TestSettingsDashboardHostsSetsThroughFlaiConfigSet(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	host := Host{Enabled: func(a, _ string) bool { return a == ActionSettings }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{}
	m := writeMethods(rec.run, time.Now, host)["settings.dashboard_hosts"]
	call := func(params string, ran Ran) (any, *channel.Error) {
		rec.ran = ran
		return m(context.Background(), p, json.RawMessage(params))
	}

	set := `{"path":"/home/me/.flai/config.json","key":"dashboard.allowed_hosts","value":"flow.example.com"}`
	res, e := call(`{"hosts":"flow.example.com","request_id":"req-00000091"}`, Ran{Stdout: []byte(set)})
	if e != nil || string(res.(Written).Data) != set {
		t.Fatalf("a host saved answers flai's change: %+v %+v", res, e)
	}
	if _, e := call(`{"hosts":" ","request_id":"req-00000092"}`, Ran{Stdout: []byte(`{}`)}); e != nil {
		t.Fatalf("an empty list clears it: %+v", e)
	}
	why := "dashboard.allowed_hosts: the configuration cannot be read"
	_, e = call(`{"hosts":"flow.example.com","request_id":"req-00000093"}`, Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": why}}})
	if e == nil || e.Code != Rule || e.Message != why {
		t.Errorf("flai's refusal is a rule with its reason: %+v", e)
	}
	ran := []string{
		"config set --json -- dashboard.allowed_hosts flow.example.com",
		"config set --json -- dashboard.allowed_hosts ",
		"config set --json -- dashboard.allowed_hosts flow.example.com",
	}
	if len(rec.runs) != len(ran) {
		t.Fatalf("ran %d commands, want %d", len(rec.runs), len(ran))
	}
	for i, want := range ran {
		if got := strings.Join(rec.runs[i].Args, " "); got != want || rec.runs[i].Dir != p.Root {
			t.Errorf("run %d: %q in %s, want %q in %s", i, got, rec.runs[i].Dir, want, p.Root)
		}
	}

	for i, c := range []struct{ params, want string }{
		{`{"hosts":"flow.example.com, https://board.example.net"`, `"https://board.example.net" is not a host name`},
		{`{"hosts":"flow.example.com:0"`, `"flow.example.com:0" has a port that is not a number from 1 to 65535`},
		{`{"hosts":"flow.example.com\nboard.example.net"`, "hosts holds a line break or NUL"},
		{`{"hostnames":"flow.example.com"`, "give hosts"},
	} {
		_, e := call(fmt.Sprintf(`%s,"request_id":"req-%08d"}`, c.params, 94+i), Ran{Stdout: []byte(`{}`)})
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, c.want) {
			t.Errorf("%s: %+v, want a refusal saying %q", c.params, e, c.want)
		}
		if e != nil && strings.Contains(c.params, "https") && strings.Contains(e.Message, `"flow.example.com"`) {
			t.Errorf("the refusal names an entry that is a host name: %s", e.Message)
		}
	}
	if len(rec.runs) != len(ran) {
		t.Errorf("a refused call ran: %d commands", len(rec.runs)-len(ran))
	}

	want := []struct{ outcome, detail string }{
		{"done", "flai config set -- dashboard.allowed_hosts flow.example.com"},
		{"done", "flai config set -- dashboard.allowed_hosts "},
		{"failed", why},
	}
	if len(journal) < len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i, w := range want {
		if got := journal[i]; got.Action != ActionSettings || got.Method != "settings.dashboard_hosts" || got.Outcome != w.outcome || got.Detail != w.detail {
			t.Errorf("entry %d: %+v, want %+v", i, got, w)
		}
	}

	n := len(rec.runs)
	_, e = writeMethods(rec.run, time.Now, Host{Enabled: func(a, root string) bool { return a == ActionSettings && root == p.Root }})["settings.dashboard_hosts"](context.Background(), p, json.RawMessage(`{"hosts":"flow.example.com","request_id":"req-00000099"}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable settings --all-projects") || len(rec.runs) != n {
		t.Errorf("host-wide: enabled for this project only, it is refused and nothing runs: %+v, ran %d", e, len(rec.runs)-n)
	}
}

// S-0355, ADR-0131: settings.harness sets and clears a harness's guard and
// deny_protected through flai serve agent harness, the command's among them,
// each absent field left alone; the command's program and arguments, and a
// guard other than none or "", are refused before anything runs.
func TestSettingsHarnessSetsGuardAndDenyProtected(t *testing.T) {
	p := withDocs(t)
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, Host{Enabled: func(a, _ string) bool { return a == ActionSettings }})["settings.harness"]
	call := func(params string) *channel.Error {
		_, e := m(context.Background(), p, json.RawMessage(params))
		return e
	}
	for i, c := range []struct{ params, want string }{
		{`{"name":"command","guard":"none","deny_protected":true`, "serve agent harness command --guard=none --deny-protected=true --json"},
		{`{"name":"command","guard":""`, "serve agent harness command --guard= --json"},
		{`{"name":"command","deny_protected":false,"args":null`, "serve agent harness command --deny-protected=false --json"},
		{`{"name":"command","reset":true`, "serve agent harness command --reset --json"},
		{`{"name":"claude-code","program":"/opt/claude","deny_protected":false`, "serve agent harness claude-code --program=/opt/claude --deny-protected=false --json"},
	} {
		n := len(rec.runs)
		if e := call(fmt.Sprintf(`%s,"request_id":"req-%08d"}`, c.params, 61+i)); e != nil {
			t.Errorf("%s: %+v", c.params, e)
			continue
		}
		if len(rec.runs) != n+1 {
			t.Errorf("%s ran nothing", c.params)
			continue
		}
		if got := strings.Join(rec.runs[n].Args, " "); got != c.want {
			t.Errorf("%s ran %q, want %q", c.params, got, c.want)
		}
	}
	n := len(rec.runs)
	for i, c := range []struct{ params, want string }{
		{`{"name":"claude-code","guard":"off"`, `guard "off" is not taken: give "none"`},
		{`{"name":"command","program":"x","guard":"none"`, "the command's program and arguments are set with settings.agent"},
		{`{"name":"command","args":[],"deny_protected":true`, "the command's program and arguments are set with settings.agent"},
		{`{"name":"command"`, "nothing to set: give program, args, guard, deny_protected, api, base_url, key_env, spend_key_env, models, or reset"},
	} {
		e := call(fmt.Sprintf(`%s,"request_id":"req-%08d"}`, c.params, 71+i))
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, c.want) {
			t.Errorf("%s: %+v, want a refusal saying %q", c.params, e, c.want)
		}
	}
	if len(rec.runs) != n {
		t.Errorf("a refused call ran: %d commands", len(rec.runs)-n)
	}
}

// S-0295, ADR-0096: settings.shared_check answers what flai shared check
// --json answers, for paths, a story, or both; it is a read, so it needs
// neither a host action nor a request ID, and is not journalled.
func TestSettingsSharedCheckAsksFlaiSharedCheck(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	answer := `[{"entry":"docs/users/flai.md","path":"docs/users/flai.md","shared":true,"pattern":"docs/users/*.md"},{"entry":"flai/cmd","path":"flai/cmd","shared":false},` +
		`{"entry":"design/adrs","path":"design/adrs","shared":true,"pattern":"design/adrs","story":"S-0001"}]`
	rec := &recorder{ran: Ran{Stdout: []byte(answer)}}
	m := writeMethods(rec.run, time.Now, Host{Record: func(e Entry) { journal = append(journal, e) }})["settings.shared_check"]
	for _, c := range []struct{ params, args string }{
		{`{"paths":["docs/users/flai.md","flai/cmd"],"story":"S-0001"}`, "shared check --json -- docs/users/flai.md flai/cmd S-0001"},
		{`{"paths":["docs/users/flai.md"]}`, "shared check --json -- docs/users/flai.md"},
		{`{"story":"S-0001"}`, "shared check --json -- S-0001"},
	} {
		rec.runs = nil
		res, e := m(context.Background(), p, json.RawMessage(c.params))
		if e != nil || len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != c.args || string(res.(Written).Data) != answer {
			t.Errorf("%s: ran %+v, answered %+v %+v; want %q", c.params, rec.runs, res, e, c.args)
		}
	}
	if len(journal) != 0 {
		t.Errorf("a check is journalled: %+v", journal)
	}
	if sp := specs()["settings.shared_check"]; !sp.reads || sp.action != "" {
		t.Errorf("settings.shared_check is a read under no host action: %+v", sp)
	}
}

// S-0229: settings.manifest saves the strategic agents' settings through
// flai manifest set, under this project's settings action, journalled as the
// command it ran. A key outside the catalog is refused before anything runs,
// and flai's refusal of a value is Refused; either carries each field and
// reason in Data. With the action off nothing runs and the refusal says what
// enables it.
func TestSettingsManifestSavesThroughFlaiManifestSet(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	on := true
	host := Host{Enabled: func(a, root string) bool { return on && a == ActionSettings && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{}
	m := writeMethods(rec.run, time.Now, host)["settings.manifest"]
	call := func(params string, ran Ran) (any, *channel.Error) {
		rec.ran = ran
		return m(context.Background(), p, json.RawMessage(params))
	}
	refusedData := func(e *channel.Error) string {
		data, _ := json.Marshal(e.Data)
		return string(data)
	}

	answer := `{"set":[{"key":"orchestration.policy","value":"wsjf"}],"unset":[],"commit":"abc1234"}`
	res, e := call(`{"set":{"orchestration.policy":"wsjf"},"request_id":"req-00000081"}`, Ran{Stdout: []byte(answer)})
	if e != nil || string(res.(Written).Data) != answer {
		t.Fatalf("a save answers flai's change: %+v %+v", res, e)
	}

	why := `-1 is not an amount of zero or more`
	_, e = call(`{"set":{"orchestration.release.value":-1},"request_id":"req-00000082"}`, Ran{Exit: 1,
		Stdout: []byte(`{"refused":[{"field":"orchestration.release.value","reason":"` + why + `"}]}`),
		Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": "rule: orchestration.release.value: " + why}}})
	if e == nil || e.Code != Refused || refusedData(e) != `{"refused":[{"field":"orchestration.release.value","reason":"`+why+`"}]}` || !strings.Contains(e.Message, why) {
		t.Errorf("flai's refusal reaches the caller with the field and the reason: %+v", e)
	}

	_, e = call(`{"set":{"orchestration.policy":"wsjf","planning.currency":"EUR"},"unset":["orchestration.permissions.self_destruct"],"request_id":"req-00000083"}`, Ran{Stdout: []byte(`{}`)})
	if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "planning.currency: is not a setting") ||
		!strings.Contains(refusedData(e), `{"field":"orchestration.permissions.self_destruct","reason":"is not a setting the dashboard writes`) ||
		!strings.Contains(refusedData(e), `{"field":"planning.currency","reason":"is not a setting the dashboard writes`) {
		t.Errorf("keys outside the catalog are refused, each with its field and reason: %+v", e)
	}

	on = false
	_, e = call(`{"set":{"orchestration.policy":"cod"},"request_id":"req-00000084"}`, Ran{Stdout: []byte(`{}`)})
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable settings") || e.Data.(map[string]any)["enable"] != "flai serve enable settings" {
		t.Errorf("with the settings action off it is read-only, and says what enables it: %+v", e)
	}

	ran := []string{
		"manifest set --autocommit --trailer=" + Trailer + " --json -- orchestration.policy=wsjf",
		"manifest set --autocommit --trailer=" + Trailer + " --json -- orchestration.release.value=-1",
	}
	if len(rec.runs) != len(ran) {
		t.Fatalf("ran %d commands, want %d: %+v", len(rec.runs), len(ran), rec.runs)
	}
	for i, want := range ran {
		if got := strings.Join(rec.runs[i].Args, " "); got != want || rec.runs[i].Dir != p.Root {
			t.Errorf("run %d: %q in %s, want %q in %s", i, got, rec.runs[i].Dir, want, p.Root)
		}
	}
	want := []struct{ outcome, detail string }{
		{"done", "flai manifest set --autocommit -- orchestration.policy=wsjf"},
		{"failed", "orchestration.release.value: " + why},
		{"disabled", ""},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i, w := range want {
		if got := journal[i]; got.Action != ActionSettings || got.Method != "settings.manifest" || got.Outcome != w.outcome || got.Detail != w.detail {
			t.Errorf("entry %d: %+v, want %+v", i, got, w)
		}
	}
}

// I-0586, ADR-0417 § 2, end to end with a real flai built from this tree: the
// dashboard's saves of the default agent and of the planner's with an option
// claude-code refuses are refused, each reason beginning with the key it is
// about, by which the Agents page shows it beside the options; the manifest
// and the branch are as they were.
func TestAnAgentSaveItsHarnessRefusesReachesTheCallerWithItsKeyFirst(t *testing.T) {
	if testing.Short() {
		t.Skip("builds flai and runs it on a project in git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	exe := filepath.Join(t.TempDir(), "flai")
	if out, err := exec.Command("go", "build", "-o", exe, "github.com/bytepunx/system-flow/flai").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	p := designProject(t)
	if err := config.Save(os.Getenv(config.EnvVar), config.Default()); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(p.Root, "system-flow.yaml")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	head := gitIn(t, p.Root, "rev-parse", "HEAD")
	host := Host{Enabled: func(a, _ string) bool { return a == ActionSettings }, Record: func(Entry) {}}
	methods := writeMethods(func(ctx context.Context, r Run) (Ran, error) { return runFlai(ctx, exe, r) }, time.Now, host)
	agent := `{"harness":"claude-code","model":"claude-opus-5-5","config":{"effort":"high"},"roles":{"explore":{"model":"claude-haiku-5-5","config":{"effort":"medium"}}}}`
	says := "role explore config effort: claude-code takes no config for role explore; it takes a model"

	_, e := methods["settings.default_agent"](context.Background(), p, json.RawMessage(`{"agent":`+agent+`,`+rid+`}`))
	if e == nil || e.Code != Rule || !strings.HasPrefix(e.Message, "agent "+says) {
		t.Errorf("settings.default_agent: %+v, want a rule beginning %q", e, "agent "+says)
	}
	_, e = methods["settings.manifest"](context.Background(), p, json.RawMessage(`{"set":{"planning.agent":`+agent+`},"request_id":"req-00000002"}`))
	if e == nil || e.Code != Refused {
		t.Fatalf("settings.manifest: %+v, want it refused", e)
	}
	data, err := json.Marshal(e.Data)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Refused []struct{ Field, Reason string } `json:"refused"`
	}
	if json.Unmarshal(data, &got) != nil || len(got.Refused) != 1 || got.Refused[0].Field != "planning.agent" || !strings.HasPrefix(got.Refused[0].Reason, "planning.agent "+says) {
		t.Errorf("settings.manifest: %s, want planning.agent and a reason beginning %q", data, "planning.agent "+says)
	}

	if after, err := os.ReadFile(file); err != nil || string(after) != string(before) {
		t.Errorf("a refused save wrote the manifest (%v):\n%s", err, after)
	}
	if now := gitIn(t, p.Root, "rev-parse", "HEAD"); now != head {
		t.Errorf("a refused save committed: %s, was %s", now, head)
	}
}

// I-0586: flai's refusal of the default agent, a rule on its error stream,
// reaches the caller as a rule in its words, the key first.
func TestSettingsDefaultAgentPassesOnFlaisRefusalOfAnOption(t *testing.T) {
	p := withDocs(t)
	why := "agent role explore config effort: claude-code takes no config for role explore; it takes a model (leave it out, or remove it with --role-config explore.effort=)"
	rec := &recorder{ran: Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": "rule: " + why}}}}
	host := Host{Enabled: func(a, _ string) bool { return a == ActionSettings }, Record: func(Entry) {}}
	_, e := writeMethods(rec.run, time.Now, host)["settings.default_agent"](context.Background(), p, json.RawMessage(`{"agent":{"harness":"claude-code","roles":{"explore":{"config":{"effort":"medium"}}}},`+rid+`}`))
	if e == nil || e.Code != Rule || e.Message != why {
		t.Errorf("got %+v, want a rule saying %q", e, why)
	}
	if len(rec.runs) != 1 || !slices.Contains(rec.runs[0].Args, "--role-config=explore.effort=medium") {
		t.Errorf("ran %+v", rec.runs)
	}
}

// S-0918 (I-0440), ADR-0372 § 1: the dashboard's save of an analysis.agent
// whose harness breaks the name rule is refused before flai manifest set
// runs, with the field and the reason in Data, so nothing writes the
// manifest.
func TestSettingsManifestRefusesAnAgentHarnessThatIsNotAName(t *testing.T) {
	p := withDocs(t)
	rec := &recorder{}
	host := Host{Enabled: func(a, root string) bool { return a == ActionSettings && root == p.Root }, Record: func(Entry) {}}
	m := writeMethods(rec.run, time.Now, host)["settings.manifest"]
	res, e := m(context.Background(), p, json.RawMessage(`{"set":{"analysis.agent":{"harness":"-meclod"}},`+rid+`}`))
	if e == nil || e.Code != channel.CodeInvalidParams {
		t.Fatalf("want the save refused, got %+v %+v", res, e)
	}
	data, _ := json.Marshal(e.Data)
	var got struct {
		Refused []struct{ Field, Reason string } `json:"refused"`
	}
	says := `harness "-meclod" starts with "-", which reads as a flag`
	if json.Unmarshal(data, &got) != nil || len(got.Refused) != 1 || got.Refused[0].Field != "analysis.agent" || !strings.Contains(got.Refused[0].Reason, says) {
		t.Errorf("the refusal carries the field and the reason %q: %s", says, data)
	}
	if !strings.Contains(e.Message, says) {
		t.Errorf("the message says why: %q", e.Message)
	}
	if len(rec.runs) != 0 {
		t.Errorf("flai ran, so the manifest could be written: %+v", rec.runs)
	}
}

// S-0491: settings.subproject adds, changes, and removes a sub-project
// through flai subproject, under this project's settings action, committed
// with the dashboard's trailer and journalled as the command it ran; an empty
// tags removes a set entry's tags. A call missing its name or with an op flai
// subproject lacks is refused before anything runs, and flai's refusal is
// Refused; either carries each field and reason in Data. With the action off
// nothing runs and the refusal says what enables it.
func TestSettingsSubprojectEditsThroughFlaiSubproject(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	on := true
	host := Host{Enabled: func(a, root string) bool { return on && a == ActionSettings && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{}
	m := writeMethods(rec.run, time.Now, host)["settings.subproject"]
	call := func(params string, ran Ran) (any, *channel.Error) {
		rec.ran = ran
		return m(context.Background(), p, json.RawMessage(params))
	}
	refusedData := func(e *channel.Error) string {
		data, _ := json.Marshal(e.Data)
		return string(data)
	}

	answer := `{"action":"add","project":{"name":"web","path":"web","kind":"sveltekit","tags":[]},"created":"web","written":["system-flow.yaml","web/README.md"],"commit":"abc1234"}`
	res, e := call(`{"op":"add","name":"web","kind":"sveltekit","request_id":"req-00000091"}`, Ran{Stdout: []byte(answer)})
	if e != nil || string(res.(Written).Data) != answer {
		t.Fatalf("an add answers flai's change: %+v %+v", res, e)
	}
	res, e = call(`{"op":"set","name":"web","new_name":"site","tags":[],"request_id":"req-00000092"}`, Ran{Stdout: []byte(`{"action":"set"}`)})
	if e != nil || string(res.(Written).Data) != `{"action":"set"}` {
		t.Fatalf("a set answers flai's change: %+v %+v", res, e)
	}
	if _, e = call(`{"op":"remove","name":"site","request_id":"req-00000093"}`, Ran{Stdout: []byte(`{"action":"remove"}`)}); e != nil {
		t.Fatalf("a remove answers flai's change: %+v", e)
	}

	why := `is the repository root; give the sub-project's folder, such as web`
	_, e = call(`{"op":"add","name":"web","path":".","kind":"go","request_id":"req-00000094"}`, Ran{Exit: 1,
		Stdout: []byte(`{"refused":[{"field":"projects[0].path","reason":"` + why + `"}]}`),
		Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": "rule: projects[0].path: " + why}}})
	if e == nil || e.Code != Refused || refusedData(e) != `{"refused":[{"field":"projects[0].path","reason":"`+why+`"}]}` || !strings.Contains(e.Message, why) {
		t.Errorf("flai's refusal reaches the caller with the field and the reason: %+v", e)
	}

	_, e = call(`{"op":"rename","kind":"go","request_id":"req-00000095"}`, Ran{Stdout: []byte(`{}`)})
	if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, `op: is add, set, or remove, not "rename"`) ||
		!strings.Contains(refusedData(e), `{"field":"name","reason":"is missing`) || !strings.Contains(refusedData(e), `{"field":"op","reason":"is add, set, or remove`) {
		t.Errorf("a missing name and an unknown op are refused, each with its field and reason: %+v", e)
	}
	_, e = call(`{"op":"add","name":"web","request_id":"req-00000096"}`, Ran{Stdout: []byte(`{}`)})
	if e == nil || e.Code != channel.CodeInvalidParams || refusedData(e) != `{"refused":[{"field":"kind","reason":"is missing; give what the sub-project is, such as go, node, python, rust, sveltekit, svelte, or template"}]}` {
		t.Errorf("an add without a kind is refused, naming kind: %+v", e)
	}

	on = false
	_, e = call(`{"op":"remove","name":"web","request_id":"req-00000097"}`, Ran{Stdout: []byte(`{}`)})
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable settings") || e.Data.(map[string]any)["enable"] != "flai serve enable settings" {
		t.Errorf("with the settings action off it is read-only, and says what enables it: %+v", e)
	}

	ran := []string{
		"subproject add --kind=sveltekit --autocommit --trailer=" + Trailer + " --json -- web",
		"subproject set --name=site --tags= --autocommit --trailer=" + Trailer + " --json -- web",
		"subproject remove --autocommit --trailer=" + Trailer + " --json -- site",
		"subproject add --path=. --kind=go --autocommit --trailer=" + Trailer + " --json -- web",
	}
	if len(rec.runs) != len(ran) {
		t.Fatalf("ran %d commands, want %d: %+v", len(rec.runs), len(ran), rec.runs)
	}
	for i, want := range ran {
		if got := strings.Join(rec.runs[i].Args, " "); got != want || rec.runs[i].Dir != p.Root {
			t.Errorf("run %d: %q in %s, want %q in %s", i, got, rec.runs[i].Dir, want, p.Root)
		}
	}
	want := []struct{ outcome, detail string }{
		{"done", "flai subproject add --kind=sveltekit --autocommit -- web"},
		{"done", "flai subproject set --name=site --tags= --autocommit -- web"},
		{"done", "flai subproject remove --autocommit -- site"},
		{"failed", "projects[0].path: " + why},
		{"disabled", ""},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i, w := range want {
		if got := journal[i]; got.Action != ActionSettings || got.Method != "settings.subproject" || got.Outcome != w.outcome || got.Detail != w.detail {
			t.Errorf("entry %d: %+v, want %+v", i, got, w)
		}
	}
}

// S-0122: serving or removing a project asks the settings action of that
// project, not of the one the request arrives through, and the journal names
// the project served or removed.
func TestServingAProjectNeedsItsOwnConsent(t *testing.T) {
	p := withDocs(t)
	const blog = "/home/me/git/blog"
	var journal []Entry
	host := Host{Enabled: func(a, root string) bool { return a == ActionSettings && root == blog }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"removed":{"key":"blog"}}`)}}
	m := writeMethods(rec.run, time.Now, host)
	if _, e := m["settings.unserve"](context.Background(), p, json.RawMessage(`{"root":"`+blog+`","key":"blog",`+rid+`}`)); e != nil {
		t.Fatalf("enabled for the project removed, not for the one asking: %+v", e)
	}
	_, e := m["settings.serve"](context.Background(), p, json.RawMessage(`{"root":"/home/me/git/notes","key":"notes","request_id":"req-00000002"}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "not enabled for /home/me/git/notes") || !strings.Contains(e.Message, "flai serve enable settings") {
		t.Fatalf("enabled for the project asking only: %+v", e)
	}
	if len(rec.runs) != 1 || rec.runs[0].Dir != p.Root || strings.Join(rec.runs[0].Args, " ") != "serve project remove --json -- "+blog {
		t.Errorf("runs: %+v", rec.runs)
	}
	if len(journal) != 2 {
		t.Fatalf("journal: %+v", journal)
	}
	if j := journal[0]; j.Outcome != "done" || j.Action != ActionSettings || j.Project != "blog" || j.Root != blog || j.Detail != "flai serve project remove -- "+blog {
		t.Errorf("removed: %+v", j)
	}
	if j := journal[1]; j.Outcome != "disabled" || j.Project != "notes" || j.Root != "/home/me/git/notes" {
		t.Errorf("refused: %+v", j)
	}
}

// S-0105: the settings page reads what the host keeps, and whether it may
// change it here and everywhere, and never a token.
func TestSettingsGetSaysWhatMayChange(t *testing.T) {
	p := withDocs(t)
	host := Host{Enabled: func(a, root string) bool { return a == ActionSettings && root == p.Root },
		Settings: func(_ context.Context, root string) any { return map[string]any{"root": root} }}
	res, e := MethodsFor("test", nil, host)["settings.get"](context.Background(), p, json.RawMessage(`{}`))
	if e != nil {
		t.Fatal(e)
	}
	got := res.(map[string]any)
	if got["here"] != true || got["everywhere"] != false || got["enable_everywhere"] != "flai serve enable settings --all-projects" || got["host"].(map[string]any)["root"] != p.Root {
		t.Errorf("settings.get: %+v", got)
	}
}

// S-0079: the dashboard is told what flai serve did about starting an agent,
// and can do nothing about it.
func TestAgentStatusIsReadOnly(t *testing.T) {
	p := withDocs(t)
	state := map[string]any{"command": "claude", "waiting": "an agent is attending"}
	var asked []bool // finished, as each call gave it (S-0611)
	host := Host{
		Enabled: func(action, root string) bool { return action == ActionAgent && root == p.Root },
		Agent: func(_ context.Context, _ string, finished bool) any {
			asked = append(asked, finished)
			return state
		},
	}
	res, e := MethodsFor("test", nil, host)["agent.status"](context.Background(), p, json.RawMessage(`{}`))
	if e != nil {
		t.Fatal(e)
	}
	got, _ := json.Marshal(res)
	if string(got) != `{"enabled":true,"state":{"command":"claude","waiting":"an agent is attending"}}` {
		t.Errorf("status: %s", got)
	}
	if _, e := MethodsFor("test", nil, host)["agent.status"](context.Background(), p, json.RawMessage(`{"finished":true}`)); e != nil {
		t.Fatal(e)
	}
	if !slices.Equal(asked, []bool{false, true}) {
		t.Errorf("finished reached the host as %v, want false without it and true with it", asked)
	}
	if _, e := MethodsFor("test", nil, host)["agent.status"](context.Background(), p, json.RawMessage(`{"finished":"yes"}`)); e == nil || e.Code != channel.CodeInvalidParams {
		t.Errorf("finished that is not a boolean: %+v, want it refused", e)
	}
	res, _ = Methods("test", nil)["agent.status"](context.Background(), p, json.RawMessage(`{}`))
	if got, _ := json.Marshal(res); string(got) != `{"enabled":false}` {
		t.Errorf("on a host nobody touched: %s", got)
	}
	// Nothing the dashboard asks for configures an agent; the three that
	// start one, a ready story's now (S-0115), a new one for a story whose
	// agent dropped or failed (S-0116), and one to commit what a story in
	// review left uncommitted (S-0140), and the one that stops a story's
	// agent (S-0170), need the agent action.
	starts := map[string]bool{"agent.restart": true, "agent.start": true, "agent.commit": true, "agent.stop": true}
	for name := range Methods("test", nil) {
		if strings.HasPrefix(name, "agent.") && name != "agent.status" && name != "agent.stream" && !starts[name] {
			t.Errorf("%s: nothing the dashboard can ask for configures an agent", name)
		}
	}
	for name := range starts {
		if sp := specs()[name]; sp.action != ActionAgent {
			t.Errorf("%s is gated by %q, not the agent action", name, sp.action)
		}
	}
}

// S-0208: plan.run starts the planner for an epic or a story only while the
// operator has enabled the plan action for the project, says what enables it
// when not, and journals both, the start as what it started.
func TestPlanRunNeedsThePlanAction(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	on := false
	host := Host{Enabled: func(action, root string) bool { return on && action == ActionPlan && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"item":"E-0001","agent":"planner-E-0001","harness":"command","command":"plan-it","pid":42,"log":"/l","session":"s","started":"2026-10-03T10:00:00Z"}`)}}
	m := writeMethods(rec.run, time.Now, host)
	_, e := m["plan.run"](context.Background(), p, json.RawMessage(`{"id":"E-0001","request_id":"req-00000001"}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, `the host action "plan" is not enabled`) || !strings.Contains(e.Message, "flai serve enable plan") {
		t.Fatalf("off: %+v", e)
	}
	if len(rec.runs) != 0 {
		t.Fatalf("a refused plan ran %+v", rec.runs)
	}
	on = true
	if _, e := m["plan.run"](context.Background(), p, json.RawMessage(`{"id":"E-0001","request_id":"req-00000002"}`)); e != nil {
		t.Fatalf("on: %+v", e)
	}
	if len(rec.runs) != 1 || rec.runs[0].Dir != p.Root || strings.Join(rec.runs[0].Args, " ") != "plan E-0001 --json" {
		t.Errorf("runs: %+v", rec.runs)
	}
	if len(journal) != 2 || journal[0].Outcome != "disabled" || journal[0].Action != ActionPlan || journal[0].Method != "plan.run" {
		t.Fatalf("journal: %+v", journal)
	}
	if j := journal[1]; j.Outcome != "done" || j.Action != ActionPlan || j.Detail != "started plan-it to plan E-0001 as planner-E-0001 (pid 42)" {
		t.Errorf("started: %+v", j)
	}
	if !DashboardSees(ActionPlan) {
		t.Error("the dashboard is not told of the plan action, so it cannot offer Plan")
	}
}

// S-0223: analyze.run starts the analyzer, with a focus or none, only while
// the operator has enabled the analyze action for the project, says what
// enables it when not, refuses a focus the analyzer does not take before flai
// runs, and journals the start as what it started.
func TestAnalyzeRunNeedsTheAnalyzeAction(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	on := false
	host := Host{Enabled: func(action, root string) bool { return on && action == ActionAnalyze && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"focus":"all","agent":"analyzer","harness":"command","command":"analyze-it","pid":42,"log":"/l","session":"s","started":"2026-10-06T10:00:00Z","trigger":"asked"}`)}}
	m := writeMethods(rec.run, time.Now, host)
	_, e := m["analyze.run"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000001"}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, `the host action "analyze" is not enabled`) || !strings.Contains(e.Message, "flai serve enable analyze") {
		t.Fatalf("off: %+v", e)
	}
	on = true
	if _, e := m["analyze.run"](context.Background(), p, json.RawMessage(`{"focus":"velocity","request_id":"req-00000002"}`)); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, `the analyzer takes the focus bottlenecks, intent, risk, or none for all of them, and "velocity" is none of them`) {
		t.Fatalf("a bad focus: %+v", e)
	}
	if len(rec.runs) != 0 {
		t.Fatalf("a refused analysis ran %+v", rec.runs)
	}
	if _, e := m["analyze.run"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000003"}`)); e != nil {
		t.Fatalf("on: %+v", e)
	}
	if _, e := m["analyze.run"](context.Background(), p, json.RawMessage(`{"focus":"intent","request_id":"req-00000004"}`)); e != nil {
		t.Fatalf("on, with a focus: %+v", e)
	}
	if len(rec.runs) != 2 || rec.runs[0].Dir != p.Root || strings.Join(rec.runs[0].Args, " ") != "analyze --json" || strings.Join(rec.runs[1].Args, " ") != "analyze --focus=intent --json" {
		t.Errorf("runs: %+v", rec.runs)
	}
	if len(journal) != 3 || journal[0].Outcome != "disabled" || journal[0].Action != ActionAnalyze || journal[0].Method != "analyze.run" {
		t.Fatalf("journal: %+v", journal)
	}
	if j := journal[1]; j.Outcome != "done" || j.Action != ActionAnalyze || j.Detail != "started analyze-it to analyze, focus all, as analyzer (pid 42)" {
		t.Errorf("started: %+v", j)
	}
	if !DashboardSees(ActionAnalyze) {
		t.Error("the dashboard is not told of the analyze action, so it cannot offer Analyze")
	}
	if on, ok := enabledActions(Host{}, p.Root)[ActionAnalyze]; !ok || on {
		t.Errorf("project.info names analyze, off by default: %v %v", on, ok)
	}
}

// S-0431: curate.run starts the curator, from a since or from its last run,
// only while the operator has enabled the curate action for the project,
// says what enables it when not, refuses a since in neither form before flai
// runs, and journals the start as what it started.
func TestCurateRunNeedsTheCurateAction(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	on := false
	host := Host{Enabled: func(action, root string) bool { return on && action == ActionCurate && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"since":"","agent":"curator","harness":"command","command":"curate-it","pid":42,"log":"/l","session":"s","started":"2026-10-23T10:00:00Z","trigger":"asked"}`)}}
	m := writeMethods(rec.run, time.Now, host)
	_, e := m["curate.run"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000001"}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, `the host action "curate" is not enabled`) || !strings.Contains(e.Message, "flai serve enable curate") {
		t.Fatalf("off: %+v", e)
	}
	on = true
	if _, e := m["curate.run"](context.Background(), p, json.RawMessage(`{"since":"last week","request_id":"req-00000002"}`)); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, `the curator takes a since as a YYYY-MM-DD day in UTC or an RFC 3339 time, such as 2026-10-01 or 2026-10-01T09:00:00Z, and "last week" is neither`) {
		t.Fatalf("a bad since: %+v", e)
	}
	if len(rec.runs) != 0 {
		t.Fatalf("a refused curation ran %+v", rec.runs)
	}
	if _, e := m["curate.run"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000003"}`)); e != nil {
		t.Fatalf("on: %+v", e)
	}
	if _, e := m["curate.run"](context.Background(), p, json.RawMessage(`{"since":"2026-10-01T09:00:00Z","request_id":"req-00000004"}`)); e != nil {
		t.Fatalf("on, with a since: %+v", e)
	}
	if len(rec.runs) != 2 || rec.runs[0].Dir != p.Root || strings.Join(rec.runs[0].Args, " ") != "curate --json" || strings.Join(rec.runs[1].Args, " ") != "curate --since=2026-10-01T09:00:00Z --json" {
		t.Errorf("runs: %+v", rec.runs)
	}
	if len(journal) != 3 || journal[0].Outcome != "disabled" || journal[0].Action != ActionCurate || journal[0].Method != "curate.run" {
		t.Fatalf("journal: %+v", journal)
	}
	if j := journal[1]; j.Outcome != "done" || j.Action != ActionCurate || j.Detail != "started curate-it to curate, everything, its first run, as curator (pid 42)" {
		t.Errorf("started: %+v", j)
	}
	if !DashboardSees(ActionCurate) {
		t.Error("the dashboard is not told of the curate action, so it cannot offer to curate")
	}
	if on, ok := enabledActions(Host{}, p.Root)[ActionCurate]; !ok || on {
		t.Errorf("project.info names curate, off by default: %v %v", on, ok)
	}
}

// S-0422: formula is a host action the dashboard sees, so that the settings
// page turns it on and off, off by default; flai serve acts on it from the
// formulas' schedules, so no method asks for it: formula.list and
// formula.run, the operator's own run from the dashboard (S-0984, TH-1518),
// are under no host action, as item.new is, and answer with every action off.
func TestTheFormulaActionIsSeenAndOffByDefault(t *testing.T) {
	p := withDocs(t)
	if !DashboardSees(ActionFormula) || !strings.Contains(Actions[ActionFormula], "flai formula run <name> --ready --autocommit") {
		t.Errorf("the dashboard is not told what the formula action does: %q", Actions[ActionFormula])
	}
	if on, ok := enabledActions(Host{}, p.Root)[ActionFormula]; !ok || on {
		t.Errorf("project.info names formula, off by default: %v %v", on, ok)
	}
	writes := specs()
	maps.Copy(writes, formulaSpecs())
	for name, sp := range writes {
		if sp.action == ActionFormula || sp.uses == ActionFormula || sp.record == ActionFormula {
			t.Errorf("%s asks for the formula action, which stays the formulas' schedules' alone", name)
		}
	}
	var asked []string
	host := Host{Enabled: func(action, _ string) bool { asked = append(asked, action); return false }}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"story":"S-0001"}`)}}
	table := MethodsFor("test", nil, host)
	maps.Copy(table, writeMethods(rec.run, time.Now, host))
	for name, params := range map[string]string{"formula.list": `{}`, "formula.run": good["formula.run"].params} {
		if _, e := table[name](context.Background(), p, json.RawMessage(params)); e != nil {
			t.Errorf("%s with every host action off: %+v", name, e)
		}
	}
	if len(rec.runs) != 1 || slices.Contains(asked, ActionFormula) {
		t.Errorf("formula.run ran %d command(s); the host actions asked: %v", len(rec.runs), asked)
	}
}

// S-0577: kluster is a host action the dashboard sees, so that the Features
// page lists it and turns it on and off, off by default (ADR-0254).
func TestTheKlusterActionIsSeenAndOffByDefault(t *testing.T) {
	p := withDocs(t)
	if ActionKluster != "kluster" || !DashboardSees(ActionKluster) || !strings.Contains(Actions[ActionKluster], "kluster: block") {
		t.Errorf("the dashboard is not told what the kluster action does: %q", Actions[ActionKluster])
	}
	if on, ok := enabledActions(Host{}, p.Root)[ActionKluster]; !ok || on {
		t.Errorf("project.info names kluster, off by default: %v %v", on, ok)
	}
}

// S-0580, S-0581, S-0586, S-0663: every kluster write, the checks run
// against a story's namespace among them, is under the kluster host action,
// and is refused while it is off.
func TestTheKlusterWritesAreUnderTheKlusterAction(t *testing.T) {
	writes := map[string]string{
		"kluster.up":            ActionKluster,
		"kluster.down":          ActionKluster,
		"kluster.deploy":        ActionKluster,
		"kluster.checks":        ActionKluster,
		"kluster.teardown":      ActionKluster,
		"kluster.promote":       ActionKluster,
		"kluster.forward.start": ActionKluster,
		"kluster.forward.stop":  ActionKluster,
	}
	table := klusterSpecs()
	for name, action := range writes {
		if sp, ok := table[name]; !ok || sp.action != action || sp.reads || sp.do == nil || sp.describe == nil {
			t.Errorf("%s is a write under the %s action: %+v", name, action, sp)
		}
	}
	for name, sp := range table {
		if _, ok := writes[name]; !ok && !sp.reads {
			t.Errorf("%s is a kluster write this table does not name, with its action", name)
		}
	}
	p := withDocs(t)
	m := MethodsFor("test", func() time.Time { return t0 }, Host{Enabled: func(string, string) bool { return false }})
	if _, e := m["kluster.checks"](context.Background(), p, json.RawMessage(`{"story":"S-0001",`+rid+`}`)); e == nil || e.Code != Disabled || !strings.Contains(e.Message, EnableCommand(ActionKluster)) {
		t.Errorf("kluster.checks with the kluster action off: %+v", e)
	}
}

// S-0218: orchestrate is a host action the dashboard sees, as plan is, off
// until the operator turns it on, and turned on and off from the settings
// page as the others are; of its own, only the stop and the start ask for
// it (S-0228).
func TestOrchestrateIsAHostActionTheDashboardSees(t *testing.T) {
	p := withDocs(t)
	means := Actions[ActionOrchestrate]
	for _, w := range []string{"orchestration.agent", "orchestration.permissions", "stopped when this is turned off"} {
		if !strings.Contains(means, w) {
			t.Errorf("orchestrate says what it does without %q: %q", w, means)
		}
	}
	if !DashboardSees(ActionOrchestrate) {
		t.Error("the dashboard is not told of the orchestrate action")
	}
	if on, ok := enabledActions(Host{}, p.Root)[ActionOrchestrate]; !ok || on {
		t.Errorf("project.info names orchestrate, off by default: %v %v", on, ok)
	}
	for name, sp := range specs() {
		if sp.action == ActionOrchestrate && name != "orchestrate.stop" && name != "orchestrate.start" {
			t.Errorf("%s asks for orchestrate; flai serve sees it at every look, and only the orchestrator's stop and start ask for it", name)
		}
	}
	for _, name := range []string{"orchestrate.stop", "orchestrate.start"} {
		if sp := specs()[name]; sp.action != ActionOrchestrate {
			t.Errorf("%s is gated by %q, not the orchestrate action", name, sp.action)
		}
	}
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, Host{Enabled: func(action, _ string) bool { return action == ActionSettings }})
	if _, e := m["settings.action"](context.Background(), p, json.RawMessage(`{"action":"orchestrate","on":true,"request_id":"req-00000031"}`)); e != nil {
		t.Fatalf("settings.action: %+v", e)
	}
	if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "serve enable orchestrate --json" {
		t.Errorf("runs: %+v", rec.runs)
	}
}

// S-0142: agent.stream reads a story's agent's stream through the host, from
// an offset or the tail, and refuses what is not a story or has no agent.
func TestAgentStreamAsksTheHost(t *testing.T) {
	p := withDocs(t)
	type asked struct {
		root, story string
		after       int64
	}
	var got []asked
	host := Host{AgentStream: func(root, story string, after int64) (any, error) {
		got = append(got, asked{root, story, after})
		if story == "S-0002" {
			return nil, fmt.Errorf("%s: %w", story, ErrNoAgent)
		}
		if story == "S-0003" {
			return nil, errors.New("disk on fire")
		}
		return map[string]any{"story": story, "next": 7}, nil
	}}
	m := MethodsFor("test", nil, host)["agent.stream"]
	res, e := m(context.Background(), p, json.RawMessage(`{"story":"S-0001","after":5}`))
	if e != nil {
		t.Fatal(e)
	}
	if b, _ := json.Marshal(res); string(b) != `{"next":7,"story":"S-0001"}` {
		t.Errorf("answer: %s", b)
	}
	if _, e := m(context.Background(), p, json.RawMessage(`{"story":"S-0001"}`)); e != nil {
		t.Fatal(e)
	}
	if want := []asked{{p.Root, "S-0001", 5}, {p.Root, "S-0001", -1}}; len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("asked %+v, want %+v", got, want)
	}
	for raw, code := range map[string]int{
		`{"story":"T-0001"}`:            channel.CodeInvalidParams,
		`{"story":"S-0001","after":-1}`: channel.CodeInvalidParams,
		`{"story":"S-0002"}`:            NotFound,
		`{"story":"S-0003"}`:            channel.CodeInternal,
	} {
		if _, e := m(context.Background(), p, json.RawMessage(raw)); e == nil || e.Code != code {
			t.Errorf("%s: %+v, want code %d", raw, e, code)
		}
	}
	if _, e := Methods("test", nil)["agent.stream"](context.Background(), p, json.RawMessage(`{"story":"S-0001"}`)); e == nil || e.Code != NotFound {
		t.Errorf("on a host that starts no agents: %+v", e)
	}
}

// S-0259: agent.stream with plan reads an epic's or a story's planner's
// stream through the host's PlanStream, and takes exactly one of story and
// plan.
func TestAgentStreamOfAPlanAsksTheHost(t *testing.T) {
	p := withDocs(t)
	type asked struct {
		root, id string
		after    int64
	}
	var stories, plans []asked
	host := Host{
		AgentStream: func(root, story string, after int64) (any, error) {
			stories = append(stories, asked{root, story, after})
			return map[string]any{"story": story}, nil
		},
		PlanStream: func(root, item string, after int64) (any, error) {
			plans = append(plans, asked{root, item, after})
			if item == "E-0002" {
				return nil, fmt.Errorf("flai serve has started no planner for %s: %w", item, ErrNoAgent)
			}
			return map[string]any{"item": item, "next": 3}, nil
		},
	}
	m := MethodsFor("test", nil, host)["agent.stream"]
	res, e := m(context.Background(), p, json.RawMessage(`{"plan":"E-0001","after":2}`))
	if e != nil {
		t.Fatal(e)
	}
	if b, _ := json.Marshal(res); string(b) != `{"item":"E-0001","next":3}` {
		t.Errorf("answer: %s", b)
	}
	if _, e := m(context.Background(), p, json.RawMessage(`{"plan":"S-0001"}`)); e != nil {
		t.Fatal(e)
	}
	if want := []asked{{p.Root, "E-0001", 2}, {p.Root, "S-0001", -1}}; len(plans) != 2 || plans[0] != want[0] || plans[1] != want[1] {
		t.Errorf("asked the planner's stream %+v, want %+v", plans, want)
	}
	for raw, code := range map[string]int{
		`{}`:                                 channel.CodeInvalidParams,
		`{"story":"S-0001","plan":"E-0001"}`: channel.CodeInvalidParams,
		`{"plan":"T-0001"}`:                  channel.CodeInvalidParams,
		`{"plan":"E-1"}`:                     channel.CodeInvalidParams,
		`{"plan":"E-0001","after":-1}`:       channel.CodeInvalidParams,
		`{"plan":"E-0002"}`:                  NotFound,
	} {
		if _, e := m(context.Background(), p, json.RawMessage(raw)); e == nil || e.Code != code {
			t.Errorf("%s: %+v, want code %d", raw, e, code)
		}
	}
	if len(stories) != 0 {
		t.Errorf("a plan's stream asked for a story's agent's: %+v", stories)
	}
	if _, e := MethodsFor("test", nil, Host{AgentStream: host.AgentStream})["agent.stream"](context.Background(), p, json.RawMessage(`{"plan":"E-0001"}`)); e == nil || e.Code != NotFound {
		t.Errorf("on a host that reads no planner's stream: %+v", e)
	}
}

// S-0218, S-0228: agent.stream with role reads the project's newest
// orchestrator's or analyzer's stream through the host's RoleStream, and
// with orchestrator true, as before role, the orchestrator's; it takes
// exactly one of story, plan, and role, refuses any other role, and is not
// found when the host started no run of the role.
func TestAgentStreamOfARoleAsksTheHost(t *testing.T) {
	p := withDocs(t)
	type asked struct {
		role  string
		after int64
	}
	var got []asked
	host := Host{
		AgentStream: func(root, story string, after int64) (any, error) { return nil, errors.New("asked a story's agent") },
		PlanStream:  func(root, item string, after int64) (any, error) { return nil, errors.New("asked a planner") },
		RoleStream: func(root, role string, after int64) (any, error) {
			if root != p.Root {
				t.Errorf("root %q, want %q", root, p.Root)
			}
			got = append(got, asked{role, after})
			if role == "analyze" && after == 9 {
				return nil, fmt.Errorf("flai serve has started no analyzer for this project: %w", ErrNoAgent)
			}
			return map[string]any{"role": role}, nil
		},
	}
	m := MethodsFor("test", nil, host)["agent.stream"]
	for raw, want := range map[string]string{
		`{"role":"orchestrate","after":5}`: `{"role":"orchestrate"}`,
		`{"role":"analyze"}`:               `{"role":"analyze"}`,
		`{"orchestrator":true,"after":7}`:  `{"role":"orchestrate"}`,
	} {
		res, e := m(context.Background(), p, json.RawMessage(raw))
		if e != nil {
			t.Fatalf("%s: %+v", raw, e)
		}
		if b, _ := json.Marshal(res); string(b) != want {
			t.Errorf("%s answered %s, want %s", raw, b, want)
		}
	}
	slices.SortFunc(got, func(a, b asked) int { return int(a.after - b.after) })
	if want := []asked{{"analyze", -1}, {"orchestrate", 5}, {"orchestrate", 7}}; !slices.Equal(got, want) {
		t.Errorf("asked %+v, want %+v", got, want)
	}
	for raw, code := range map[string]int{
		`{"role":"orchestrate","story":"S-0001"}`:    channel.CodeInvalidParams,
		`{"role":"analyze","plan":"E-0001"}`:         channel.CodeInvalidParams,
		`{"role":"orchestrate","orchestrator":true}`: channel.CodeInvalidParams,
		`{"orchestrator":true,"story":"S-0001"}`:     channel.CodeInvalidParams,
		`{"orchestrator":false}`:                     channel.CodeInvalidParams,
		`{"role":"plan"}`:                            channel.CodeInvalidParams,
		`{"role":"--help"}`:                          channel.CodeInvalidParams,
		`{"role":"analyze","after":-1}`:              channel.CodeInvalidParams,
		`{"role":"analyze","after":9}`:               NotFound,
	} {
		if _, e := m(context.Background(), p, json.RawMessage(raw)); e == nil || e.Code != code {
			t.Errorf("%s: %+v, want code %d", raw, e, code)
		}
	}
	if len(got) != 4 {
		t.Errorf("a refused read reached the host: %+v", got)
	}
	if _, e := MethodsFor("test", nil, Host{AgentStream: host.AgentStream})["agent.stream"](context.Background(), p, json.RawMessage(`{"role":"analyze"}`)); e == nil || e.Code != NotFound {
		t.Errorf("on a host that reads no role's stream: %+v", e)
	}
}

// S-0228: orchestrate.stop and orchestrate.start run flai serve orchestrate
// stop and start only while the operator has enabled the orchestrate action
// for the project, say what enables it when not, and journal each, the stop
// and the start as what they did.
func TestOrchestrateStopAndStartNeedTheOrchestrateAction(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	on := false
	host := Host{Enabled: func(action, root string) bool { return on && action == ActionOrchestrate && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{}
	m := writeMethods(rec.run, time.Now, host)
	for i, name := range []string{"orchestrate.stop", "orchestrate.start"} {
		_, e := m[name](context.Background(), p, json.RawMessage(fmt.Sprintf(`{"request_id":"req-0000000%d"}`, i)))
		if e == nil || e.Code != Disabled || !strings.Contains(e.Message, `the host action "orchestrate" is not enabled`) || !strings.Contains(e.Message, "flai serve enable orchestrate") {
			t.Fatalf("%s off: %+v", name, e)
		}
	}
	if len(rec.runs) != 0 {
		t.Fatalf("a refused stop or start ran %+v", rec.runs)
	}
	on = true
	rec.ran = Ran{Stdout: []byte(`{"held":true,"orchestrator":{"agent":"orchestrator","command":"claude","pid":42,"held":true,"outcome":"stopped"}}`)}
	if _, e := m["orchestrate.stop"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000003"}`)); e != nil {
		t.Fatalf("stop on: %+v", e)
	}
	rec.ran = Ran{Stdout: []byte(`{"held":false,"orchestrator":{"agent":"orchestrator","command":"claude","pid":43}}`)}
	if _, e := m["orchestrate.start"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000004"}`)); e != nil {
		t.Fatalf("start on: %+v", e)
	}
	if len(rec.runs) != 2 || rec.runs[0].Dir != p.Root || strings.Join(rec.runs[0].Args, " ") != "serve orchestrate stop --json" || strings.Join(rec.runs[1].Args, " ") != "serve orchestrate start --json" {
		t.Errorf("runs: %+v", rec.runs)
	}
	if len(journal) != 4 || journal[0].Outcome != "disabled" || journal[0].Action != ActionOrchestrate || journal[0].Method != "orchestrate.stop" || journal[1].Method != "orchestrate.start" {
		t.Fatalf("journal: %+v", journal)
	}
	if j := journal[2]; j.Outcome != "done" || j.Action != ActionOrchestrate || j.Detail != "stopped the orchestrator orchestrator (pid 42) and held it stopped" {
		t.Errorf("stopped: %+v", j)
	}
	if j := journal[3]; j.Outcome != "done" || j.Action != ActionOrchestrate || j.Detail != "lifted the hold and started claude as orchestrator (pid 43)" {
		t.Errorf("started: %+v", j)
	}
	rec.ran = Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": "rule: the orchestrator is not held stopped: flai serve runs it for as long as orchestrate is on"}}}
	if _, e := m["orchestrate.start"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000005"}`)); e == nil || e.Code != Rule || !strings.HasPrefix(e.Message, "the orchestrator is not held stopped") {
		t.Errorf("a refused start: %+v", e)
	}
	if j := journal[len(journal)-1]; j.Outcome != "failed" || !strings.HasPrefix(j.Detail, "the orchestrator is not held stopped") {
		t.Errorf("refused start journalled as %+v", j)
	}
}

// S-0082: checks.run and checks.cancel are off until enabled, refused and
// journalled the same generic way every other host action is (already
// proven for push above); this checks describeChecksRun's own journal line.
func TestChecksHostActionJournalEntry(t *testing.T) {
	p := withDocs(t) // owner: olive
	var journal []Entry
	on := false
	host := Host{
		Enabled: func(action, root string) bool { return on && action == ActionChecks && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	call := func(name string, ran Ran) *channel.Error {
		rec := &recorder{ran: ran}
		_, e := writeMethods(rec.run, time.Now, host)[name](context.Background(), p, json.RawMessage(good[name].params))
		return e
	}
	if e := call("checks.run", Ran{}); e == nil || e.Code != Disabled {
		t.Fatalf("off: %+v", e)
	}
	on = true
	if e := call("checks.run", Ran{Stdout: []byte(`{"story":"S-0001","outcome":"passed"}`)}); e != nil {
		t.Fatalf("on: %+v", e)
	}
	if e := call("checks.cancel", Ran{Stdout: []byte(`{"story":"S-0001","outcome":"cancelled"}`)}); e != nil {
		t.Fatalf("cancel: %+v", e)
	}
	if len(journal) != 3 {
		t.Fatalf("journal: %+v", journal)
	}
	if journal[0].Outcome != "disabled" || journal[0].Action != ActionChecks {
		t.Errorf("entry 0: %+v", journal[0])
	}
	if journal[1].Outcome != "done" || journal[1].Detail != "S-0001: passed" || journal[1].Action != ActionChecks {
		t.Errorf("entry 1: %+v", journal[1])
	}
	if journal[2].Outcome != "done" || journal[2].Detail != "S-0001: cancelled" {
		t.Errorf("entry 2: %+v", journal[2])
	}
}

// S-0884: a checks run is kept under its project's .flai-cache/checks, so
// each checks.* method runs flai in the root of the project the request
// names: two projects with a story S-0007 each run, read, tail, and cancel
// their own run.
func TestChecksMethodsRunInTheProjectTheRequestNames(t *testing.T) {
	projects := []channel.Project{harbour(t), shipyard(t)}
	host := Host{Enabled: func(action, root string) bool {
		return action == ActionChecks && slices.ContainsFunc(projects, func(p channel.Project) bool { return p.Root == root })
	}}
	for _, p := range projects {
		for name, params := range map[string]string{
			"checks.run":    `{"id":"S-0007",` + rid + `}`,
			"checks.status": `{"id":"S-0007"}`,
			"checks.tail":   `{"id":"S-0007","from":0}`,
			"checks.cancel": `{"id":"S-0007",` + rid + `}`,
		} {
			rec := &recorder{ran: Ran{Stdout: []byte(`{"story":"S-0007","outcome":"passed"}`)}}
			if _, e := writeMethods(rec.run, time.Now, host)[name](context.Background(), p, json.RawMessage(params)); e != nil {
				t.Errorf("%s in %s: %+v", name, p.Key, e)
				continue
			}
			if len(rec.runs) != 1 || rec.runs[0].Dir != p.Root || !slices.Contains(rec.runs[0].Args, "S-0007") {
				t.Errorf("%s in %s ran %+v, want flai checks for S-0007 in %s", name, p.Key, rec.runs, p.Root)
			}
		}
	}
}

// S-0273: test.run runs flai test --json in a story's worktree under the
// checks host action, and answers its result whether the tiers passed or a
// tier failed; flai test unable to answer is an error with flai's words.
func TestTestRunAnswersFlaiTestsResultInAStorysWorktree(t *testing.T) {
	p := withDocs(t) // S-0001 and T-0001 are in the fixture
	worktree := filepath.Join(p.Root, ".flai-cache", "worktrees", "S-0001")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	var journal []Entry
	on := false
	host := Host{
		Enabled: func(action, root string) bool { return on && action == ActionChecks && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	const params = `{"id":"S-0001","paths":["flai/internal/verify"],` + rid + `}`
	call := func(params string, ran Ran) (*recorder, any, *channel.Error) {
		rec := &recorder{ran: ran}
		res, e := writeMethods(rec.run, time.Now, host)["test.run"](context.Background(), p, json.RawMessage(params))
		return rec, res, e
	}
	fatal := func(msg string) []map[string]any { return []map[string]any{{"level": "FATAL", "err": msg}} }

	if rec, _, e := call(params, Ran{}); e == nil || e.Code != Disabled || len(rec.runs) != 0 || !strings.Contains(e.Message, "flai serve enable checks") {
		t.Fatalf("with checks off: %+v, ran %d", e, len(rec.runs))
	}
	on = true

	passed := `{"passed":true,"paths":["flai/internal/verify/run.go"],"tiers":[{"name":"go","command":["go","test","./internal/verify"],"state":"passed","exit_code":0,"duration_ms":900}]}`
	rec, res, e := call(params, Ran{Stdout: []byte(passed)})
	if e != nil {
		t.Fatalf("a pass: %+v", e)
	}
	if got := strings.Join(rec.runs[0].Args, " "); got != "test --json -- flai/internal/verify" || rec.runs[0].Dir != worktree {
		t.Errorf("ran %q in %s, want flai test in %s", got, rec.runs[0].Dir, worktree)
	}
	if w := res.(Written); string(w.Data) != passed {
		t.Errorf("a pass answered %s", w.Data)
	}

	failedTier := `{"passed":false,"paths":["flai/internal/verify/run.go"],"tiers":[{"name":"go","command":["go","test","./internal/verify"],"state":"failed","exit_code":1,"duration_ms":900,"findings":[{"name":"TestRun","path":"flai/internal/verify/run_test.go","line":12,"message":"got 1, want 2"}]}]}`
	_, res, e = call(params, Ran{Exit: 1, Stdout: []byte(failedTier)})
	if e != nil {
		t.Fatalf("a tier that failed is an answer, not an error: %+v", e)
	}
	if w := res.(Written); string(w.Data) != failedTier {
		t.Errorf("a failure answered %s", w.Data)
	}

	if rec, _, e := call(`{`+rid+`}`, Ran{Stdout: []byte(passed)}); e != nil || rec.runs[0].Dir != p.Root || strings.Join(rec.runs[0].Args, " ") != "test --json" {
		t.Errorf("with no id, the main checkout: %+v, %+v", e, rec.runs)
	}

	said := "flai/x is not a file or folder; name one in the checkout at " + worktree + ", relative to the working directory"
	if _, _, e := call(params, Ran{Exit: 2, Events: fatal(said)}); e == nil || e.Code != channel.CodeInternal || e.Message != said {
		t.Errorf("flai test unable to answer: %+v", e)
	}
	if _, _, e := call(params, Ran{Exit: 1, Events: fatal("open system-flow.yaml: permission denied")}); e == nil || e.Message != "open system-flow.yaml: permission denied" {
		t.Errorf("exit 1 without a result is flai's error: %+v", e)
	}
	if _, _, e := call(params, Ran{Exit: 1, Stdout: []byte("not json"), Events: fatal("boom")}); e == nil || e.Message != "boom" {
		t.Errorf("exit 1 with output that is not the result: %+v", e)
	}
	if _, _, e := call(params, Ran{}); e == nil || !strings.Contains(e.Message, "without its result") {
		t.Errorf("exit 0 without a result: %+v", e)
	}

	if rec, _, e := call(`{"id":"S-9999",`+rid+`}`, Ran{}); e == nil || e.Code != NotFound || len(rec.runs) != 0 {
		t.Errorf("an item that is not there: %+v", e)
	}
	if rec, _, e := call(`{"id":"T-0001",`+rid+`}`, Ran{}); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "has no worktree") || len(rec.runs) != 0 {
		t.Errorf("an item with no worktree: %+v", e)
	}

	want := []struct{ outcome, detail string }{
		{"disabled", ""}, {"done", "passed"}, {"done", "the tier go failed"}, {"done", "passed"},
		{"failed", said}, {"failed", "open system-flow.yaml: permission denied"}, {"failed", "boom"},
		{"failed", "flai test answered without its result on standard output, and wrote nothing on standard error"},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i, w := range want {
		if got := journal[i]; got.Outcome != w.outcome || got.Detail != w.detail || got.Action != ActionChecks || got.Method != "test.run" {
			t.Errorf("entry %d: %+v, want %+v", i, got, w)
		}
	}
}

// S-0985, ADR-0391 §§ 5-6: test.run with a tier runs flai test <tier>, under
// manual-tests for a tier the manifest of the checkout it runs in declares
// manual, and under checks for any other, never needing both; a refusal
// names the action that is off and how to turn it on.
func TestTestRunGatesAManualTierByManualTestsAndAnyOtherByChecks(t *testing.T) {
	p := withDocs(t) // S-0001 is in the fixture
	path := filepath.Join(p.Root, "system-flow.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tiers := "tests:\n  - name: unit\n    command: [sh, -c, 'exit 0']\n    paths: [\"**\"]\n  - name: gateway\n    command: [scripts/gateway-smoke.sh]\n    manual: true\n"
	if err := os.WriteFile(path, append(data, tiers...), 0o644); err != nil {
		t.Fatal(err)
	}
	// the worktree's manifest declares no tiers, so its gateway is no manual tier
	worktree := filepath.Join(p.Root, ".flai-cache", "worktrees", "S-0001")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, "system-flow.yaml"), data, 0o644); err != nil {
		t.Fatal(err)
	}

	on := map[string]bool{}
	var journal []Entry
	host := Host{
		Enabled: func(action, root string) bool { return on[action] && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	n := 0
	passed := `{"passed":true,"tiers":[{"name":"gateway","command":["scripts/gateway-smoke.sh"],"state":"passed","exit_code":0,"duration_ms":900}]}`
	call := func(params string) (*recorder, *channel.Error) {
		n++
		rec := &recorder{ran: Ran{Stdout: []byte(passed)}}
		_, e := writeMethods(rec.run, time.Now, host)["test.run"](context.Background(), p, json.RawMessage(fmt.Sprintf(`{%s"request_id":"req-%08d"}`, params, n)))
		return rec, e
	}
	ranAs := func(rec *recorder) string {
		if len(rec.runs) != 1 {
			return fmt.Sprintf("%d runs", len(rec.runs))
		}
		return strings.Join(rec.runs[0].Args, " ") + " in " + rec.runs[0].Dir
	}

	on[ActionChecks] = true
	rec, e := call(`"tier":"gateway",`)
	if e == nil || e.Code != Disabled || len(rec.runs) != 0 || !strings.Contains(e.Message, `the host action "manual-tests" is not enabled`) || !strings.Contains(e.Message, "flai serve enable manual-tests") || e.Data.(map[string]any)["action"] != ActionManualTests {
		t.Fatalf("a manual tier with checks on and manual-tests off: %+v, ran %d", e, len(rec.runs))
	}
	on[ActionChecks], on[ActionManualTests] = false, true
	if rec, e := call(`"tier":" gateway ","max":3,`); e != nil || ranAs(rec) != "test --max=3 --json -- gateway in "+p.Root {
		t.Errorf("a manual tier with manual-tests on and checks off: %+v, ran %s", e, ranAs(rec))
	}
	for _, params := range []string{`"tier":"unit",`, `"tier":"nope",`, `"paths":["docs"],`, `"id":"S-0001","tier":"gateway",`} {
		if rec, e := call(params); e == nil || e.Code != Disabled || len(rec.runs) != 0 || !strings.Contains(e.Message, "flai serve enable checks") {
			t.Errorf("%s with checks off: %+v, ran %d", params, e, len(rec.runs))
		}
	}
	on[ActionChecks] = true
	if rec, e := call(`"tier":"unit",`); e != nil || ranAs(rec) != "test --json -- unit in "+p.Root {
		t.Errorf("a tier that is not manual with checks on: %+v, ran %s", e, ranAs(rec))
	}
	if rec, e := call(`"id":"S-0001","tier":"gateway",`); e != nil || ranAs(rec) != "test --json -- gateway in "+worktree {
		t.Errorf("a tier the worktree's manifest does not declare manual, with checks on: %+v, ran %s", e, ranAs(rec))
	}

	want := []struct{ action, outcome string }{
		{ActionManualTests, "disabled"}, {ActionManualTests, "done"},
		{ActionChecks, "disabled"}, {ActionChecks, "disabled"}, {ActionChecks, "disabled"}, {ActionChecks, "disabled"},
		{ActionChecks, "done"}, {ActionChecks, "done"},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i, w := range want {
		if got := journal[i]; got.Action != w.action || got.Outcome != w.outcome || got.Method != "test.run" {
			t.Errorf("entry %d: %+v, want %s %s", i, got, w.action, w.outcome)
		}
	}
}

// S-0985, ADR-0391 §6: tests.manual answers flai test --manual --json in
// the project's main checkout, under no host action.
func TestTestsManualAnswersTheListingOfTheManualTiers(t *testing.T) {
	p := withDocs(t)
	listing := `{"tiers":[{"name":"gateway","suite":"gateway","command":["scripts/gateway-smoke.sh"],"schedule":"0 6 * * 1","next":"2026-12-21T06:00:00Z","running":false,` +
		`"last":{"passed":false,"started_at":"2026-12-14T06:00:00Z","ended_at":"2026-12-14T06:01:30Z","findings":[{"name":"TestGatewayOpenRouter","message":"the provider refused"}],"log":".flai-cache/tests/gateway/last.log"}}],"problems":[]}`
	rec := &recorder{ran: Ran{Stdout: []byte(listing)}}
	res, e := writeMethods(rec.run, time.Now, Host{})["tests.manual"](context.Background(), p, json.RawMessage(`{}`))
	if e != nil {
		t.Fatalf("tests.manual: %+v", e)
	}
	if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "test --manual --json" || rec.runs[0].Dir != p.Root {
		t.Errorf("ran %+v, want flai test --manual --json in %s", rec.runs, p.Root)
	}
	if w, ok := res.(Written); !ok || string(w.Data) != listing {
		t.Errorf("answered %#v, want the listing as flai printed it", res)
	}
}

// S-0378: doc.show and doc.save with a story run flai doc --story in that
// story's worktree, keep exit 3 a conflict, and refuse a story without a
// worktree before anything runs.
func TestDocMethodsRunInAStorysWorktree(t *testing.T) {
	p := withDocs(t) // S-0001 is in the fixture
	call := func(method, params string, ran Ran) (*recorder, *channel.Error) {
		rec := &recorder{ran: ran}
		_, e := writeMethods(rec.run, time.Now, Host{})[method](context.Background(), p, json.RawMessage(params))
		return rec, e
	}
	show := `{"path":"design/system/overview.md","story":"S-0001"}`
	save := `{"path":"design/system/overview.md","content":"# new\n","hash":"abcdef0123456789","story":"S-0001",` + rid + `}`
	for method, params := range map[string]string{"doc.show": show, "doc.save": save} {
		if rec, e := call(method, params, Ran{}); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "S-0001 has no worktree") || !strings.Contains(e.Message, "leave story out") || len(rec.runs) != 0 {
			t.Errorf("%s for a story with no worktree: %+v", method, e)
		}
	}
	if rec, e := call("doc.show", `{"path":"design/system/overview.md","story":"S-9999"}`, Ran{}); e == nil || e.Code != NotFound || len(rec.runs) != 0 {
		t.Errorf("a story that is not there: %+v", e)
	}

	worktree := filepath.Join(p.Root, ".flai-cache", "worktrees", "S-0001")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	rec, e := call("doc.show", show, Ran{Stdout: []byte(`{"path":"design/system/overview.md","hash":"h1"}`)})
	if e != nil {
		t.Fatalf("show: %+v", e)
	}
	if got := strings.Join(rec.runs[0].Args, " "); got != "doc show --story=S-0001 --json -- design/system/overview.md" || rec.runs[0].Dir != worktree {
		t.Errorf("show ran %q in %s, want flai doc show --story in %s", got, rec.runs[0].Dir, worktree)
	}
	rec, e = call("doc.save", save, Ran{Stdout: []byte(`{"path":"design/system/overview.md","committed":true}`)})
	if e != nil {
		t.Fatalf("save: %+v", e)
	}
	if got := strings.Join(rec.runs[0].Args, " "); got != "doc save --hash=abcdef0123456789 --trailer="+Trailer+" --story=S-0001 --json -- design/system/overview.md" || rec.runs[0].Dir != worktree || rec.runs[0].Stdin != "# new\n" {
		t.Errorf("save ran %q in %s with %q, want flai doc save --story in %s", got, rec.runs[0].Dir, rec.runs[0].Stdin, worktree)
	}
	fatal := func(msg string) []map[string]any { return []map[string]any{{"level": "FATAL", "err": msg}} }
	_, e = call("doc.save", save, Ran{Exit: 3, Stdout: []byte(`{"conflict":{"hash":"h2","current":"# theirs\n"}}`), Events: fatal("conflict: design/system/overview.md changed after it was loaded")})
	if e == nil || e.Code != Conflict || e.Data.(map[string]any)["hash"] != "h2" {
		t.Errorf("a conflict on the branch: %+v", e)
	}
}

// I-0380, ADR-0301 §7: the dashboard's doc.save of the workflow file with no
// story runs flai doc save on the main checkout without --story, and flai's
// refusal there, docedit's own, reaches the dashboard as Refused with its
// reason, which says to name a story.
func TestWorkflowFileDocSaveOnMainIsRefused(t *testing.T) {
	p := withDocs(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	rel := workflow.Rel(repo.Manifest.Layout["design"])
	const board = "---\ntitle: Board\n---\n\n# Board\n"
	if err := os.MkdirAll(filepath.Join(p.Root, "design", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Root, filepath.FromSlash(rel)), []byte(board), 0o644); err != nil {
		t.Fatal(err)
	}
	_, serr := docedit.Save(repo, execx.System{}, rel, "# mine\n", docedit.SaveOptions{Hash: docedit.Hash(board), NoCommit: true})
	r, ok := docedit.IsRefused(serr)
	if !ok {
		t.Fatalf("flai doc save of %s with no story must be refused: %v", rel, serr)
	}
	out, err := json.Marshal(map[string]any{"refused": r})
	if err != nil {
		t.Fatal(err)
	}
	rec := &recorder{ran: Ran{Exit: 4, Stdout: out, Events: []map[string]any{{"level": "FATAL", "err": serr.Error()}}}}
	params := `{"path":"` + rel + `","content":"# mine\n","hash":"` + docedit.Hash(board) + `",` + rid + `}`
	_, e := writeMethods(rec.run, time.Now, Host{})["doc.save"](context.Background(), p, json.RawMessage(params))
	if len(rec.runs) != 1 || rec.runs[0].Dir != p.Root || slices.ContainsFunc(rec.runs[0].Args, func(a string) bool { return strings.HasPrefix(a, "--story") }) {
		t.Fatalf("doc.save with no story runs flai doc save once on the main checkout, without --story: %+v", rec.runs)
	}
	if e == nil || e.Code != Refused || e.Message != r.Reason {
		t.Fatalf("the refusal reaches the dashboard as Refused with flai's reason %q: %+v", r.Reason, e)
	}
	for _, want := range []string{"changes only on a story's branch", "ADR-0301 §7", "name a story"} {
		if !strings.Contains(e.Message, want) {
			t.Errorf("the refusal should say %q: %s", want, e.Message)
		}
	}
	if got, err := os.ReadFile(filepath.Join(p.Root, filepath.FromSlash(rel))); err != nil || string(got) != board {
		t.Errorf("nothing is written: %q %v", got, err)
	}
}

// S-0436: file.get and file.save with a story run flai file --story in that
// story's worktree, as doc.show and doc.save do, and refuse a story without
// one, or that is not there, before anything runs.
func TestFileMethodsRunInAStorysWorktree(t *testing.T) {
	p := withDocs(t) // S-0001 is in the fixture
	call := func(method, params string, ran Ran) (*recorder, *channel.Error) {
		rec := &recorder{ran: ran}
		_, e := writeMethods(rec.run, time.Now, Host{})[method](context.Background(), p, json.RawMessage(params))
		return rec, e
	}
	get := `{"path":"design/system/palette.json","story":"S-0001"}`
	save := `{"path":"design/system/palette.json","content":"{}\n","hash":"abcdef0123456789","story":"S-0001",` + rid + `}`
	for method, params := range map[string]string{"file.get": get, "file.save": save} {
		if rec, e := call(method, params, Ran{}); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "S-0001 has no worktree") || !strings.Contains(e.Message, "leave story out") || len(rec.runs) != 0 {
			t.Errorf("%s for a story with no worktree: %+v", method, e)
		}
	}
	if rec, e := call("file.get", `{"path":"design/system/palette.json","story":"S-9999"}`, Ran{}); e == nil || e.Code != NotFound || len(rec.runs) != 0 {
		t.Errorf("a story that is not there: %+v", e)
	}

	worktree := filepath.Join(p.Root, ".flai-cache", "worktrees", "S-0001")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	rec, e := call("file.get", get, Ran{Stdout: []byte(`{"path":"design/system/palette.json","content":"{}\n","hash":"h1"}`)})
	if e != nil {
		t.Fatalf("get: %+v", e)
	}
	if got := strings.Join(rec.runs[0].Args, " "); got != "file show --story=S-0001 --json -- design/system/palette.json" || rec.runs[0].Dir != worktree {
		t.Errorf("get ran %q in %s, want flai file show --story in %s", got, rec.runs[0].Dir, worktree)
	}
	rec, e = call("file.save", save, Ran{Stdout: []byte(`{"path":"design/system/palette.json","committed":true}`)})
	if e != nil {
		t.Fatalf("save: %+v", e)
	}
	if got := strings.Join(rec.runs[0].Args, " "); got != "file save --hash=abcdef0123456789 --trailer="+Trailer+" --story=S-0001 --json -- design/system/palette.json" || rec.runs[0].Dir != worktree || rec.runs[0].Stdin != "{}\n" {
		t.Errorf("save ran %q in %s with %q, want flai file save --story in %s", got, rec.runs[0].Dir, rec.runs[0].Stdin, worktree)
	}
	// S-0443: no hash is a create, run with no --hash (ADR-0164).
	create := `{"path":"design/components/flaiover/src/lib/Card.examples.json","content":"{}\n","story":"S-0001",` + rid + `}`
	rec, e = call("file.save", create, Ran{Stdout: []byte(`{"path":"design/components/flaiover/src/lib/Card.examples.json","committed":true}`)})
	if e != nil {
		t.Fatalf("create: %+v", e)
	}
	if got := strings.Join(rec.runs[0].Args, " "); got != "file save --trailer="+Trailer+" --story=S-0001 --json -- design/components/flaiover/src/lib/Card.examples.json" || rec.runs[0].Dir != worktree {
		t.Errorf("create ran %q in %s, want flai file save without --hash in %s", got, rec.runs[0].Dir, worktree)
	}
}

// S-0436: file.save's exit 3 is Conflict with the current content and its
// hash, and its exit 4 Refused with the findings, as doc.save's are; flai's
// own reason for a path is its error, and file.get answers what flai file
// show printed.
func TestFileMethodsOutcomes(t *testing.T) {
	p := withDocs(t)
	call := func(name string, ran Ran) (any, *channel.Error) {
		rec := &recorder{ran: ran}
		return writeMethods(rec.run, time.Now, Host{})[name](context.Background(), p, json.RawMessage(good[name].params))
	}
	fatal := func(msg string) []map[string]any { return []map[string]any{{"level": "FATAL", "err": msg}} }

	res, e := call("file.get", Ran{Stdout: []byte(`{"path":"design/system/palette.json","content":"{}\n","hash":"h1"}`)})
	if w, ok := res.(Written); e != nil || !ok || string(w.Data) != `{"path":"design/system/palette.json","content":"{}\n","hash":"h1"}` {
		t.Errorf("a read: %#v %+v", res, e)
	}
	_, e = call("file.save", Ran{Exit: 3, Stdout: []byte(`{"conflict":{"path":"design/system/palette.json","hash":"h2","current":"{\"theirs\":1}\n","diff":"+mine"}}`), Events: fatal("conflict: design/system/palette.json changed after it was loaded")})
	if e == nil || e.Code != Conflict || e.Message != "design/system/palette.json changed after it was loaded" {
		t.Fatalf("a conflict: %+v", e)
	}
	if d := e.Data.(map[string]any); d["hash"] != "h2" || d["current"] != "{\"theirs\":1}\n" || d["diff"] != "+mine" {
		t.Errorf("a conflict carries the current content, its hash, and the diff: %+v", d)
	}
	_, e = call("file.save", Ran{Exit: 4, Stdout: []byte(`{"refused":{"path":"design/system/palette.json","findings":[{"rule":"design.tokens","path":"design/system/palette.json","line":1}]}}`), Events: fatal("refused: flai check has 1 finding(s) with this content; nothing was saved")})
	if e == nil || e.Code != Refused {
		t.Fatalf("a refusal: %+v", e)
	}
	if f, _ := e.Data.(map[string]any)["findings"].([]any); len(f) != 1 || f[0].(map[string]any)["rule"] != "design.tokens" {
		t.Errorf("a refusal carries its findings: %+v", e.Data)
	}
	if _, e := call("file.get", Ran{Exit: 1, Events: fatal("design/system/palette.json does not exist")}); e == nil || e.Code != channel.CodeInternal || e.Message != "design/system/palette.json does not exist" {
		t.Errorf("flai's reason: %+v", e)
	}
}

// S-0436: a path flai file does not reach is refused with its reason before
// anything runs: one outside the design and docs folders that is not the
// token file or the stylesheet, one under wip, and a markdown file, which
// doc.show and doc.save edit. The token file and the stylesheet the
// manifest names are reached wherever they are.
func TestFileMethodsRefuseAPathOutOfReach(t *testing.T) {
	p := withDocs(t)
	manifestPath := filepath.Join(p.Root, "system-flow.yaml")
	m, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, append(m, "design:\n  tokens: web/tokens.json\n  stylesheet: web/src/theme.css\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	for path, says := range map[string]string{
		"src/main.go":               "is outside the design and docs folders and is not the design token file web/tokens.json or the design stylesheet web/src/theme.css",
		"wip/kanban/board.json":     "is under the wip folder",
		"design/system/plan.md":     "is a markdown file; read and save it with doc.show and doc.save",
		"design/workflows/board.md": "is a markdown file; read and save it with doc.show and doc.save", // I-0380, ADR-0301 §7: never the workflow file
		"web/src/other.css":         "is outside the design and docs folders",
		"design/../../etc/passwd":   "is not a path inside the repository",
	} {
		for method, params := range map[string]string{
			"file.get":  `{"path":"` + path + `"}`,
			"file.save": `{"path":"` + path + `","content":"c","hash":"abcdef0123",` + rid + `}`,
		} {
			rec := &recorder{}
			_, e := writeMethods(rec.run, time.Now, Host{})[method](context.Background(), p, json.RawMessage(params))
			if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, says) || len(rec.runs) != 0 {
				t.Errorf("%s %s: %+v, ran %d command(s); want %q", method, path, e, len(rec.runs), says)
			}
		}
	}
	for _, path := range []string{"web/tokens.json", "web/src/theme.css", "./web/tokens.json"} {
		rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
		if _, e := writeMethods(rec.run, time.Now, Host{})["file.get"](context.Background(), p, json.RawMessage(`{"path":"`+path+`"}`)); e != nil || len(rec.runs) != 1 || rec.runs[0].Args[len(rec.runs[0].Args)-1] != strings.TrimPrefix(path, "./") {
			t.Errorf("%s is reached: %+v %+v", path, e, rec.runs)
		}
	}
}

// S-0270: verify.run runs flai verify --json for a story in the project
// under the checks host action, streaming its progress, and answers its
// report whether every step passed or one failed; flai verify unable to
// answer is an error with flai's words.
func TestVerifyRunAnswersFlaiVerifysReport(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	on := false
	host := Host{
		Enabled: func(action, root string) bool { return on && action == ActionChecks && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	const params = `{"id":"S-0001",` + rid + `}`
	call := func(ran Ran) (*recorder, any, *channel.Error) {
		rec := &recorder{ran: ran}
		res, e := writeMethods(rec.run, time.Now, host)["verify.run"](context.Background(), p, json.RawMessage(params))
		return rec, res, e
	}
	fatal := func(msg string) []map[string]any { return []map[string]any{{"level": "FATAL", "err": msg}} }

	if rec, _, e := call(Ran{}); e == nil || e.Code != Disabled || len(rec.runs) != 0 || !strings.Contains(e.Message, "flai serve enable checks") {
		t.Fatalf("with checks off: %+v, ran %d", e, len(rec.runs))
	}
	on = true

	passed := `{"story":"S-0001","commit":"0123abc","base":"main","passed":true,"steps":[{"name":"rebase","state":"passed","duration_ms":3},{"name":"go","tier":true,"state":"passed","duration_ms":900}]}`
	rec, res, e := call(Ran{Stdout: []byte(passed), Events: []map[string]any{{"level": "INFO", "msg": "rebase passed"}}})
	if e != nil {
		t.Fatalf("a pass: %+v", e)
	}
	if got := strings.Join(rec.runs[0].Args, " "); got != "verify S-0001 --json" || rec.runs[0].Dir != p.Root || rec.runs[0].OnEvent == nil {
		t.Errorf("ran %q in %s (progress %v), want flai verify in the project with progress", got, rec.runs[0].Dir, rec.runs[0].OnEvent != nil)
	}
	if w := res.(Written); string(w.Data) != passed {
		t.Errorf("a pass answered %s", w.Data)
	}

	stopped := `{"story":"S-0001","commit":"0123abc","base":"main","passed":false,"stopped_at":"narrative","steps":[{"name":"rebase","state":"passed","duration_ms":3},{"name":"narrative","state":"failed","duration_ms":1,"findings":[{"name":"narrative","path":"wip/agents/S-0001.md","line":9,"message":"## Next steps is empty; write it, then verify again"}]}]}`
	_, res, e = call(Ran{Exit: 1, Stdout: []byte(stopped)})
	if e != nil {
		t.Fatalf("a step that failed is an answer, not an error: %+v", e)
	}
	if w := res.(Written); string(w.Data) != stopped {
		t.Errorf("a failure answered %s", w.Data)
	}

	said := "verify S-0001: it has no worktree at /p/.flai-cache/worktrees/S-0001; open it with flai stream open S-0001"
	if _, _, e := call(Ran{Exit: 2, Events: fatal(said)}); e == nil || e.Code != channel.CodeInternal || e.Message != said {
		t.Errorf("flai verify unable to answer: %+v", e)
	}
	if _, _, e := call(Ran{Exit: 1, Events: fatal("boom")}); e == nil || e.Message != "boom" {
		t.Errorf("exit 1 without a report is flai's error: %+v", e)
	}
	if _, _, e := call(Ran{}); e == nil || !strings.Contains(e.Message, "without its report") {
		t.Errorf("exit 0 without a report: %+v", e)
	}

	want := []struct{ outcome, detail string }{
		{"disabled", ""}, {"done", "S-0001: passed"}, {"done", "S-0001: stopped at narrative"},
		{"failed", said}, {"failed", "boom"},
		{"failed", "flai verify answered without its report on standard output, and wrote nothing on standard error"},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i, w := range want {
		if got := journal[i]; got.Outcome != w.outcome || got.Detail != w.detail || got.Action != ActionChecks || got.Method != "verify.run" {
			t.Errorf("entry %d: %+v, want %+v", i, got, w)
		}
	}
}

// S-0270: verify.status answers the story's stored last report, or null
// when it has none, whether or not the checks host action is on, in flai
// serve's process, as flai verify --last would, running nothing and
// recording nothing in the journal. S-0662: its kluster part is read now on
// the host, from the namespace's record against the story branch's head,
// whatever the stored report held, and is left out while none applies.
func TestVerifyStatusAnswersTheLastReportOrNull(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	on := map[string]bool{}
	host := Host{
		Enabled: func(action, root string) bool { return on[action] && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	const head, older = "c0ffee000000000000000000000000000000beef", "0dd000000000000000000000000000000000c0de"
	g := queueGit{"rev-parse --verify --quiet refs/heads/story/S-0001^{commit}": head}
	g["merge-base --is-ancestor "+older+" "+head] = ""
	g["diff --name-only --no-renames -z "+older+" "+head] = "flai/cmd/verify.go\x00design/system/kluster.md\x00"
	was := verifyGit
	verifyGit = func(context.Context) execx.Runner { return g }
	t.Cleanup(func() { verifyGit = was })
	rec := &recorder{}
	call := func() (Written, *channel.Error) {
		t.Helper()
		res, e := writeMethods(rec.run, time.Now, host)["verify.status"](context.Background(), p, json.RawMessage(`{"id":"S-0001"}`))
		w, _ := res.(Written)
		return w, e
	}
	// the stored report and its kluster part, as the answer decodes them
	type answered struct {
		Story   string            `json:"story"`
		Commit  string            `json:"commit"`
		Passed  bool              `json:"passed"`
		Kluster *kluster.Evidence `json:"kluster"`
	}
	decoded := func(w Written) answered {
		t.Helper()
		var a answered
		if err := json.Unmarshal(w.Data, &a); err != nil {
			t.Fatalf("answer %s: %v", w.Data, err)
		}
		return a
	}

	if w, e := call(); e != nil || string(w.Data) != "null" {
		t.Errorf("no report: %s, %+v", w.Data, e)
	}

	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	ranAt := time.Date(2026, 10, 6, 22, 0, 0, 0, time.UTC)
	stale := &kluster.Evidence{Applies: true, Story: "S-0001", Namespace: "s-0001", Passed: true}
	if err := verify.SaveReport(repo, verify.Report{Story: "S-0001", Commit: head, Base: "main", RanAt: ranAt, Passed: true,
		Steps: []verify.Step{{Name: "rebase", State: verify.Passed, DurationMS: 3}}, Kluster: stale}); err != nil {
		t.Fatal(err)
	}
	w, e := call()
	if a := decoded(w); e != nil || a.Story != "S-0001" || a.Commit != head || !a.Passed || a.Kluster != nil {
		t.Errorf("a stored report with no kluster: block: %s, %+v; want the report without the part it stored", w.Data, e)
	}

	writeFile := func(rel, content string) {
		t.Helper()
		full := filepath.Join(p.Root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	manifestPath := filepath.Join(p.Root, "system-flow.yaml")
	plain, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	writeFile("system-flow.yaml", string(plain)+"kluster:\n  config: kluster.yaml\n  deploy: [scripts/deploy.sh]\n")
	ended := time.Date(2026, 11, 13, 9, 30, 0, 0, time.UTC)
	record := func(r kluster.Record) {
		t.Helper()
		data, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(filepath.Join(".flai-cache", "kluster", "deployments", "s-0001.json"), string(data))
	}
	steps := []kluster.Step{
		{Name: "build", Outcome: kluster.OutcomePassed, Log: ".flai-cache/kluster/logs/s-0001/build.log"},
		{Name: "deploy", Outcome: kluster.OutcomePassed, Log: ".flai-cache/kluster/logs/s-0001/deploy.log"},
	}
	record(kluster.Record{Story: "S-0001", Namespace: "s-0001", Commit: head, Outcome: kluster.OutcomePassed, StartedAt: ended.Add(-time.Minute), EndedAt: ended, Steps: steps,
		ChecksCommit: head, ChecksOutcome: kluster.OutcomePassed, ChecksLog: ".flai-cache/checks/S-0001.log", AskedBy: "agent-S-0001"})

	w, e = call()
	if a := decoded(w); e != nil || a.Kluster != nil {
		t.Errorf("with the kluster action off: %s, %+v; want no part", w.Data, e)
	}

	on[ActionKluster], on[ActionChecks] = true, true
	w, e = call()
	a := decoded(w)
	if e != nil || a.Kluster == nil {
		t.Fatalf("deployed and checked at the head: %s, %+v; want the kluster part", w.Data, e)
	}
	k := a.Kluster
	if !k.Applies || !k.Passed || !k.ChecksOn || k.Namespace != "s-0001" || k.Head != head || k.Deploy == nil || k.Checks == nil {
		t.Fatalf("deployed and checked at the head: %+v", k)
	}
	if d := k.Deploy; d.Commit != head || d.Outcome != kluster.OutcomePassed || d.AskedBy != "agent-S-0001" || !d.EndedAt.Equal(ended) ||
		!d.Head.AtHead || !d.Head.Exact || !d.PassedAtHead || len(d.Steps) != 2 || d.Steps[1].Log != ".flai-cache/kluster/logs/s-0001/deploy.log" {
		t.Errorf("the deploy at the head: %+v", d)
	}
	if c := k.Checks; c.Commit != head || c.Outcome != kluster.OutcomePassed || c.Log != ".flai-cache/checks/S-0001.log" || !c.Head.AtHead || !c.PassedAtHead {
		t.Errorf("the checks run at the head: %+v", c)
	}

	record(kluster.Record{Story: "S-0001", Namespace: "s-0001", Commit: older, Outcome: kluster.OutcomeFailed, FailedStep: "deploy", ExitCode: 1, Error: "deploy exited 1",
		StartedAt: ended.Add(-time.Minute), EndedAt: ended, Steps: steps, AskedBy: "flai serve"})
	w, e = call()
	if a := decoded(w); e != nil || a.Kluster == nil || a.Kluster.Passed || a.Kluster.Checks != nil {
		t.Fatalf("a deploy that failed at an older commit: %s, %+v", w.Data, e)
	} else if d := a.Kluster.Deploy; d.Commit != older || d.Outcome != kluster.OutcomeFailed || d.FailedStep != "deploy" || d.Head.AtHead || d.PassedAtHead ||
		!slices.Equal(d.Head.Outside, []string{"flai/cmd/verify.go"}) || !strings.Contains(d.Head.Why, "outside design, docs, and wip") {
		t.Errorf("a deploy that failed at an older commit: %+v", d)
	}

	writeFile(filepath.Join(".flai-cache", "kluster", "deployments", "s-0001.json"), "{not json")
	w, e = call()
	if a := decoded(w); e != nil || a.Kluster != nil || len(w.Warnings) != 1 || !strings.Contains(w.Warnings[0], "no kluster evidence for S-0001") {
		t.Errorf("a record that cannot be read: %s, warnings %q, %+v; want no part and a warning", w.Data, w.Warnings, e)
	}

	writeFile("system-flow.yaml", string(plain)+"kluster:\n  config: kluster.yaml\n")
	w, e = call()
	if a := decoded(w); e != nil || a.Kluster != nil {
		t.Errorf("a kluster: block with no deploy: %s, %+v; want no part", w.Data, e)
	}

	writeFile(filepath.Join(".flai-cache", "verify", "S-0001.json"), "{not json")
	if _, e := call(); e == nil || !strings.Contains(e.Message, "delete it and verify again") {
		t.Errorf("a stored report flai cannot read: %+v", e)
	}
	if len(rec.runs) != 0 || len(journal) != 0 {
		t.Errorf("a read ran %d commands and journalled %+v", len(rec.runs), journal)
	}
}

// I-0384: after a sync moved a story's head, verify.status, which the review
// page's Verification row reads, answers the story's last report with moved,
// as it is from before the head moved, and running, the close-out job that
// runs at the new head and its step, rather than the old commit and its
// verdict alone; with no report, the story and the job. While the head cannot
// be read, the report is answered as before, with a warning, and once the job
// ended there is no running.
func TestVerifyStatusSaysTheReportIsFromBeforeTheHeadMovedAndTheCloseOutRunning(t *testing.T) {
	p := withDocs(t)
	host := Host{Enabled: func(string, string) bool { return false }, Record: func(Entry) {}}
	const head, older = "c0ffee000000000000000000000000000000beef", "0dd000000000000000000000000000000000c0de"
	git := queueGit{"rev-parse --verify --quiet refs/heads/story/S-0001^{commit}": head}
	was := verifyGit
	verifyGit = func(context.Context) execx.Runner { return git }
	t.Cleanup(func() { verifyGit = was })
	rec := &recorder{}
	call := func() Written {
		t.Helper()
		res, e := writeMethods(rec.run, time.Now, host)["verify.status"](context.Background(), p, json.RawMessage(`{"id":"S-0001"}`))
		if e != nil {
			t.Fatalf("verify.status: %+v", e)
		}
		w, _ := res.(Written)
		return w
	}
	type answered struct {
		Story     string             `json:"story"`
		Commit    string             `json:"commit"`
		StoppedAt string             `json:"stopped_at"`
		Moved     bool               `json:"moved"`
		Running   *closeout.Progress `json:"running"`
	}
	decoded := func(w Written) answered {
		t.Helper()
		var a answered
		if err := json.Unmarshal(w.Data, &a); err != nil {
			t.Fatalf("answer %s: %v", w.Data, err)
		}
		return a
	}

	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	started := time.Date(2026, 11, 15, 3, 0, 0, 0, time.UTC)
	job := closeout.Job{ID: "job-7", Story: "S-0001", By: "agent-S-0001", Started: started, Head: head}
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(closeout.LogPath(repo.CacheDir(), "S-0001"), []byte("close-out: flai verify S-0001 --message \"sync\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := closeout.Progress{ID: "job-7", Started: started, Head: head, Step: closeout.StepVerify}

	w := call()
	if a := decoded(w); a.Story != "S-0001" || a.Commit != "" || a.Moved || a.Running == nil || *a.Running != want ||
		!strings.Contains(string(w.Data), `"running":{"id":"job-7",`) || strings.Contains(string(w.Data), `"commit"`) {
		t.Errorf("no report while a close-out runs: %s; want the story and the job alone", w.Data)
	}

	// the report is from before the sync, stopped at sync at the old head
	if err := verify.SaveReport(repo, verify.Report{Story: "S-0001", Commit: older, Base: "main", RanAt: started.Add(-time.Hour), StoppedAt: "sync",
		Steps: []verify.Step{{Name: "sync", State: verify.Failed, DurationMS: 3}}}); err != nil {
		t.Fatal(err)
	}
	w = call()
	if a := decoded(w); a.Commit != older || a.StoppedAt != "sync" || !a.Moved || a.Running == nil || *a.Running != want || len(w.Warnings) != 0 {
		t.Errorf("a report from before the head moved: %s, warnings %q; want moved and the job running at the head", w.Data, w.Warnings)
	}
	if !strings.Contains(string(w.Data), `"moved":true`) || !strings.Contains(string(w.Data), `"running":{"id":"job-7","started":"2026-11-15T03:00:00Z","head":"`+head+`","step":"flai verify"}`) {
		t.Errorf("the answer must carry moved and running: %s", w.Data)
	}

	verifyGit = func(context.Context) execx.Runner { return queueGit{} }
	w = call()
	if a := decoded(w); a.Commit != older || a.Moved || a.Running == nil || len(w.Warnings) != 1 || !strings.Contains(w.Warnings[0], "cannot tell whether S-0001's last verify is from before its head moved") {
		t.Errorf("a head that cannot be read: %s, warnings %q; want the report as before and a warning", w.Data, w.Warnings)
	}
	verifyGit = func(context.Context) execx.Runner { return git }

	code := 0
	job.Ended, job.ExitCode, job.Commit = started.Add(time.Minute), &code, head
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	if a := decoded(call()); !a.Moved || a.Running != nil {
		t.Errorf("once the job ended: moved %v, running %+v; want moved and no job", a.Moved, a.Running)
	}
	if len(rec.runs) != 0 {
		t.Errorf("a read ran %d commands", len(rec.runs))
	}
}

// S-0814: verify.status answers, beside the report's own fields, its tiers
// by suite, the moves out of the story's state that need suites, and the
// suites those need that have not passed at the branch's head, each left
// out when empty, on a board that renames review and adds testing, read
// from the project's workflow file. With no report it answers null as
// before, and once the head moves every suite passed at another head.
func TestVerifyStatusAnswersTheReportsSuitesAtTheHead(t *testing.T) {
	repo := verifySuitesProject(t, verifySuitesFlow, "in-progress")
	board := filepath.Join(repo.Root, filepath.FromSlash(workflow.Rel("design")))
	if err := os.MkdirAll(filepath.Dir(board), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(board, []byte(verifySuitesFlow), 0o644); err != nil {
		t.Fatal(err)
	}
	p := channel.Project{Key: "harbour", Name: "Harbour", Root: repo.Root}
	host := Host{Enabled: func(string, string) bool { return false }, Record: func(Entry) {}}
	git := queueGit{"rev-parse --verify --quiet refs/heads/story/S-0001^{commit}": verifySuitesHead}
	was := verifyGit
	verifyGit = func(context.Context) execx.Runner { return git }
	t.Cleanup(func() { verifyGit = was })
	call := func() Written {
		t.Helper()
		res, e := writeMethods((&recorder{}).run, time.Now, host)["verify.status"](context.Background(), p, json.RawMessage(`{"id":"S-0001"}`))
		if e != nil {
			t.Fatalf("verify.status: %+v", e)
		}
		w, _ := res.(Written)
		if len(w.Warnings) != 0 {
			t.Errorf("verify.status warned %q", w.Warnings)
		}
		return w
	}
	type answered struct {
		Story      string                `json:"story"`
		Commit     string                `json:"commit"`
		Passed     bool                  `json:"passed"`
		Steps      []verify.Step         `json:"steps"`
		Moved      bool                  `json:"moved"`
		SuiteTiers []verifySuiteTiers    `json:"suite_tiers"`
		Next       []verifyMoveSuites    `json:"next"`
		Unpassed   []verifySuiteUnpassed `json:"unpassed"`
	}
	decoded := func(w Written) answered {
		t.Helper()
		var a answered
		if err := json.Unmarshal(w.Data, &a); err != nil {
			t.Fatalf("answer %s: %v", w.Data, err)
		}
		return a
	}

	if w := call(); string(w.Data) != "null" {
		t.Errorf("no report: %s, want null", w.Data)
	}

	rep := verifySuitesReport(verifySuitesHead, t0, []string{"gofmt", "vet", "go-test"})
	if err := verify.SaveReport(repo, rep); err != nil {
		t.Fatal(err)
	}
	verifySuitesKeep(t, repo, rep)
	w := call()
	a := decoded(w)
	if a.Story != "S-0001" || a.Commit != verifySuitesHead || !a.Passed || len(a.Steps) != 4 || a.Moved {
		t.Errorf("the report's own fields: %s", w.Data)
	}
	for _, want := range []string{
		`"suite_tiers":[{"name":"static","tiers":["gofmt","vet"],"passed":true,"at":"` + verifySuitesHead + `"},{"name":"behavior","tiers":["go-test"],"passed":true,"at":"` + verifySuitesHead + `"}]`,
		`"next":[{"to":"testing","severity":"warn","suites":["static","behavior"]}]`,
	} {
		if !strings.Contains(string(w.Data), want) {
			t.Errorf("the answer %s lacks %s", w.Data, want)
		}
	}
	if strings.Contains(string(w.Data), `"unpassed"`) {
		t.Errorf("every suite passed at the head, yet the answer names some unpassed: %s", w.Data)
	}

	const moved = "feed000000000000000000000000000000000000"
	git["rev-parse --verify --quiet refs/heads/story/S-0001^{commit}"] = moved
	a = decoded(call())
	want := []verifySuiteUnpassed{
		{Name: "static", Why: verifySuitePassedElsewhere, At: verifySuitesHead},
		{Name: "behavior", Why: verifySuitePassedElsewhere, At: verifySuitesHead},
	}
	if !a.Moved || !reflect.DeepEqual(a.Unpassed, want) {
		t.Errorf("the head moved: moved %v, unpassed %+v, want %+v", a.Moved, a.Unpassed, want)
	}
}

// S-0081: dashboard.restart, dashboard.upgrade, and dashboard.stop can each
// end the very WebSocket connection their own request arrived on (a restart
// or a successful upgrade stops the container answering it; a stop does
// when it is the last project). Found live: the connection dying cancelled
// the request's context, which exec.CommandContext turned into a SIGINT to
// the flai subprocess mid-restart, killing it between "stop the old
// container" and "start the new one" and leaving nothing running at all.
// These specs, and checks.run since S-0082 (a browser closing the review
// page mid-run must not kill it either), run with their own background
// context instead.
func TestADetachedWriteSurvivesItsOwnConnectionDying(t *testing.T) {
	p := withDocs(t)
	calls := map[string]string{}
	for _, name := range []string{"dashboard.restart", "dashboard.upgrade", "dashboard.stop", "checks.run", "test.run", "verify.run", "host.process", "host.upgrade", "host.autostart", "host.prune", "upgrade.start", "upgrade.finish", "usage.measure"} {
		calls[name] = good[name].params
	}
	// S-0298: an upgrade to a chosen release is as detached as one to the newest.
	calls["host.upgrade to a chosen version"] = `{"version":"1.2.0",` + rid + `}`
	calls["dashboard.upgrade to a chosen tag"] = `{"tag":"0.4.0",` + rid + `}`
	for call, params := range calls {
		name, _, _ := strings.Cut(call, " ")
		t.Run(call, func(t *testing.T) {
			parentCtx, cancelParent := context.WithCancel(context.Background())
			t.Cleanup(cancelParent)
			var sawCtx context.Context
			run := func(ctx context.Context, r Run) (Ran, error) {
				sawCtx = ctx
				cancelParent() // the request's own connection dies, as a real restart's does
				if ctx.Err() != nil {
					t.Fatal("the command's context was already cancelled by the connection dying mid-run")
				}
				return Ran{Stdout: []byte(`{"container":"flaiover"}`)}, nil
			}
			if _, e := writeMethods(run, time.Now, hostFor(name))[name](parentCtx, p, json.RawMessage(params)); e != nil {
				t.Fatalf("%s: %+v", call, e)
			}
			// The real assertion already happened inside run, live, the moment
			// the connection died: ctx.Err() was nil there, or the test failed
			// with t.Fatal above. sawCtx is checked here only for identity —
			// checking Err() this late would just see the method's own,
			// entirely normal, deferred cancel of its own context on return,
			// which happens whether or not the connection ever died.
			if sawCtx == nil {
				t.Fatal("run was never called")
			}
			if sawCtx == parentCtx {
				t.Errorf("%s: ran with the request's own context, not a detached one", call)
			}
		})
	}
}

// S-0298: the published flai and dashboard releases are reads, answered as
// flai lists them, with no host action, request ID, or journal entry.
func TestTheVersionsReadsAnswerTheReleaseLists(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	host := Host{Record: func(e Entry) { journal = append(journal, e) }}
	for name, list := range map[string]string{
		"host.versions": `[{"version":"1.2.0","tag":"flai/v1.2.0","published":"2026-10-01T09:00:00Z","installed":true,"latest":true},` +
			`{"version":"1.1.0","tag":"flai/v1.1.0","installed":false,"latest":false,"below_minimum":[{"project":"Here","minimum":"1.2.0"}]}]`,
		"dashboard.versions": `[{"version":"0.4.0","tag":"flaiover/v0.4.0","running":false,"configured":false,"latest":true},` +
			`{"version":"0.3.0","tag":"flaiover/v0.3.0","running":true,"configured":false,"latest":false}]`,
	} {
		rec := &recorder{ran: Ran{Stdout: []byte(list)}}
		res, e := writeMethods(rec.run, time.Now, host)[name](context.Background(), p, json.RawMessage(`{}`))
		if e != nil {
			t.Fatalf("%s: %+v", name, e)
		}
		if w := res.(Written); string(w.Data) != list {
			t.Errorf("%s answered %s, want %s", name, w.Data, list)
		}
	}
	if len(journal) != 0 {
		t.Errorf("a read is journalled: %+v", journal)
	}
}

// S-0298, ADR-0117 §3: an upgrade may name a release, a bare X.Y.Z, which
// reaches flai as its flag, the dashboard's always with --published so that
// flai refuses one that is not published; without one it is the command it
// always was.
func TestAnUpgradeRunsTheReleaseAskedFor(t *testing.T) {
	p := withDocs(t)
	for _, c := range []struct{ name, params, args string }{
		{"host.upgrade", `{"version":"1.2.0",` + rid + `}`, "host upgrade --version=1.2.0 --json"},
		{"host.upgrade", `{"version":"10.0.12",` + rid + `}`, "host upgrade --version=10.0.12 --json"},
		{"host.upgrade", `{"version":"",` + rid + `}`, "host upgrade --json"},
		{"dashboard.upgrade", `{"tag":"0.4.0",` + rid + `}`, "dashboard upgrade --published --tag=0.4.0 --json"},
		{"dashboard.upgrade", `{"tag":"",` + rid + `}`, "dashboard upgrade --json"},
	} {
		rec := &recorder{ran: Ran{Stdout: []byte(`{"ok":true}`)}}
		if _, e := writeMethods(rec.run, time.Now, hostFor(c.name))[c.name](context.Background(), p, json.RawMessage(c.params)); e != nil {
			t.Errorf("%s %s: %+v", c.name, c.params, e)
			continue
		}
		if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != c.args {
			t.Errorf("%s %s ran %v, want %q", c.name, c.params, rec.runs, c.args)
		}
	}
}

// S-0986, ADR-0390 §9: host.autostart runs flai host autostart enable or
// disable as enabled says, journalled under the host action with what it
// did; a missing or non-boolean enabled is invalid params, and the host
// action off is refused, each before anything runs.
func TestHostAutostartEnablesOrDisablesTheServiceUnderTheHostAction(t *testing.T) {
	p := withDocs(t)
	const name = "host.autostart"
	on := true
	var journal []Entry
	host := Host{
		Enabled: func(action, _ string) bool { return on && action == ActionHost },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	for i, c := range []struct{ enabled, args, said string }{
		{"true", "host autostart enable --json", "autostart enable"},
		{"false", "host autostart disable --json", "autostart disable"},
	} {
		journal = nil
		rec := &recorder{ran: Ran{Stdout: []byte(`{"installed":true}`)}}
		params := fmt.Sprintf(`{"enabled":%s,"request_id":"req-0000000%d"}`, c.enabled, i+1)
		if _, e := writeMethods(rec.run, time.Now, host)[name](context.Background(), p, json.RawMessage(params)); e != nil {
			t.Fatalf("enabled %s: %+v", c.enabled, e)
		}
		if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != c.args {
			t.Errorf("enabled %s ran %v, want %q", c.enabled, rec.runs, c.args)
		}
		if len(journal) != 1 || journal[0].Action != ActionHost || journal[0].Outcome != "done" || journal[0].Detail != c.said {
			t.Errorf("enabled %s journalled %+v, want done under %s with %q", c.enabled, journal, ActionHost, c.said)
		}
	}
	for _, params := range []string{`{` + rid + `}`, `{"enabled":null,` + rid + `}`, `{"enabled":"true",` + rid + `}`, `{"enabled":1,` + rid + `}`, `{"enabled":[true],` + rid + `}`} {
		rec := &recorder{}
		_, e := writeMethods(rec.run, time.Now, host)[name](context.Background(), p, json.RawMessage(params))
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "enabled") || len(rec.runs) != 0 {
			t.Errorf("%s: error %+v, ran %d command(s)", params, e, len(rec.runs))
		}
	}
	on, journal = false, nil
	rec := &recorder{}
	_, e := writeMethods(rec.run, time.Now, host)[name](context.Background(), p, json.RawMessage(`{"enabled":true,`+rid+`}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, EnableCommand(ActionHost)) || len(rec.runs) != 0 {
		t.Errorf("with the host action off: error %+v, ran %d command(s)", e, len(rec.runs))
	}
	if len(journal) != 1 || journal[0].Outcome != "disabled" || journal[0].Action != ActionHost {
		t.Errorf("the refusal is journalled as disabled: %+v", journal)
	}
}

// S-0983, ADR-0393 §6, I-0495: host.prune_list runs flai host prune
// --dry-run under no host action, unjournalled; host.prune runs flai host
// prune under the host action, refused and journalled as disabled while it is
// off. An item not removed exits 1 with the report printed, and the caller
// gets that report, each item's error in it, not a bare failure; an exit 1
// with no report is the failure it says.
func TestHostPruneListsUnderNoActionAndRemovesUnderTheHostAction(t *testing.T) {
	p := withDocs(t)
	on := false
	var journal []Entry
	host := Host{
		Enabled: func(action, _ string) bool { return on && action == ActionHost },
		Record:  func(e Entry) { journal = append(journal, e) },
	}
	const listed = `{"dry_run":true,"items":[{"kind":"agent-image","id":"sha256:aa","names":["flai-agent-go:1.0.0"],"size":2000}],"size":2000,"removed":0,"failed":0}`
	rec := &recorder{ran: Ran{Stdout: []byte(listed)}}
	res, e := writeMethods(rec.run, time.Now, host)["host.prune_list"](context.Background(), p, json.RawMessage(`{}`))
	if e != nil {
		t.Fatalf("host.prune_list with the host action off: %+v", e)
	}
	if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "host prune --dry-run --json" {
		t.Errorf("host.prune_list ran %v, want host prune --dry-run --json", rec.runs)
	}
	if w := res.(Written); string(w.Data) != listed {
		t.Errorf("host.prune_list answered %s, want %s", w.Data, listed)
	}
	if len(journal) != 0 {
		t.Errorf("a read is journalled: %+v", journal)
	}

	rec = &recorder{}
	_, e = writeMethods(rec.run, time.Now, host)["host.prune"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000001"}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, EnableCommand(ActionHost)) || len(rec.runs) != 0 {
		t.Errorf("host.prune with the host action off: error %+v, ran %d command(s)", e, len(rec.runs))
	}
	if len(journal) != 1 || journal[0].Outcome != "disabled" || journal[0].Action != ActionHost {
		t.Errorf("the refusal is journalled as disabled: %+v", journal)
	}

	on = true
	for i, c := range []struct {
		name, report, said string
		exit               int
	}{
		{"all removed", `{"dry_run":false,"items":[{"kind":"cache-folder","path":"/p/.flai-cache/agents/S-0001","project":"p","story":"S-0001","story_status":"done","size":10,"removed":true}],"size":10,"removed":1,"failed":0}`, "removed 1 of 1 items", 0},
		{"nothing to remove", `{"dry_run":false,"items":[],"size":0,"removed":0,"failed":0}`, "nothing to remove", 0},
		{"one refused", `{"dry_run":false,"items":[{"kind":"flaiover-image","id":"sha256:bb","size":5,"removed":false,"error":"image is in use by a container"},{"kind":"cache-folder","path":"/p/.flai-cache/agents/S-0002","size":1,"removed":true}],"size":6,"removed":1,"failed":1}`,
			"removed 1 of 2 items; 1 not removed, the first because image is in use by a container", 1},
	} {
		journal = nil
		rec := &recorder{ran: Ran{Stdout: []byte(c.report), Exit: c.exit}}
		params := fmt.Sprintf(`{"request_id":"req-0000001%d"}`, i)
		res, e := writeMethods(rec.run, time.Now, host)["host.prune"](context.Background(), p, json.RawMessage(params))
		if e != nil {
			t.Fatalf("%s: %+v", c.name, e)
		}
		if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "host prune --json" {
			t.Errorf("%s: ran %v, want host prune --json", c.name, rec.runs)
		}
		if w := res.(Written); string(w.Data) != c.report {
			t.Errorf("%s: answered %s, want the report %s", c.name, w.Data, c.report)
		}
		if len(journal) != 1 || journal[0].Action != ActionHost || journal[0].Outcome != "done" || journal[0].Detail != c.said {
			t.Errorf("%s: journalled %+v, want done under %s with %q", c.name, journal, ActionHost, c.said)
		}
	}

	rec = &recorder{ran: Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "msg": "docker is not running"}}}}
	_, e = writeMethods(rec.run, time.Now, host)["host.prune"](context.Background(), p, json.RawMessage(`{"request_id":"req-00000020"}`))
	if e == nil || !strings.Contains(e.Message, "docker is not running") {
		t.Errorf("an exit 1 with no report: error %+v, want the failure flai gave", e)
	}
}

// S-0298, ADR-0117 §3: a release that is not a bare X.Y.Z is invalid params,
// refused before anything runs, though the host action is on; nothing the
// dashboard sends names an image.
func TestAnUpgradeRefusesWhatIsNotABareRelease(t *testing.T) {
	p := withDocs(t)
	for name, field := range map[string]string{"host.upgrade": "version", "dashboard.upgrade": "tag"} {
		for _, v := range []string{`"v1.2.0"`, `"1.2"`, `"1.2.0.1"`, `"1.2.0-rc.1"`, `"1.2.0+build"`, `"01.2.0"`, `"1.02.0"`, `" 1.2.0"`, `"latest"`,
			`"--image=evil"`, `"1.2.0 --image=evil"`, `"ghcr.io/evil/flaiover:1.2.0"`, `1.2`, `["1.2.0"]`} {
			params := `{"` + field + `":` + v + `,` + rid + `}`
			rec := &recorder{}
			_, e := writeMethods(rec.run, time.Now, hostFor(name))[name](context.Background(), p, json.RawMessage(params))
			if e == nil || e.Code != channel.CodeInvalidParams || len(rec.runs) != 0 {
				t.Errorf("%s %s: error %+v, ran %d command(s)", name, params, e, len(rec.runs))
			}
		}
		params := `{"` + field + `":"1.2.0-rc.1",` + rid + `}`
		if _, e := writeMethods((&recorder{}).run, time.Now, hostFor(name))[name](context.Background(), p, json.RawMessage(params)); e == nil || !strings.Contains(e.Message, field) || !strings.Contains(e.Message, "X.Y.Z") {
			t.Errorf("%s: the refusal does not say what to give: %+v", name, e)
		}
	}
	// the other upgrade's field is refused, not ignored into the newest or
	// the configured release
	for name, params := range map[string]string{"host.upgrade": `{"tag":"1.2.0",` + rid + `}`, "dashboard.upgrade": `{"version":"1.2.0",` + rid + `}`} {
		rec := &recorder{}
		_, e := writeMethods(rec.run, time.Now, hostFor(name))[name](context.Background(), p, json.RawMessage(params))
		if e == nil || e.Code != channel.CodeInvalidParams || len(rec.runs) != 0 {
			t.Errorf("%s %s: error %+v, ran %d command(s)", name, params, e, len(rec.runs))
		}
	}
}

// S-0298: the journal names the release an upgrade asked for, or that it
// asked for the newest flai or the configured dashboard.
func TestTheJournalNamesTheReleaseAnUpgradeAskedFor(t *testing.T) {
	p := withDocs(t)
	for _, c := range []struct{ name, params, answer, detail string }{
		{"host.upgrade", `{"version":"1.1.0",` + rid + `}`, `{"restarting":true,"upgrade":{"previous":"1.2.0","installed":"1.1.0","tag":"flai/v1.1.0"}}`,
			"installed flai 1.1.0, as asked, over 1.2.0; the host restarts on it"},
		{"host.upgrade", `{` + rid + `}`, `{"restarting":true,"upgrade":{"previous":"1.1.0","installed":"1.2.0","tag":"flai/v1.2.0"}}`,
			"installed the newest flai, 1.2.0, over 1.1.0; the host restarts on it"},
		{"host.upgrade", `{` + rid + `}`, `{"restarting":false,"upgrade":{"current":"1.2.0","latest":"1.2.0","up_to_date":true}}`,
			"flai 1.2.0 is the latest"},
		{"dashboard.upgrade", `{"tag":"0.3.0",` + rid + `}`, `{"container":"flaiover","outcome":"upgraded","from":"ghcr.io/bytepunx/flaiover:latest","to":"ghcr.io/bytepunx/flaiover:0.3.0"}`,
			"upgraded flaiover from ghcr.io/bytepunx/flaiover:latest to ghcr.io/bytepunx/flaiover:0.3.0, release 0.3.0, as asked"},
		{"dashboard.upgrade", `{"tag":"0.3.0",` + rid + `}`, `{"container":"flaiover","outcome":"up-to-date","to":"ghcr.io/bytepunx/flaiover:0.3.0"}`,
			"flaiover already running ghcr.io/bytepunx/flaiover:0.3.0, release 0.3.0, as asked"},
		{"dashboard.upgrade", `{` + rid + `}`, `{"container":"flaiover","outcome":"started","to":"ghcr.io/bytepunx/flaiover:latest"}`,
			"started flaiover (ghcr.io/bytepunx/flaiover:latest), the configured release"},
	} {
		var journal []Entry
		h := hostFor(c.name)
		h.Record = func(e Entry) { journal = append(journal, e) }
		rec := &recorder{ran: Ran{Stdout: []byte(c.answer)}}
		if _, e := writeMethods(rec.run, time.Now, h)[c.name](context.Background(), p, json.RawMessage(c.params)); e != nil {
			t.Fatalf("%s %s: %+v", c.name, c.params, e)
		}
		if len(journal) != 1 || journal[0].Outcome != "done" || journal[0].Detail != c.detail {
			t.Errorf("%s %s journalled %+v, want %q", c.name, c.params, journal, c.detail)
		}
	}
	// A refusal is journalled as flai gave it, which names the release.
	refusal := "resolve flai 1.3.0: o/r has no published release tagged flai/v1.3.0; published are 1.2.0, 1.1.0: choose one of them, or give no version for the newest"
	var journal []Entry
	h := hostFor("host.upgrade")
	h.Record = func(e Entry) { journal = append(journal, e) }
	rec := &recorder{ran: Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": refusal}}}}
	if _, e := writeMethods(rec.run, time.Now, h)["host.upgrade"](context.Background(), p, json.RawMessage(`{"version":"1.3.0",`+rid+`}`)); e == nil {
		t.Fatal("an unpublished release was not refused")
	}
	if len(journal) != 1 || journal[0].Outcome != "failed" || journal[0].Detail != refusal {
		t.Errorf("the refusal journalled %+v", journal)
	}
}

// detachedWrites are the methods whose record outlives flai serve (S-0109),
// the usage measure's among them (S-1044).
func detachedWrites() []string {
	var out []string
	table := specs()
	maps.Copy(table, usageSpecs())
	for name, sp := range table {
		if sp.detachTimeout > 0 && !sp.reads {
			out = append(out, name)
		}
	}
	return out
}

// withRecords is the host for a method, keeping its records where the test
// can read them, as a file beside flai serve's state would.
func withRecords(name string, kept map[string]Request) Host {
	h := hostFor(name)
	h.Requests = func(change func(map[string]Request)) error { change(kept); return nil }
	return h
}

// S-0109: a detached write is recorded before it acts, and its outcome when
// it ends.
func TestADetachedWriteIsRecordedBeforeItActs(t *testing.T) {
	p := withDocs(t)
	if len(detachedWrites()) < 6 {
		t.Fatalf("detached writes: %v", detachedWrites())
	}
	for _, name := range detachedWrites() {
		kept := map[string]Request{}
		key := p.Root + "|" + name + "|req-00000001"
		run := func(context.Context, Run) (Ran, error) {
			if r, ok := kept[key]; !ok || r.Done || r.PID != os.Getpid() {
				t.Errorf("%s acted before it was recorded as started: %+v", name, kept)
			}
			return Ran{Stdout: []byte(`{"n":1}`)}, nil
		}
		if _, e := writeMethods(run, time.Now, withRecords(name, kept))[name](context.Background(), p, json.RawMessage(good[name].params)); e != nil {
			t.Fatalf("%s: %+v", name, e)
		}
		if r := kept[key]; !r.Done || r.Result == nil || string(r.Result.Data) != `{"n":1}` {
			t.Errorf("%s: the outcome is not recorded: %+v", name, r)
		}
	}
}

// S-0109, found live in S-0107: a serve restart asked for from the dashboard
// ran twice, because the serve that took it ended before recording it and
// the next serve acted on the dashboard's repeat.
func TestARepeatAfterServeWentAwayIsAnsweredNotDone(t *testing.T) {
	p := withDocs(t)
	now := time.Date(2026, 9, 24, 7, 0, 0, 0, time.UTC)
	for _, name := range detachedWrites() {
		kept := map[string]Request{}
		ran := 0
		run := func(context.Context, Run) (Ran, error) { ran++; return Ran{Stdout: []byte(`{"n":1}`)}, nil }
		// The serve that took it recorded it as started, and ended.
		gone := os.Getpid() + 1
		kept[p.Root+"|"+name+"|req-00000001"] = Request{Started: now, PID: gone, Until: now.Add(time.Hour)}
		// The next serve is asked again.
		res, e := writeMethods(run, func() time.Time { return now.Add(time.Second) }, withRecords(name, kept))[name](context.Background(), p, json.RawMessage(good[name].params))
		if e != nil || ran != 0 {
			t.Fatalf("%s: ran %d times; %+v", name, ran, e)
		}
		w := res.(Written)
		if string(w.Data) != `{"repeat":{"request_id":"req-00000001","started":"2026-09-24T07:00:00Z","under_way":false}}` || len(w.Warnings) != 1 || !strings.Contains(w.Warnings[0], "not done again") {
			t.Errorf("%s answered %s %v", name, w.Data, w.Warnings)
		}
	}
}

// A repeat that arrives while the write is still running here is told it is
// under way, and a repeat after it ended gets its answer, from the next
// serve too.
func TestARepeatOfADetachedWriteUnderWayOrDone(t *testing.T) {
	p := withDocs(t)
	const name = "host.upgrade"
	kept := map[string]Request{}
	var mu sync.Mutex
	h := hostFor(name)
	h.Requests = func(change func(map[string]Request)) error { mu.Lock(); defer mu.Unlock(); change(kept); return nil }
	started, release := make(chan struct{}), make(chan struct{})
	ran := 0
	run := func(context.Context, Run) (Ran, error) {
		ran++
		close(started)
		<-release
		return Ran{Stdout: []byte(`{"restarting":true}`)}, nil
	}
	m := writeMethods(run, time.Now, h)[name]
	done := make(chan any)
	go func() {
		res, _ := m(context.Background(), p, json.RawMessage(good[name].params))
		done <- res
	}()
	<-started
	res, e := m(context.Background(), p, json.RawMessage(good[name].params))
	if w, ok := res.(Written); e != nil || !ok || !strings.Contains(string(w.Data), `"under_way":true`) {
		t.Errorf("while under way: %#v %+v", res, e)
	}
	close(release)
	first := <-done
	again, e := writeMethods(run, time.Now, h)[name](context.Background(), p, json.RawMessage(good[name].params))
	if e != nil || ran != 1 || string(again.(Written).Data) != string(first.(Written).Data) {
		t.Errorf("after it ended, from the next serve: ran %d, %#v %+v", ran, again, e)
	}
}

// A detached write whose record cannot be written is refused, not done
// unrecorded.
func TestADetachedWriteThatCannotBeRecordedIsNotDone(t *testing.T) {
	p := withDocs(t)
	for _, name := range detachedWrites() {
		h := hostFor(name)
		h.Requests = func(func(map[string]Request)) error { return errors.New("disk full") }
		rec := &recorder{}
		_, e := writeMethods(rec.run, time.Now, h)[name](context.Background(), p, json.RawMessage(good[name].params))
		if e == nil || e.Code != channel.CodeInternal || !strings.Contains(e.Message, "disk full") || len(rec.runs) != 0 {
			t.Errorf("%s: %+v, ran %d", name, e, len(rec.runs))
		}
	}
}

// A method with no detachTimeout keeps the old behavior: its exec context is
// the request's own, so a connection dying mid-run does cancel it. This
// guards against detaching everything by accident.
func TestAnOrdinaryWriteIsStillCancelledWithItsConnection(t *testing.T) {
	p := withDocs(t)
	parentCtx, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()
	var sawCtx context.Context
	run := func(ctx context.Context, r Run) (Ran, error) {
		sawCtx = ctx
		cancelParent()
		return Ran{Stdout: []byte(`{"id":"S-0001"}`)}, nil
	}
	if _, e := writeMethods(run, time.Now, Host{})["item.move"](parentCtx, p, json.RawMessage(good["item.move"].params)); e != nil {
		t.Fatalf("item.move: %+v", e)
	}
	if sawCtx.Err() == nil {
		t.Error("an ordinary write's exec context should be the request's own and so get cancelled with it")
	}
}

// S-0103: the dashboard's agent reaches flai as flags, checked first, since
// each value becomes an argument.
func TestTheAgentReachesFlaiAsFlags(t *testing.T) {
	p := channel.Project{Key: "harbour", Root: "/p"}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"ok":true}`)}}
	m := writeMethods(rec.run, time.Now, Host{})
	run := func(name, params string) ([]string, *channel.Error) {
		n := len(rec.runs)
		_, e := m[name](context.Background(), p, json.RawMessage(params))
		if len(rec.runs) == n {
			return nil, e
		}
		return rec.runs[len(rec.runs)-1].Args, e
	}
	args, e := run("item.new", `{"type":"story","title":"T","body":"b","request_id":"req-00000001","agent":{"harness":"claude-code","model":"claude-opus-5-5","provider":"","config":{"effort":"high"}}}`)
	joined := strings.Join(args, " ")
	if e != nil || !strings.Contains(joined, "--harness=claude-code --model=claude-opus-5-5 --agent-config=effort=high") || strings.Contains(joined, "provider") {
		t.Errorf("item.new: %v %s", e, joined)
	}
	// ADR-0369: an agent's provider is retired, refused naming the harness setting
	if _, e := run("item.new", `{"type":"story","title":"T","body":"b","request_id":"req-00000009","agent":{"harness":"claude-code","provider":"litellm"}}`); e == nil || e.Code != channel.CodeInvalidParams ||
		!strings.Contains(e.Message, "agent.provider litellm: an agent's provider is retired (ADR-0369)") || !strings.Contains(e.Message, "flai serve agent harness claude-code --api <api>") {
		t.Errorf("item.new with a provider: %+v", e)
	}
	if _, e := run("item.new", `{"type":"epic","title":"T","body":"b","request_id":"req-00000002","agent":{"model":"x"}}`); e == nil {
		t.Error("an epic was given an agent")
	}
	if _, e := run("item.new", `{"type":"story","title":"T","body":"b","request_id":"req-00000003","agent":{"harness":"--rm -rf /"}}`); e == nil {
		t.Error("a harness that reads as a flag reached a command line")
	}
	if _, e := run("item.new", `{"type":"story","title":"T","body":"b","request_id":"req-00000008","agent":{"provider":"--help"}}`); e == nil {
		t.Error("an invalid provider reached a command line")
	}
	hash := strings.Repeat("a", 64)
	if _, e := run("item.edit", `{"id":"S-0001","hash":"`+hash+`","request_id":"req-00000010","agent":{"model":"claude-sonnet-5","provider":"openrouter"}}`); e == nil || !strings.Contains(e.Message, "an agent's provider is retired") {
		t.Errorf("item.edit with a provider: %+v", e)
	}
	args, e = run("item.edit", `{"id":"S-0001","hash":"`+hash+`","request_id":"req-00000004","agent":{"model":"claude-sonnet-5"}}`)
	if e != nil || !strings.HasSuffix(strings.Join(args, " "), "--clear-agent --model=claude-sonnet-5 --json") {
		t.Errorf("item.edit replaces: %v %v", e, args)
	}
	args, e = run("item.edit", `{"id":"S-0001","hash":"`+hash+`","request_id":"req-00000005","agent":null}`)
	if e != nil || !strings.HasSuffix(strings.Join(args, " "), "--clear-agent --json") {
		t.Errorf("item.edit clears: %v %v", e, args)
	}
	args, _ = run("item.edit", `{"id":"S-0001","hash":"`+hash+`","request_id":"req-00000006","title":"New"}`)
	if strings.Contains(strings.Join(args, " "), "agent") {
		t.Errorf("an edit without agent touched it: %v", args)
	}
	// S-0189: roles reach flai as role flags, so a save from the dashboard
	// keeps them
	args, e = run("item.edit", `{"id":"S-0001","hash":"`+hash+`","request_id":"req-00000007","agent":{"model":"m","roles":{"verify":{"model":"sonnet","config":{"effort":"medium"}},"explore":{"harness":"claude-code"}}}}`)
	if e != nil || !strings.Contains(strings.Join(args, " "), "--clear-agent --model=m --role-harness=explore=claude-code --role-model=verify=sonnet --role-config=verify.effort=medium") {
		t.Errorf("item.edit with roles: %v %v", e, args)
	}
	for _, bad := range []string{`{"verify":{}}`, `{"Verify":{"model":"m"}}`, `{"verify":{"config":{"k":" "}}}`} {
		if _, e := run("item.new", `{"type":"story","title":"T","body":"b","request_id":"req-00000009","agent":{"roles":`+bad+`}}`); e == nil {
			t.Errorf("an invalid role reached a command line: %s", bad)
		}
	}
}

// S-0118: a restart that flai queued for want of room is journalled as queued,
// not as a start with no process.
func TestAnAgentRestartThatWasQueuedIsJournalledAsQueued(t *testing.T) {
	describe := describeAgentNow("restarted", "")
	if _, detail := describe(Written{Data: json.RawMessage(`{"story":"S-0001","agent":"agent-S-0001","queued":"2026-09-26T03:00:00Z"}`)}, nil); detail != "queued another agent for S-0001 until there is room" {
		t.Errorf("queued: %q", detail)
	}
	if _, detail := describe(Written{Data: json.RawMessage(`{"story":"S-0001","agent":"agent-S-0001","command":"claude","pid":42}`)}, nil); detail != "restarted claude for S-0001 as agent-S-0001 (pid 42)" {
		t.Errorf("started: %q", detail)
	}
	commit := describeAgentNow("started", " to commit what its worktree holds")
	if _, detail := commit(Written{Data: json.RawMessage(`{"story":"S-0001","agent":"agent-S-0001","command":"claude","pid":42}`)}, nil); detail != "started claude for S-0001 as agent-S-0001 to commit what its worktree holds (pid 42)" {
		t.Errorf("commit: %q", detail)
	}
}

// S-0199: the planning data reaches flai as flags: draft on a new story,
// each cost of delay and forecast key on an edit (an empty value removes
// it), the clears, and finalize on a move to ready as --yes.
func TestPlanningDataReachesFlaiAsFlags(t *testing.T) {
	p := channel.Project{Key: "harbour", Root: "/p"}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"ok":true}`)}}
	m := writeMethods(rec.run, time.Now, Host{})
	n := 0
	run := func(name, params string) (string, *channel.Error) {
		n++
		before := len(rec.runs)
		_, e := m[name](context.Background(), p, json.RawMessage(strings.Replace(params, "{", fmt.Sprintf(`{"request_id":"req-%08d",`, n), 1)))
		if len(rec.runs) == before {
			return "", e
		}
		return strings.Join(rec.runs[len(rec.runs)-1].Args, " "), e
	}
	if args, e := run("item.new", `{"type":"story","title":"T","body":"b","draft":true}`); e != nil || !strings.Contains(args, " --draft --body-stdin") {
		t.Errorf("a new draft: %v %s", e, args)
	}
	if args, _ := run("item.new", `{"type":"story","title":"T","body":"b"}`); strings.Contains(args, "draft") {
		t.Errorf("a story not a draft: %s", args)
	}
	edit := `{"id":"S-0001","hash":"` + strings.Repeat("a", 64) + `",`
	for params, want := range map[string]string{
		`"draft":true}`:  " --draft --json",
		`"draft":false}`: " --no-draft --json",
		`"cost_of_delay":{"revenue_per_week":"1200.5","penalty_per_week":"300","time_lost_per_cycle":" 4h ","value":"2000"}}`: " --revenue-per-week=1200.5 --penalty-per-week=300 --time-lost-per-cycle=4h --cost-of-delay-value=2000 --json",
		`"cost_of_delay":{"penalty_per_week":""}}`: " --penalty-per-week= --json",
		`"clear_cost_of_delay":true}`:              " --clear-cost-of-delay --json",
		`"forecast":{"duration":"6h","delivery":"2026-10-09T17:00:00Z","basis":"three  tasks\n like S-0185"}}`: " --forecast-duration=6h --forecast-delivery=2026-10-09T17:00:00Z --forecast-basis=three tasks like S-0185 --json",
		`"forecast":{"basis":""}}`: " --forecast-basis= --json",
		`"clear_forecast":true}`:   " --clear-forecast --json",
		`"draft":true,"clear_forecast":true,"cost_of_delay":{"value":"5"}}`: " --draft --clear-forecast --cost-of-delay-value=5 --json",
	} {
		if args, e := run("item.edit", edit+params); e != nil || !strings.HasSuffix(args, "--trailer="+Trailer+want) {
			t.Errorf("item.edit %s: %v %s", params, e, args)
		}
	}
	for _, params := range []string{`"cost_of_delay":{}}`, `"forecast":{}}`} {
		if _, e := run("item.edit", edit+params); e == nil || e.Message != "nothing to change" {
			t.Errorf("an empty block %s: %+v", params, e)
		}
	}
	if args, e := run("item.move", `{"id":"S-0001","to":"ready","finalize":true}`); e != nil || args != "move S-0001 ready --by=designer --yes --json" {
		t.Errorf("finalize: %v %s", e, args)
	}
	if args, _ := run("item.move", `{"id":"S-0001","to":"ready"}`); strings.Contains(args, "--yes") {
		t.Errorf("a move without finalize: %s", args)
	}
	if args, _ := run("item.move", `{"id":"S-0001","to":"in-progress","finalize":true}`); strings.Contains(args, "--yes") {
		t.Errorf("finalize on a move not to ready: %s", args)
	}
}

// S-0204: item.new passes the cost of delay inputs as flags, trimmed, with
// an absent or empty key left out, beside the owner the inputs are set by;
// the value is the planner's and is refused.
func TestItemNewPassesCostOfDelayInputs(t *testing.T) {
	p := channel.Project{Key: "harbour", Root: "/p"}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"ok":true}`)}}
	m := writeMethods(rec.run, time.Now, Host{})
	n := 0
	run := func(params string) (string, *channel.Error) {
		n++
		before := len(rec.runs)
		_, e := m["item.new"](context.Background(), p, json.RawMessage(strings.Replace(params, "{", fmt.Sprintf(`{"request_id":"req-%08d",`, n), 1)))
		if len(rec.runs) == before {
			return "", e
		}
		return strings.Join(rec.runs[len(rec.runs)-1].Args, " "), e
	}
	for params, want := range map[string]string{
		`{"type":"story","title":"T","body":"b","cost_of_delay":{"revenue_per_week":" 1200.5 ","penalty_per_week":"300","time_lost_per_cycle":"4h"}}`: "story new --nature=feature --owner=designer --revenue-per-week=1200.5 --penalty-per-week=300 --time-lost-per-cycle=4h --body-stdin",
		`{"type":"epic","title":"T","body":"b","cost_of_delay":{"revenue_per_week":"","penalty_per_week":"  ","time_lost_per_cycle":"2h"}}`:           "epic new --nature=feature --owner=designer --time-lost-per-cycle=2h --body-stdin",
		`{"type":"story","title":"T","body":"b","cost_of_delay":{}}`:                                                                                  "story new --nature=feature --owner=designer --body-stdin",
	} {
		if args, e := run(params); e != nil || !strings.HasPrefix(args, want) {
			t.Errorf("%s: %v %s", params, e, args)
		}
	}
	if args, e := run(`{"type":"story","title":"T","body":"b","cost_of_delay":{"revenue_per_week":"1","value":"9"}}`); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "the value is the planner's") || args != "" {
		t.Errorf("a value on create: %+v %s", e, args)
	}
	if args, e := run(`{"type":"task","title":"T","body":"b","cost_of_delay":{"revenue_per_week":"1"}}`); e == nil || args != "" {
		t.Errorf("a task: %+v %s", e, args)
	}
}

// S-0201: item.finalize runs flai edit --no-draft as the owner, committed
// as the dashboard's other edits are. What the edit leaves unchanged was not
// a draft, and is refused as a rule in so many words.
func TestItemFinalizeFinalizesADraftAndRefusesWhatIsNot(t *testing.T) {
	p := channel.Project{Key: "harbour", Root: "/p"}
	finalize := func(ran Ran, params string) (any, *channel.Error, string) {
		rec := &recorder{ran: ran}
		res, e := writeMethods(rec.run, time.Now, Host{})["item.finalize"](context.Background(), p, json.RawMessage(params))
		if len(rec.runs) == 0 {
			return res, e, ""
		}
		return res, e, strings.Join(rec.runs[0].Args, " ")
	}
	res, e, args := finalize(Ran{Stdout: []byte(`{"id":"S-0007","changed":["draft"],"committed":true}`)}, `{"id":"S-0007",`+rid+`}`)
	if e != nil || args != "edit S-0007 --no-draft --by=designer --autocommit --trailer="+Trailer+" --json" {
		t.Errorf("finalize: %+v %s", e, args)
	}
	if w, ok := res.(Written); !ok || !strings.Contains(string(w.Data), `"changed":["draft"]`) {
		t.Errorf("the answer: %#v", res)
	}
	_, e, _ = finalize(Ran{Stdout: []byte(`{"id":"S-0007","changed":[],"unchanged":true}`)}, `{"id":"S-0007",`+rid+`}`)
	if e == nil || e.Code != Rule || !strings.HasPrefix(e.Message, "S-0007 is not a draft: there is nothing to finalize") {
		t.Errorf("a story that is not a draft: %+v", e)
	}
	if _, e, args := finalize(Ran{}, `{"id":"E-0001",`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams || e.Message != "E-0001 is not a story" || args != "" {
		t.Errorf("an epic: %+v %s", e, args)
	}
	// what flai check refuses reaches the dashboard as flai said it
	refusal := Ran{Exit: 4, Stdout: []byte(`{"refused":{"findings":[{"rule":"item.front-matter"}]}}`), Events: []map[string]any{{"level": "FATAL", "err": "refused: flai check has 1 finding(s)"}}}
	if _, e, _ := finalize(refusal, `{"id":"S-0007",`+rid+`}`); e == nil || e.Code != Refused {
		t.Errorf("a refusal of flai check: %+v", e)
	}
}

// S-0282: item.criteria runs flai criteria tick or untick as the owner,
// committed, with the hash the dashboard read; ticking and unticking at once
// is refused, since they are two commands of flai's; a change made meanwhile
// is a conflict and what flai refuses is a refusal, each with flai's data.
func TestItemCriteriaTicksOrUnticksAsTheOwner(t *testing.T) {
	p := channel.Project{Key: "harbour", Root: "/p"}
	hash := strings.Repeat("b", 64)
	criteria := func(ran Ran, params string) (any, *channel.Error, string) {
		rec := &recorder{ran: ran}
		res, e := writeMethods(rec.run, time.Now, Host{})["item.criteria"](context.Background(), p, json.RawMessage(params))
		if len(rec.runs) == 0 {
			return res, e, ""
		}
		return res, e, strings.Join(rec.runs[0].Args, " ")
	}
	done := Ran{Stdout: []byte(`{"id":"S-0007","committed":true,"criteria":[{"n":1,"text":"x","ticked":true}]}`)}
	res, e, args := criteria(done, `{"id":"S-0007","hash":"`+hash+`","tick":[2],`+rid+`}`)
	if e != nil || args != "criteria tick S-0007 2 --hash="+hash+" --by=designer --autocommit --trailer="+Trailer+" --json" {
		t.Errorf("tick: %+v %s", e, args)
	}
	if w, ok := res.(Written); !ok || !strings.Contains(string(w.Data), `"criteria":[{"n":1`) {
		t.Errorf("the answer: %#v", res)
	}
	if _, e, args := criteria(done, `{"id":"S-0007","hash":"`+hash+`","untick":[4,1],`+rid+`}`); e != nil || args != "criteria untick S-0007 4,1 --hash="+hash+" --by=designer --autocommit --trailer="+Trailer+" --json" {
		t.Errorf("untick: %+v %s", e, args)
	}
	if _, e, args := criteria(done, `{"id":"S-0007","hash":"`+hash+`","tick":[1],"untick":[1],`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams || e.Message != "tick or untick in one call, not both" || args != "" {
		t.Errorf("both: %+v %s", e, args)
	}
	if _, e, args := criteria(done, `{"id":"S-0007","hash":"`+hash+`","tick":[0],`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams || args != "" {
		t.Errorf("criterion 0: %+v %s", e, args)
	}
	// a waiver, with its reason, and its end (S-0969)
	if _, e, args := criteria(done, `{"id":"S-0007","hash":"`+hash+`","waive":[1,3],"reason":" the host shows it ",`+rid+`}`); e != nil || args != "criteria waive S-0007 1,3 --reason=the host shows it --hash="+hash+" --by=designer --autocommit --trailer="+Trailer+" --json" {
		t.Errorf("waive: %+v %s", e, args)
	}
	if _, e, args := criteria(done, `{"id":"S-0007","hash":"`+hash+`","unwaive":[3],`+rid+`}`); e != nil || args != "criteria unwaive S-0007 3 --hash="+hash+" --by=designer --autocommit --trailer="+Trailer+" --json" {
		t.Errorf("unwaive: %+v %s", e, args)
	}
	for params, want := range map[string]string{
		`"id":"S-0007","waive":[1]`:                            "reason is required: why the story may go to review and be accepted with the criterion unticked",
		`"id":"S-0007","waive":[1],"reason":"a\nb"`:            "reason is one line",
		`"id":"S-0007","waive":[1],"unwaive":[2],"reason":"r"`: "waive or unwaive in one call, not both",
		`"id":"S-0007","reason":"r"`:                           "name the criteria to tick, untick, waive, or unwaive by their numbers",
	} {
		if _, e, args := criteria(done, `{`+params+`,"hash":"`+hash+`",`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams || e.Message != want || args != "" {
			t.Errorf("%s: %+v %s", params, e, args)
		}
	}
	if _, e, args := criteria(done, `{"id":"T-0007","hash":"`+hash+`","waive":[1],"reason":"r",`+rid+`}`); e == nil || args != "" {
		t.Errorf("a task's: %+v %s", e, args)
	}
	conflict := Ran{Exit: 3, Stdout: []byte(`{"conflict":{"hash":"h2","current":"## Goal\n"}}`), Events: []map[string]any{{"level": "FATAL", "err": "conflict: S-0007 changed"}}}
	if _, e, _ := criteria(conflict, `{"id":"S-0007","hash":"`+hash+`","tick":[1],`+rid+`}`); e == nil || e.Code != Conflict || e.Data.(map[string]any)["hash"] != "h2" {
		t.Errorf("a conflict: %+v", e)
	}
	refusal := Ran{Exit: 4, Stdout: []byte(`{"refused":{"reason":"archived"}}`), Events: []map[string]any{{"level": "FATAL", "err": "refused: S-0007 is archived"}}}
	if _, e, _ := criteria(refusal, `{"id":"S-0007","hash":"`+hash+`","tick":[1],`+rid+`}`); e == nil || e.Code != Refused {
		t.Errorf("a refusal: %+v", e)
	}
	// a number there is not is flai's rule, said in its words
	rule := Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": "rule: S-0007 has 3 criteria: there is no 9"}}}
	if _, e, _ := criteria(rule, `{"id":"S-0007","hash":"`+hash+`","tick":[9],`+rid+`}`); e == nil || e.Code != Rule || e.Message != "S-0007 has 3 criteria: there is no 9" {
		t.Errorf("a number there is not: %+v", e)
	}
}

// S-1064, ADR-0404 §2, end to end with a real flai built from this tree: the
// dashboard's tick through item.criteria runs flai criteria tick as the
// operator, in flai serve's own environment, which no agent's session sets,
// so it needs no evidence and records none.
func TestItemCriteriaTicksAsTheOperatorWithoutEvidence(t *testing.T) {
	if testing.Short() {
		t.Skip("builds flai and runs it on a project in git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	exe := filepath.Join(t.TempDir(), "flai")
	if out, err := exec.Command("go", "build", "-o", exe, "github.com/bytepunx/system-flow/flai").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	p := designProject(t)
	for _, k := range []string{"FLAI_STORY", "FLAI_ROLE", "FLAI_STARTED_BY"} {
		t.Setenv(k, "")
	}
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	story, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Ticked", Owner: "olive", Now: t0, Body: "## Goal\n\nG.\n\n## Acceptance criteria\n- [ ] it ticks\n\n## Tasks\n\n## Notes\n"})
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, p.Root, "add", "-A")
	gitIn(t, p.Root, "commit", "-q", "-m", "a story")
	data, err := os.ReadFile(story.Path)
	if err != nil {
		t.Fatal(err)
	}
	run := func(ctx context.Context, r Run) (Ran, error) { return runFlai(ctx, exe, r) }
	res, e := writeMethods(run, time.Now, Host{})["item.criteria"](context.Background(), p, json.RawMessage(`{"id":"`+story.ID+`","hash":"`+docedit.Hash(string(data))+`","tick":[1],`+rid+`}`))
	if e != nil {
		t.Fatalf("the operator's tick without evidence: %+v", e)
	}
	if w, ok := res.(Written); !ok || !strings.Contains(string(w.Data), `"ticked": true`) || strings.Contains(string(w.Data), `"evidence"`) {
		t.Errorf("the answer: %#v", res)
	}
	after, _ := os.ReadFile(story.Path)
	if !strings.Contains(string(after), "- [x] it ticks\n") || strings.Contains(string(after), "evidence:") {
		t.Errorf("the story:\n%s", after)
	}
	if msg := gitIn(t, p.Root, "log", "-1", "--format=%s"); !strings.HasPrefix(msg, "chore: ["+story.ID+"] tick criteria 1") {
		t.Errorf("the commit: %s", msg)
	}
}

// S-0271: stream.state runs flai stream state with the texts given, either
// alone, and answers its result; - is refused before anything runs, since
// flai would read it from standard input, and what flai refuses (a story
// not in progress, or text the lint rejects) is a refusal with its data.
func TestStreamStateWritesTheTextsGiven(t *testing.T) {
	p := channel.Project{Key: "harbour", Root: "/p"}
	state := func(ran Ran, params string) (any, *channel.Error, string) {
		rec := &recorder{ran: ran}
		res, e := writeMethods(rec.run, time.Now, Host{})["stream.state"](context.Background(), p, json.RawMessage(params))
		if len(rec.runs) == 0 {
			return res, e, ""
		}
		if rec.runs[0].Stdin != "" {
			t.Errorf("stream.state gave flai standard input %q", rec.runs[0].Stdin)
		}
		return res, e, strings.Join(rec.runs[0].Args, " ")
	}
	done := Ran{Stdout: []byte(`{"stream":"S-0007","path":"wip/agents/S-0007.md","updated":"2026-10-07T09:00:00Z","written":["Next steps"],"changed":true}`)}
	res, e, args := state(done, `{"id":"S-0007","next":"1. Review.",`+rid+`}`)
	if e != nil || args != "stream state S-0007 --next=1. Review. --json" {
		t.Errorf("next steps alone: %+v %s", e, args)
	}
	if w, ok := res.(Written); !ok || !strings.Contains(string(w.Data), `"written":["Next steps"]`) {
		t.Errorf("the answer: %#v", res)
	}
	if _, e, args := state(done, `{"id":"S-0007","current":"Reviewing.","next":"  ",`+rid+`}`); e != nil || args != "stream state S-0007 --current=Reviewing. --json" {
		t.Errorf("current state alone, next blank: %+v %s", e, args)
	}
	for _, params := range []string{`{"id":"S-0007","current":"","next":"\n",` + rid + `}`, `{"id":"S-0007",` + rid + `}`} {
		if _, e, args := state(done, params); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "current, next, context, decisions, or questions are required") || args != "" {
			t.Errorf("no text, %s: %+v %s", params, e, args)
		}
	}
	// S-0668: context replaces ## Context, and each decision and question is
	// one flag of its own, in the order given, so flai appends a bullet for
	// each; a blank entry is left out.
	if _, e, args := state(done, `{"id":"S-0007","context":" Why. ",`+rid+`}`); e != nil || args != "stream state S-0007 --context=Why. --json" {
		t.Errorf("context alone: %+v %s", e, args)
	}
	if _, e, args := state(done, `{"id":"S-0007","decisions":["x"," ","y"],`+rid+`}`); e != nil || args != "stream state S-0007 --decision=x --decision=y --json" {
		t.Errorf("two decisions: %+v %s", e, args)
	}
	if _, e, args := state(done, `{"id":"S-0007","questions":["Which port?"],`+rid+`}`); e != nil || args != "stream state S-0007 --question=Which port? --json" {
		t.Errorf("a question: %+v %s", e, args)
	}
	all := `{"id":"S-0007","current":"c","next":"n","context":"k","decisions":["d1","d2"],"questions":["q1","q2"],` + rid + `}`
	if _, e, args := state(done, all); e != nil || args != "stream state S-0007 --current=c --next=n --context=k --decision=d1 --decision=d2 --question=q1 --question=q2 --json" {
		t.Errorf("every text: %+v %s", e, args)
	}
	for _, params := range []string{`{"id":"S-0007","decisions":[" ",""],"questions":["\n"],` + rid + `}`, `{"id":"S-0007","decisions":[],` + rid + `}`} {
		if _, e, args := state(done, params); e == nil || e.Code != channel.CodeInvalidParams || args != "" {
			t.Errorf("only blank entries, %s: %+v %s", params, e, args)
		}
	}
	for name, params := range map[string]string{
		"context":   `{"id":"S-0007","context":"-",` + rid + `}`,
		"decisions": `{"id":"S-0007","decisions":["d"," -"],` + rid + `}`,
		"questions": `{"id":"S-0007","questions":["- "],` + rid + `}`,
	} {
		if _, e, args := state(done, params); e == nil || e.Code != channel.CodeInvalidParams || e.Message != name+" is the text itself: - is not text to write" || args != "" {
			t.Errorf("- in %s: %+v %s", name, e, args)
		}
	}
	if _, e, args := state(done, `{"id":"S-0007","current":"c","next":" - ",`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams || e.Message != "next is the text itself: - is not text to write" || args != "" {
		t.Errorf("-: %+v %s", e, args)
	}
	for _, refusal := range []Ran{
		{Exit: 4, Stdout: []byte(`{"refused":{"id":"S-0007","status":"ready","reason":"S-0007 is ready"}}`), Events: []map[string]any{{"level": "FATAL", "err": "S-0007 is ready"}}},
		{Exit: 4, Stdout: []byte(`{"refused":{"path":"wip/agents/S-0007.md","reason":"lint","findings":[{"rule":"MD012"}]}}`), Events: []map[string]any{{"level": "FATAL", "err": "lint"}}},
	} {
		_, e, _ := state(refusal, `{"id":"S-0007","current":"c",`+rid+`}`)
		if e == nil || e.Code != Refused || e.Data.(map[string]any)["reason"] == nil {
			t.Errorf("a refusal: %+v", e)
		}
	}
}

// S-0269: task.done runs flai task done --json (ADR-0107) and answers its
// result. A stop at the sync is a conflict and one at the check a refusal,
// each with the result as data; a stop at another step is an error with the
// result as data, a rule when a workflow rule refused it; a run that could not
// start is flai's error; a message is passed only when one is given; and a
// story's ID never reaches the command line.
func TestTaskDoneAnswersFlaiTaskDonesResult(t *testing.T) {
	p := channel.Project{Key: "harbour", Root: "/p"}
	done := func(ran Ran, params string) (any, *channel.Error, string) {
		rec := &recorder{ran: ran}
		res, e := writeMethods(rec.run, time.Now, Host{})["task.done"](context.Background(), p, json.RawMessage(params))
		if len(rec.runs) == 0 {
			return res, e, ""
		}
		return res, e, strings.Join(rec.runs[0].Args, " ")
	}
	fatal := func(msg string) []map[string]any { return []map[string]any{{"level": "FATAL", "err": msg}} }
	const params = `{"id":"T-0021","message":"feat: [S-0004] T-0021 the parser\n\nIt reads tables.",` + rid + `}`
	stoppedAt := func(step, err string) []byte {
		return []byte(`{"task":"T-0021","story":"S-0004","commit":{"hash":"abc1234","subject":"feat: [S-0004] T-0021 the parser","paths":["flai/x.go"]},` +
			`"sync":null,"move":null,"log":null,"touches":null,"check":null,"inbox":null,"stopped":"` + step + `","error":"` + err + `"}`)
	}

	ran := `{"task":"T-0021","story":"S-0004","commit":null,"sync":{"synced":true},"move":{"id":"T-0021","state":"done"},"log":null,"touches":null,"check":{"passed":true},"inbox":{"agent":"agent"},"stopped":""}`
	res, e, args := done(Ran{Stdout: []byte(ran)}, params)
	if e != nil || args != "task done T-0021 --message=feat: [S-0004] T-0021 the parser\n\nIt reads tables. --json" {
		t.Errorf("a close without --log: %+v %q", e, args)
	}
	if w, ok := res.(Written); !ok || string(w.Data) != ran {
		t.Errorf("the answer: %#v", res)
	}
	if _, e, args := done(Ran{Stdout: []byte(ran)}, `{"id":"T-0021","message":"--amend","log":" parsed  tables ",`+rid+`}`); e != nil || args != "task done T-0021 --message=--amend --log=parsed tables --json" {
		t.Errorf("a close with --log: %+v %q", e, args)
	}
	// ADR-0128: the message is needed only when there is something to
	// commit, which flai task done judges, so none, or a blank one, is not
	// passed
	if _, e, args := done(Ran{Stdout: []byte(ran)}, `{"id":"T-0021","log":"x",`+rid+`}`); e != nil || args != "task done T-0021 --log=x --json" {
		t.Errorf("a close without a message: %+v %q", e, args)
	}
	if _, e, args := done(Ran{Stdout: []byte(ran)}, `{"id":"T-0021","message":" \n ",`+rid+`}`); e != nil || args != "task done T-0021 --json" {
		t.Errorf("a close with a blank message: %+v %q", e, args)
	}
	if _, e, args := done(Ran{}, `{"id":"S-0004","message":"m",`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams || !strings.HasPrefix(e.Message, "S-0004 is not a task") || args != "" {
		t.Errorf("a story: %+v %q", e, args)
	}

	// exit 3: the sync stopped the run
	_, e, _ = done(Ran{Exit: 3, Stdout: stoppedAt("sync", "conflicts in flai/x.go"), Events: fatal("T-0021 stopped at the sync step: conflicts in flai/x.go")}, params)
	if e == nil || e.Code != Conflict || e.Message != "T-0021 stopped at the sync step: conflicts in flai/x.go" {
		t.Fatalf("a stopped sync: %+v", e)
	}
	if d, ok := e.Data.(map[string]any); !ok || d["stopped"] != "sync" || d["commit"].(map[string]any)["hash"] != "abc1234" {
		t.Errorf("a stopped sync's data: %#v", e.Data)
	}
	// exit 4: the check stopped it
	_, e, _ = done(Ran{Exit: 4, Stdout: stoppedAt("check", "1 finding in S-0004"), Events: fatal("T-0021 stopped at the check step: 1 finding in S-0004")}, params)
	if e == nil || e.Code != Refused || e.Data.(map[string]any)["stopped"] != "check" {
		t.Errorf("a failed check: %+v", e)
	}
	// exit 1 with the result: another step stopped it
	_, e, _ = done(Ran{Exit: 1, Stdout: stoppedAt("move", "move T-0021 to done: rule: T-0021 cannot go from backlog to done"), Events: fatal("x")}, params)
	if e == nil || e.Code != Rule || e.Message != "T-0021 stopped at the move step: move T-0021 to done: rule: T-0021 cannot go from backlog to done" || e.Data.(map[string]any)["stopped"] != "move" {
		t.Errorf("a refused move: %+v", e)
	}
	_, e, _ = done(Ran{Exit: 1, Stdout: stoppedAt("commit", "git commit: exit status 128"), Events: fatal("x")}, params)
	if e == nil || e.Code != channel.CodeInternal || e.Message != "T-0021 stopped at the commit step: git commit: exit status 128" || e.Data.(map[string]any)["task"] != "T-0021" {
		t.Errorf("a failed commit: %+v", e)
	}
	// exit 1 without the result: the run could not start
	if _, e, _ := done(Ran{Exit: 1, Events: fatal("S-0004 has no worktree at .flai-cache/worktrees/S-0004; open one with flai stream open S-0004")}, params); e == nil || e.Code != channel.CodeInternal || e.Data != nil || !strings.HasPrefix(e.Message, "S-0004 has no worktree") {
		t.Errorf("a run that could not start: %+v", e)
	}
	if _, e, _ := done(Ran{Exit: 1, Events: fatal("T-0021 not found")}, params); e == nil || e.Code != NotFound {
		t.Errorf("a task that is not there: %+v", e)
	}
}

// S-0274: story.start runs flai story start --json, with --budget when one is
// given, and answers its result. A story not ready or held (exit 4) is
// refused with flai's reason and the refused object as data; a step that
// failed after the move (exit 3) is flai's error with the result as data; and
// what is not a story, or a budget that is not a size, never reaches flai.
func TestStoryStartAnswersFlaiStoryStartsResult(t *testing.T) {
	p := channel.Project{Key: "harbour", Root: "/p"}
	start := func(ran Ran, params string) (any, *channel.Error, string) {
		rec := &recorder{ran: ran}
		res, e := writeMethods(rec.run, time.Now, Host{})["story.start"](context.Background(), p, json.RawMessage(params))
		if len(rec.runs) == 0 {
			return res, e, ""
		}
		if rec.runs[0].Dir != p.Root || rec.runs[0].Stdin != "" {
			t.Errorf("story.start ran in %s with standard input %q", rec.runs[0].Dir, rec.runs[0].Stdin)
		}
		return res, e, strings.Join(rec.runs[0].Args, " ")
	}
	fatal := func(msg string) []map[string]any { return []map[string]any{{"level": "FATAL", "err": msg}} }

	started := `{"story":{"id":"S-0007","status":"in-progress"},"followed":null,"worktree":"/p/.flai-cache/worktrees/S-0007","branch":"story/S-0007","from":"main","pack":{"story":"S-0007"},"inbox":{"agent":"flaiover"}}`
	res, e, args := start(Ran{Stdout: []byte(started)}, `{"story":"S-0007",`+rid+`}`)
	if e != nil || args != "story start S-0007 --json" {
		t.Errorf("without a budget: %+v %q", e, args)
	}
	if w, ok := res.(Written); !ok || string(w.Data) != started {
		t.Errorf("the answer: %#v", res)
	}
	for _, budget := range []string{"", "  "} {
		if _, e, args := start(Ran{Stdout: []byte(started)}, `{"story":"S-0007","budget":"`+budget+`",`+rid+`}`); e != nil || args != "story start S-0007 --json" {
			t.Errorf("a blank budget %q: %+v %q", budget, e, args)
		}
	}
	if _, e, args := start(Ran{Stdout: []byte(started)}, `{"story":"S-0007","budget":"80 kb",`+rid+`}`); e != nil || args != "story start S-0007 --budget=80 kb --json" {
		t.Errorf("with a budget: %+v %q", e, args)
	}

	if _, e, args := start(Ran{}, `{"story":"T-0021",`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams || e.Message != "T-0021 is not a story" || args != "" {
		t.Errorf("a task: %+v %q", e, args)
	}
	if _, e, args := start(Ran{}, `{"story":"S-0007","budget":"lots",`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, `budget "lots" is not a size`) || args != "" {
		t.Errorf("a budget that is not a size: %+v %q", e, args)
	}

	// exit 4: not ready, or held, and nothing changed
	reason := "S-0007 is in progress already; if wait_for_work offered it, another agent pulled it first"
	_, e, _ = start(Ran{Exit: 4, Stdout: []byte(`{"refused":{"story":"S-0007","status":"in-progress","hold":null,"reason":"` + reason + `"}}`), Events: fatal("refused: " + reason)}, `{"story":"S-0007",`+rid+`}`)
	if e == nil || e.Code != Refused || e.Message != reason {
		t.Fatalf("a refusal: %+v", e)
	}
	if d, ok := e.Data.(map[string]any); !ok || d["story"] != "S-0007" || d["status"] != "in-progress" || d["reason"] != reason {
		t.Errorf("a refusal's data: %#v", e.Data)
	}

	// exit 3: moved, then a later step failed
	moved := `{"story":{"id":"S-0007","status":"in-progress"},"followed":null,"worktree":"","branch":"","from":"","pack":null,"inbox":null}`
	step := "S-0007 is in progress, but its stream step failed: git worktree add: exit status 128; finish it with flai stream open S-0007"
	_, e, _ = start(Ran{Exit: 3, Stdout: []byte(moved), Events: fatal(step)}, `{"story":"S-0007",`+rid+`}`)
	if e == nil || e.Code != channel.CodeInternal || e.Message != step {
		t.Fatalf("a failed step: %+v", e)
	}
	if d, ok := e.Data.(map[string]any); !ok || d["story"].(map[string]any)["status"] != "in-progress" {
		t.Errorf("a failed step's data: %#v", e.Data)
	}

	// exit 1: the start could not run
	if _, e, _ := start(Ran{Exit: 1, Events: fatal("S-0007 not found")}, `{"story":"S-0007",`+rid+`}`); e == nil || e.Code != NotFound {
		t.Errorf("a story that is not there: %+v", e)
	}
}

// S-0199: flai's refusal of a draft story to ready reaches the dashboard as
// a rule, in workitem's own words.
func TestADraftRefusedToReadyIsARule(t *testing.T) {
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	draft, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Drafted", Owner: "olive", Draft: true, Body: "## Acceptance criteria\n- [ ] works\n", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	_, refusal := repo.Transition(draft, workitem.Ready, "olive", "", t0)
	if refusal == nil || !strings.HasPrefix(refusal.Error(), "rule: ") {
		t.Fatalf("workitem should refuse a draft to ready as a rule: %v", refusal)
	}
	rec := &recorder{ran: Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": refusal.Error()}}}}
	_, e := writeMethods(rec.run, time.Now, Host{})["item.move"](context.Background(), p, json.RawMessage(`{"id":"`+draft.ID+`","to":"ready",`+rid+`}`))
	if e == nil || e.Code != Rule || !strings.HasPrefix(e.Message, draft.ID+" is a draft: finalize it first") {
		t.Errorf("a draft to ready: %+v", e)
	}
}

// queueGit answers the git commands scripted for it, by their arguments, and
// fails every other: the merge queue reads a story branch's head with it.
type queueGit map[string]string

func (g queueGit) Run(_, name string, args ...string) (string, error) {
	if out, ok := g[strings.Join(args, " ")]; ok && name == "git" {
		return out, nil
	}
	if name == "git" && len(args) == 3 && args[0] == "for-each-ref" && args[2] == "refs/heads/" {
		return g.refs(), nil
	}
	return "", errors.New("unscripted: " + name + " " + strings.Join(args, " "))
}

// refs is what git for-each-ref answers storygit.ReadHeads from the branch
// heads scripted as rev-parse answers, each branch at its commit (S-0698).
func (g queueGit) refs() string {
	var lines []string
	for args, commit := range g {
		branch, ok := strings.CutPrefix(args, "rev-parse --verify --quiet ")
		if !ok || !strings.HasSuffix(branch, "^{commit}") {
			continue
		}
		branch = strings.TrimPrefix(strings.TrimSuffix(branch, "^{commit}"), "refs/heads/")
		lines = append(lines, "refs/heads/"+branch+"\t\t\t\tcommit\t"+commit)
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

func (g queueGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (queueGit) LookPath(name string) (string, error) { return name, nil }

// quay is a project owned by olive, accepting locally, with S-0001 in review
// and eligible for the merge queue (its criterion ticked, its task done, and
// its last flai verify passed at its branch's head, as git says), S-0002 in
// review with no verify result and a criterion unticked, and S-0003 ready.
func quay(t *testing.T) (channel.Project, queueGit) {
	t.Helper()
	root := t.TempDir()
	m := "version: 1\nname: Quay\nkey: quay\nowner: olive\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/threads"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	move := func(it *workitem.Item, states ...string) {
		for _, to := range states {
			if _, err := repo.Transition(it, to, "olive", "", t0); err != nil {
				t.Fatalf("%s to %s: %v", it.ID, to, err)
			}
		}
	}
	story := func(title, box string, review bool) *workitem.Item {
		s, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Nature: "feature", Owner: "olive", Body: "## Acceptance criteria\n" + box + "\n", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		move(s, workitem.Ready)
		if !review {
			return s
		}
		move(s, workitem.InProgress)
		task, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Build " + title, Parent: s.ID, Owner: "olive", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		move(task, workitem.Ready, workitem.InProgress, workitem.Done)
		// waived where it is unticked, so that it goes to review (S-0969)
		s.Waivers = []workitem.Waiver{{Criterion: "works", Reason: "seen in review", By: "olive", At: t0.UTC().Format(workitem.TimeFormat)}}
		move(s, workitem.Review)
		// and unwaived there: a waived criterion holds no acceptance (ADR-0406)
		s.Waivers = nil
		if err := repo.Save(s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	berths := story("Berths", "- [x] works", true)
	story("Cranes", "- [ ] works", true)
	story("Tugs", "- [x] works", false)
	if err := verify.SaveReport(repo, verify.Report{Story: berths.ID, Commit: "abc1234", Passed: true}); err != nil {
		t.Fatal(err)
	}
	g := queueGit{"rev-parse --verify --quiet " + storygit.Branch(berths.ID) + "^{commit}": "abc1234"}
	return channel.Project{Key: "quay", Name: "Quay", Root: root}, g
}

// queueMethods are the merge queue's writes in p's host, with its action on
// when on says so, journalling into journal, stamped at t0, reading branches
// with g.
func queueMethods(on *bool, journal *[]Entry, g queueGit) map[string]channel.Method {
	host := Host{
		Enabled: func(action, _ string) bool { return *on && action == ActionMergeQueue },
		Record:  func(e Entry) { *journal = append(*journal, e) },
	}
	now := func() time.Time { return t0 }
	return methodsFrom(queueSpecs(now, func(context.Context) execx.Runner { return g }), nil, now, host)
}

// queueCall calls method with params, and decodes a successful answer's
// data, the change, into a mergequeue.Change.
func queueCall(t *testing.T, methods map[string]channel.Method, p channel.Project, method, params string) (mergequeue.Change, *channel.Error) {
	t.Helper()
	res, rerr := methods[method](context.Background(), p, json.RawMessage(params))
	if rerr != nil {
		return mergequeue.Change{}, rerr
	}
	w, ok := res.(Written)
	if !ok {
		t.Fatalf("%s answered %#v", method, res)
	}
	var ch mergequeue.Change
	if err := json.Unmarshal(w.Data, &ch); err != nil {
		t.Fatalf("%s: %v\n%s", method, err, w.Data)
	}
	return ch, nil
}

// queueRid is a request ID of its own for the nth call, so that the journal
// answers no call for another.
func queueRid(n int) string { return fmt.Sprintf(`"request_id":"req-%08d"`, n) }

// ADR-0173, S-0399: the merge queue's writes are the merge-queue host action,
// which the dashboard sees, answered in flai serve's own process.
func TestQueueWritesAreTheMergeQueueAction(t *testing.T) {
	if !DashboardSees(ActionMergeQueue) {
		t.Errorf("merge-queue is a host action the dashboard sees and the operator enables with %s", EnableCommand(ActionMergeQueue))
	}
	specs := queueSpecs(time.Now, systemGit)
	for _, name := range []string{"queue.add", "queue.remove", "queue.hold"} {
		if sp, ok := specs[name]; !ok || sp.action != ActionMergeQueue || sp.reads || sp.do == nil {
			t.Errorf("%s is a write under the merge-queue action, answered in flai serve: %+v", name, sp)
		}
	}
	if _, ok := MethodsFor("test", nil, Host{})["queue.hold"]; !ok {
		t.Error("the host serves queue.hold")
	}
}

// With the action off, each write is refused, says what enables it, is
// journalled as disabled, and writes no state.
func TestQueueWritesAreRefusedWhileTheMergeQueueActionIsOff(t *testing.T) {
	p, g := quay(t)
	on, journal := false, []Entry{}
	methods := queueMethods(&on, &journal, g)
	calls := map[string]string{"queue.add": `{"id":"S-0001",`, "queue.remove": `{"id":"S-0001",`, "queue.hold": `{"held":true,`}
	for method, params := range calls {
		if _, e := queueCall(t, methods, p, method, params+rid+`}`); e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable merge-queue") {
			t.Errorf("%s with the action off: %+v", method, e)
		}
	}
	if len(journal) != len(calls) {
		t.Fatalf("each refusal is journalled: %+v", journal)
	}
	for _, e := range journal {
		if e.Action != ActionMergeQueue || e.Outcome != "disabled" || e.By != "olive" {
			t.Errorf("journalled as the merge-queue action, disabled, for the owner: %+v", e)
		}
	}
	if _, err := os.Stat(mergequeue.StatePath(filepath.Join(p.Root, ".flai-cache"))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("nothing is written while the action is off: %v", err)
	}
}

// queue.add enqueues an eligible story in review as the dashboard's owner,
// at the host's clock; again, nothing changes; queue.remove takes it out,
// and once it is out refuses, saying so.
func TestQueueAddEnqueuesAsTheOwnerAndQueueRemoveTakesItOut(t *testing.T) {
	p, g := quay(t)
	on, journal := true, []Entry{}
	methods := queueMethods(&on, &journal, g)

	ch, e := queueCall(t, methods, p, "queue.add", `{"id":"S-0001",`+queueRid(1)+`}`)
	if e != nil {
		t.Fatal(e)
	}
	if ch.Action != mergequeue.ActionAdd || ch.Story != "S-0001" || !ch.Changed || ch.By != "olive" || !ch.At.Equal(t0) ||
		len(ch.State.Enqueued) != 1 || ch.State.Enqueued[0].Story != "S-0001" || ch.State.Enqueued[0].By != "olive" || !ch.State.Enqueued[0].At.Equal(t0) {
		t.Errorf("queue.add answered %+v", ch)
	}
	st, err := mergequeue.ReadState(filepath.Join(p.Root, ".flai-cache"))
	if err != nil || len(st.Enqueued) != 1 || st.Enqueued[0].By != "olive" {
		t.Errorf("the state records who enqueued it and when: %+v, %v", st, err)
	}
	if ch, e = queueCall(t, methods, p, "queue.add", `{"id":"S-0001",`+queueRid(2)+`}`); e != nil || ch.Changed || len(ch.State.Enqueued) != 1 {
		t.Errorf("enqueued already, nothing changes: %+v, %+v", ch, e)
	}
	if ch, e = queueCall(t, methods, p, "queue.remove", `{"id":"S-0001",`+queueRid(3)+`}`); e != nil || ch.Action != mergequeue.ActionRemove || !ch.Changed || ch.By != "olive" || len(ch.State.Enqueued) != 0 {
		t.Errorf("queue.remove answered %+v, %+v", ch, e)
	}
	_, e = queueCall(t, methods, p, "queue.remove", `{"id":"S-0001",`+queueRid(4)+`}`)
	if r, ok := refusalOf(e); !ok || r.Story != "S-0001" || !strings.Contains(r.Text, "S-0001 is not enqueued in the merge queue") {
		t.Errorf("removing a story not enqueued is refused, saying so: %+v", e)
	}
	want := []string{
		"done enqueued S-0001, 1 in the merge queue",
		"done S-0001 was enqueued already; nothing changed",
		"done removed S-0001 from the merge queue",
		"failed S-0001 is not enqueued in the merge queue, so there is nothing to remove; flai queue lists what is",
	}
	if len(journal) != len(want) {
		t.Fatalf("each write is journalled: %+v", journal)
	}
	for i, e := range journal {
		if got := e.Outcome + " " + e.Detail; got != want[i] || e.Action != ActionMergeQueue || e.By != "olive" {
			t.Errorf("journal entry %d: %q (%+v), want %q", i, got, e, want[i])
		}
	}
}

// refusalOf is e's refusal as the dashboard reads it from the wire: Refused,
// with the refusal's sentence and its reasons as data.
func refusalOf(e *channel.Error) (mergequeue.Refusal, bool) {
	if e == nil || e.Code != Refused {
		return mergequeue.Refusal{}, false
	}
	data, err := json.Marshal(e.Data)
	if err != nil {
		return mergequeue.Refusal{}, false
	}
	var r mergequeue.Refusal
	return r, json.Unmarshal(data, &r) == nil && r.Text != ""
}

// A story not eligible is refused with every reason, each with its kind and
// its text, as data; a story not in review is refused saying so; a story no
// item has is not found; and what is not a story's ID never reaches the
// queue.
func TestQueueAddRefusesAStoryNotEligibleWithEveryReason(t *testing.T) {
	p, g := quay(t)
	on, journal := true, []Entry{}
	methods := queueMethods(&on, &journal, g)

	_, e := queueCall(t, methods, p, "queue.add", `{"id":"S-0002",`+queueRid(1)+`}`)
	r, ok := refusalOf(e)
	if !ok || r.Story != "S-0002" || r.Text != "S-0002 is not enqueued: it is not eligible for the merge queue" || len(r.Reasons) != 2 ||
		r.Reasons[0].Kind != mergequeue.KindVerifyMissing || r.Reasons[1].Kind != mergequeue.KindCriteriaUnticked || r.Reasons[0].Text == "" || r.Reasons[1].Text == "" {
		t.Errorf("a story not eligible: %+v (%+v)", r, e)
	}
	if e != nil && !strings.HasPrefix(e.Message, r.Text+": "+mergequeue.KindVerifyMissing+": ") {
		t.Errorf("the message is the refusal's sentence with each reason: %q", e.Message)
	}
	_, e = queueCall(t, methods, p, "queue.add", `{"id":"S-0003",`+queueRid(2)+`}`)
	if r, ok := refusalOf(e); !ok || !strings.Contains(r.Text, "the merge queue takes a story in review, and S-0003 is ready") || len(r.Reasons) != 0 {
		t.Errorf("a story not in review: %+v", e)
	}
	if _, e = queueCall(t, methods, p, "queue.add", `{"id":"S-0099",`+queueRid(3)+`}`); e == nil || e.Code != NotFound || !strings.Contains(e.Message, "S-0099 not found") {
		t.Errorf("a story no item has: %+v", e)
	}
	for _, params := range []string{`{"id":"T-0001",`, `{"id":"--help",`, `{"id":"S-0001 --json",`, `{`, `{"id":["S-0001"],`} {
		for _, method := range []string{"queue.add", "queue.remove"} {
			if _, e := queueCall(t, methods, p, method, params+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams {
				t.Errorf("%s %s: %+v", method, params, e)
			}
		}
	}
	if _, e := queueCall(t, methods, p, "queue.add", `{"id":"S-0001"}`); e == nil || e.Code != channel.CodeInvalidParams {
		t.Errorf("a write without a request ID: %+v", e)
	}
	if st, err := mergequeue.ReadState(filepath.Join(p.Root, ".flai-cache")); err != nil || len(st.Enqueued) != 0 {
		t.Errorf("no refusal enqueues anything: %+v, %v", st, err)
	}
}

// queue.hold holds the queue as the dashboard's owner and, held false,
// resumes it; a queue held already keeps who held it, and held must be
// given, true or false.
func TestQueueHoldHoldsAndResumesTheQueue(t *testing.T) {
	p, g := quay(t)
	on, journal := true, []Entry{}
	methods := queueMethods(&on, &journal, g)

	ch, e := queueCall(t, methods, p, "queue.hold", `{"held":true,`+queueRid(1)+`}`)
	if e != nil || ch.Action != mergequeue.ActionHold || !ch.Changed || ch.By != "olive" || !ch.State.Held || ch.State.HeldBy != "olive" || !ch.State.HeldAt.Equal(t0) {
		t.Errorf("held: %+v, %+v", ch, e)
	}
	if ch, e = queueCall(t, methods, p, "queue.hold", `{"held":true,`+queueRid(2)+`}`); e != nil || ch.Changed || ch.State.HeldBy != "olive" {
		t.Errorf("held already: %+v, %+v", ch, e)
	}
	if ch, e = queueCall(t, methods, p, "queue.hold", `{"held":false,`+queueRid(3)+`}`); e != nil || ch.Action != mergequeue.ActionResume || !ch.Changed || ch.State.Held {
		t.Errorf("resumed: %+v, %+v", ch, e)
	}
	if ch, e = queueCall(t, methods, p, "queue.hold", `{"held":false,`+queueRid(4)+`}`); e != nil || ch.Changed {
		t.Errorf("not held, nothing changes: %+v, %+v", ch, e)
	}
	if st, err := mergequeue.ReadState(filepath.Join(p.Root, ".flai-cache")); err != nil || st.Held {
		t.Errorf("the state is resumed: %+v, %v", st, err)
	}
	for _, params := range []string{`{`, `{"held":"yes",`, `{"held":null,`, `{"held":1,`} {
		if _, e := queueCall(t, methods, p, "queue.hold", params+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams {
			t.Errorf("queue.hold %s: %+v", params, e)
		}
	}
	want := []string{
		"done held the merge queue: it builds no batch until resumed",
		"done the merge queue was held already, by olive; nothing changed",
		"done resumed the merge queue",
		"done the merge queue was not held; nothing changed",
	}
	if len(journal) != len(want) {
		t.Fatalf("each write is journalled: %+v", journal)
	}
	for i, e := range journal {
		if got := e.Outcome + " " + e.Detail; got != want[i] {
			t.Errorf("journal entry %d: %q, want %q", i, got, want[i])
		}
	}
}

// reviewerRole is a role the project defines (ADR-0207): reviewer, behind
// the review host action, on a story.
const reviewerRole = `---
title: Reviewer
updated: 2026-10-28
status: active
name: reviewer
role: review
definition:
  description: Reviews a story against the conventions, for flai serve.
  tools: [Read, Grep, mcp__flai__item_get]
  model: inherit
action: review
trigger:
  - asked
item: [story]
topics: [planning]
works_story: false
charge: none
tools: []
commands: []
files: []
permissions: []
---

You are the reviewer: read the story and say what it lacks.
`

// withRoles is p with role files in its design folder's workflows/roles:
// reviewer, and pusher, a role naming push, which is a host action already.
func withRoles(t *testing.T, p channel.Project) channel.Project {
	t.Helper()
	dir := filepath.Join(p.Root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	pusher := strings.NewReplacer("name: reviewer", "name: pusher", "role: review", "role: push", "action: review", "action: push").Replace(reviewerRole)
	for name, content := range map[string]string{"reviewer.md": reviewerRole, "pusher.md": pusher} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

// S-0417: role.run starts a role the project defines only while the
// operator has enabled the host action its file names for the project, says
// what enables it when not, and journals both under that action; a name no
// role file gives is left to flai role run to refuse, gated by nothing.
func TestRoleRunNeedsTheActionItsFileNames(t *testing.T) {
	p := withRoles(t, withDocs(t))
	var journal []Entry
	on := false
	host := Host{Enabled: func(action, root string) bool { return on && action == "review" && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"role":"reviewer","item":"S-0001","agent":"reviewer-S-0001","harness":"command","command":"run-it","pid":42}`)}}
	m := writeMethods(rec.run, time.Now, host)
	_, e := m["role.run"](context.Background(), p, json.RawMessage(`{"name":"reviewer","item":"S-0001","request_id":"req-00000001"}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, `the host action "review" is not enabled`) || !strings.Contains(e.Message, "flai serve enable review") {
		t.Fatalf("off: %+v", e)
	}
	if len(rec.runs) != 0 {
		t.Fatalf("a refused role ran %+v", rec.runs)
	}
	on = true
	if _, e := m["role.run"](context.Background(), p, json.RawMessage(`{"name":"reviewer","item":"S-0001","request_id":"req-00000002"}`)); e != nil {
		t.Fatalf("on: %+v", e)
	}
	if len(rec.runs) != 1 || rec.runs[0].Dir != p.Root || strings.Join(rec.runs[0].Args, " ") != "role run reviewer S-0001 --json" {
		t.Errorf("runs: %+v", rec.runs)
	}
	if len(journal) != 2 || journal[0].Outcome != "disabled" || journal[0].Action != "review" || journal[0].Method != "role.run" {
		t.Fatalf("journal: %+v", journal)
	}
	if j := journal[1]; j.Outcome != "done" || j.Action != "review" || j.Detail != "started run-it to run the role reviewer on S-0001 as reviewer-S-0001 (pid 42)" {
		t.Errorf("started: %+v", j)
	}
	on, journal = false, nil
	if _, e := m["role.run"](context.Background(), p, json.RawMessage(`{"name":"auditor","request_id":"req-00000003"}`)); e != nil || len(rec.runs) != 2 || len(journal) != 0 {
		t.Errorf("a role no file gives is flai role run's to refuse: %+v %d runs, journal %+v", e, len(rec.runs), journal)
	}
}

// S-0417: the host actions the roles a project defines name are told to its
// dashboard, in project.info, and settings.action turns them on and off;
// one that is a host action already, or a built-in role's, is not another.
func TestTheActionsARoleNamesAreTheProjectsToo(t *testing.T) {
	p := withRoles(t, withDocs(t))
	defined := DefinedActions(p.Root)
	if len(defined) != 1 || !strings.HasPrefix(defined["review"], "start the role reviewer, which design/workflows/roles/reviewer.md defines,") || !strings.Contains(defined["review"], "on a story not archived, done, or cancelled; one run of it per item at a time") {
		t.Errorf("defined actions = %v", defined)
	}
	if got := DefinedActions(t.TempDir()); len(got) != 0 {
		t.Errorf("a folder with no project defines %v", got)
	}
	var journal []Entry
	host := Host{Enabled: func(action, root string) bool { return action == ActionSettings || action == "review" }, Record: func(e Entry) { journal = append(journal, e) }}
	info, e := MethodsFor("test", time.Now, host)["project.info"](context.Background(), p, json.RawMessage(`{}`))
	if e != nil || !info.(ProjectInfo).HostActions["review"] {
		t.Errorf("project.info does not tell the review action on: %+v %+v", info, e)
	}
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, host)
	if _, e := m["settings.action"](context.Background(), p, json.RawMessage(`{"action":"review","on":false,`+rid+`}`)); e != nil || len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "serve disable review --json" {
		t.Fatalf("settings.action, review: %+v %+v", e, rec.runs)
	}
	if len(journal) != 1 || journal[0].Detail != "flai serve disable review" {
		t.Errorf("journal: %+v", journal)
	}
	if _, e := m["settings.action"](context.Background(), withDocs(t), json.RawMessage(`{"action":"review","on":true,`+rid+`}`)); e == nil || e.Code != channel.CodeInvalidParams {
		t.Errorf("settings.action, review, where no role names it: %+v", e)
	}
}

// testingWorkflow is a board unlike the baseline: testing sits between
// in-progress and review, which only the story's agent leaves it for; review
// is renamed acceptance-review, keeping review as its alias; and done and
// cancelled are renamed shipped and dropped (ADR-0301 §6). Its send-back
// and cancellations ask a reason, as the baseline's do.
const testingWorkflow = `---
title: Board
updated: 2026-11-14
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: acceptance-review, kind: waiting, limit: true, aliases: [review]}
  - {name: shipped, kind: accepted}
  - {name: dropped, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: testing}
  - {from: testing, to: acceptance-review, by: [agent]}
  - {from: acceptance-review, to: shipped, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: acceptance-review, to: shipped, types: [task]}
  - {from: in-progress, to: shipped, types: [task]}
  - {from: acceptance-review, to: in-progress, effects: [send-back], rules: [reason-given]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress, testing], to: dropped, effects: [cancel], rules: [reason-given]}
  - {from: acceptance-review, to: dropped, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: dropped, to: backlog, effects: [reopen]}
---
`

// withWorkflow makes every repository openRepo opens run the workflow file
// text in place of its own until the test ends, for tests of a board with
// renamed and added states (ADR-0301).
func withWorkflow(t *testing.T, text string) {
	t.Helper()
	w, p := workflow.Parse("design/workflows/board.md", text)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	before := testFlow
	testFlow = &w
	t.Cleanup(func() { testFlow = before })
}

// S-0747: item.move follows the project's workflow. A move to a state the
// workflow adds builds flai move's command line naming it; a move whose
// transition the operator may not make is refused as a rule before flai
// runs, naming the transition and who may make it; the acceptance
// transition, into the accepted state under its new name, goes through as
// the operator's acceptance with --yes for the uncommitted files; and the
// dry run of a cancellation and a draft's finalizing name the states the
// workflow's cancel and commit go to. The baseline has no such state.
func TestItemMoveFollowsTheProjectsWorkflow(t *testing.T) {
	p := harbour(t)
	rec := &recorder{ran: Ran{Stdout: []byte(`{"id":"S-0001"}`)}}
	m := writeMethods(rec.run, time.Now, Host{})
	n := 0
	move := func(params string) (string, *channel.Error) {
		n++
		before := len(rec.runs)
		_, e := m["item.move"](context.Background(), p, json.RawMessage(strings.Replace(params, "{", fmt.Sprintf(`{"request_id":"req-%08d",`, n), 1)))
		if len(rec.runs) == before {
			return "", e
		}
		return strings.Join(rec.runs[len(rec.runs)-1].Args, " "), e
	}
	if _, e := move(`{"id":"S-0001","to":"testing"}`); e == nil || e.Code != channel.CodeInvalidParams || e.Message != `"testing" is not a state` {
		t.Fatalf("the baseline has no testing state: %+v", e)
	}

	withWorkflow(t, testingWorkflow)
	repo, err := openRepo(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	story, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	to := func(state string) {
		t.Helper()
		if _, err := repo.Transition(story, state, "olive", "", t0); err != nil {
			t.Fatalf("S-0001 to %s: %v", state, err)
		}
	}
	to("in-progress")
	if args, e := move(`{"id":"S-0001","to":"testing"}`); e != nil || args != "move S-0001 testing --by=olive --json" {
		t.Errorf("a move the workflow lets the operator make: %+v %s", e, args)
	}

	to("testing")
	runs := len(rec.runs)
	_, e := move(`{"id":"S-0001","to":"review"}`)
	if e == nil || e.Code != Rule || e.Message != "S-0001: only the story's agent may move an item from testing to acceptance-review: ask the story's agent to make it" {
		t.Errorf("a move only the story's agent makes: %+v", e)
	}
	if len(rec.runs) != runs {
		t.Errorf("a refused move ran flai: %+v", rec.runs[runs:])
	}

	to("acceptance-review")
	if args, e := move(`{"id":"S-0001","to":"shipped","include_uncommitted":true}`); e != nil || args != "move S-0001 shipped --by=olive --yes --json" {
		t.Errorf("the acceptance transition: %+v %s", e, args)
	}
	if args, e := move(`{"id":"S-0002","to":"dropped","dry_run":true}`); e != nil || args != "move S-0002 dropped --by=olive --reason=preview --dry-run --json" {
		t.Errorf("the dry run of a cancellation: %+v %s", e, args)
	}
	if args, e := move(`{"id":"S-0002","to":"ready","finalize":true}`); e != nil || args != "move S-0002 ready --by=olive --yes --json" {
		t.Errorf("finalizing a draft: %+v %s", e, args)
	}
	if args, _ := move(`{"id":"S-0002","to":"dropped","include_uncommitted":true}`); strings.Contains(args, "--yes") {
		t.Errorf("a move that is not an acceptance takes no --yes: %s", args)
	}
}

// S-0747: a move is described from the workflow's transition: the item's
// state and the target in the workflow's current names, an alias resolved;
// whether the move accepts, commits, or cancels; and whether it asks a
// reason, as the transition's rules say, or, with no transition from the
// item's state, as a cancellation does. On the baseline, a draft is
// finalized into ready, ready's cancellation and review's send-back ask why,
// and only an epic's or a story's move to done is an acceptance; on
// testingWorkflow the same moves come back under its names, and its testing
// state's moves are plain ones.
func TestDescribeMoveReadsTheTransition(t *testing.T) {
	tw, p := workflow.Parse("design/workflows/board.md", testingWorkflow)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	item := func(id, typ, status string) *workitem.Item {
		return &workitem.Item{ID: id, Type: typ, Status: status}
	}
	story := func(status string) *workitem.Item { return item("S-0001", workitem.Story, status) }
	task := func(status string) *workitem.Item { return item("T-0001", workitem.Task, status) }
	type want struct {
		From, To                              string
		Known                                 bool
		Effects                               []string
		Accepts, Commits, Cancels, AsksReason bool
	}
	for _, c := range []struct {
		name string
		wf   workflow.Workflow
		it   *workitem.Item
		id   string
		to   string
		want want
	}{
		{"baseline: a story committed to ready", workflow.Baseline(), story("backlog"), "S-0001", "ready", want{From: "backlog", To: "ready", Known: true, Effects: []string{"commit"}, Commits: true}},
		{"baseline: a ready story cancelled", workflow.Baseline(), story("ready"), "S-0001", "cancelled", want{From: "ready", To: "cancelled", Known: true, Effects: []string{"cancel"}, Cancels: true, AsksReason: true}},
		{"baseline: a story accepted", workflow.Baseline(), story("review"), "S-0001", "done", want{From: "review", To: "done", Known: true, Effects: []string{"accept"}, Accepts: true}},
		{"baseline: a story sent back", workflow.Baseline(), story("review"), "S-0001", "in-progress", want{From: "review", To: "in-progress", Known: true, Effects: []string{"send-back"}, AsksReason: true}},
		{"baseline: a task closed from review", workflow.Baseline(), task("review"), "T-0001", "done", want{From: "review", To: "done", Known: true, Effects: []string{}}},
		{"baseline: a done story to cancelled, with no transition", workflow.Baseline(), story("done"), "S-0001", "cancelled", want{From: "done", To: "cancelled", Cancels: true, AsksReason: true}},
		{"baseline: an item not read, to done", workflow.Baseline(), nil, "S-0009", "done", want{To: "done", Accepts: true}},
		{"testing: a story into testing", tw, story("in-progress"), "S-0001", "testing", want{From: "in-progress", To: "testing", Known: true, Effects: []string{}}},
		{"testing: a story to review, by its alias", tw, story("testing"), "S-0001", "review", want{From: "testing", To: "acceptance-review", Known: true, Effects: []string{}}},
		{"testing: a story in testing dropped", tw, story("testing"), "S-0001", "dropped", want{From: "testing", To: "dropped", Known: true, Effects: []string{"cancel"}, Cancels: true, AsksReason: true}},
		{"testing: a story committed to ready", tw, story("backlog"), "S-0001", "ready", want{From: "backlog", To: "ready", Known: true, Effects: []string{"commit"}, Commits: true}},
		{"testing: a story shipped", tw, story("acceptance-review"), "S-0001", "shipped", want{From: "acceptance-review", To: "shipped", Known: true, Effects: []string{"accept"}, Accepts: true}},
		{"testing: a story in the old name review shipped", tw, story("review"), "S-0001", "shipped", want{From: "acceptance-review", To: "shipped", Known: true, Effects: []string{"accept"}, Accepts: true}},
		{"testing: a story sent back from review, by its alias", tw, story("review"), "S-0001", "in-progress", want{From: "acceptance-review", To: "in-progress", Known: true, Effects: []string{"send-back"}, AsksReason: true}},
		{"testing: a task shipped", tw, task("acceptance-review"), "T-0001", "shipped", want{From: "acceptance-review", To: "shipped", Known: true, Effects: []string{}}},
		{"testing: an item not read, shipped", tw, nil, "S-0009", "shipped", want{To: "shipped", Accepts: true}},
		{"testing: an item not read, dropped", tw, nil, "S-0009", "dropped", want{To: "dropped", Cancels: true, AsksReason: true}},
	} {
		d := describeMove(c.wf, c.it, c.id, c.to)
		got := want{From: d.From, To: d.To, Known: d.Known, Effects: d.Transition.Effects, Accepts: d.Accepts, Commits: d.Commits, Cancels: d.Cancels, AsksReason: d.AsksReason}
		if got.From != c.want.From || got.To != c.want.To || got.Known != c.want.Known || !slices.Equal(got.Effects, c.want.Effects) ||
			got.Accepts != c.want.Accepts || got.Commits != c.want.Commits || got.Cancels != c.want.Cancels || got.AsksReason != c.want.AsksReason {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
		if d.ID != c.id {
			t.Errorf("%s: the ID is %q", c.name, d.ID)
		}
	}
}

// S-0747: a dry run of a cancellation previews it, with the placeholder
// reason only when the transition asks one: on the baseline a story's
// cancellation does; on a workflow whose cancellation lists no reason-given
// the dry run goes to flai without a reason, still a dry run, so flai never
// cancels what was only previewed.
func TestItemMoveDryRunAsksTheReasonTheTransitionAsks(t *testing.T) {
	p := harbour(t)
	rec := &recorder{ran: Ran{Stdout: []byte(`{"id":"S-0002"}`)}}
	m := writeMethods(rec.run, time.Now, Host{})
	dryRun := func(to string) string {
		t.Helper()
		if _, e := m["item.move"](context.Background(), p, json.RawMessage(`{"id":"S-0002","to":"`+to+`","dry_run":true,"request_id":"dry-run-`+to+`"}`)); e != nil {
			t.Fatalf("item.move to %s: %+v", to, e)
		}
		return strings.Join(rec.runs[len(rec.runs)-1].Args, " ")
	}
	if args := dryRun("cancelled"); args != "move S-0002 cancelled --by=olive --reason=preview --dry-run --json" {
		t.Errorf("the baseline's dry run of a cancellation: %s", args)
	}
	withWorkflow(t, strings.ReplaceAll(testingWorkflow, "effects: [cancel], rules: [reason-given]", "effects: [cancel]"))
	if args := dryRun("dropped"); args != "move S-0002 dropped --by=olive --dry-run --json" {
		t.Errorf("the dry run of a cancellation that asks no reason: %s", args)
	}
}

// S-0753: board.limit takes the columns the project's workflow limits, so
// the lane menu sets the limit of a state the workflow adds, and refuses a
// column that takes none, naming the workflow's limited columns.
func TestBoardLimitTakesTheWorkflowsLimitedColumns(t *testing.T) {
	p := harbour(t)
	limit := func(column string) ([]string, *channel.Error) {
		rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
		_, e := writeMethods(rec.run, time.Now, Host{})["board.limit"](context.Background(), p, json.RawMessage(`{"column":"`+column+`","limit":4,`+rid+`}`))
		var args []string
		for _, r := range rec.runs {
			args = append(args, strings.Join(r.Args, " "))
		}
		return args, e
	}
	if _, e := limit("testing"); e == nil || e.Message != `"testing" has no WIP limit; only ready, in-progress, review do` {
		t.Errorf("the baseline has no testing column: %+v", e)
	}

	withWorkflow(t, testingWorkflow)
	if args, e := limit("testing"); e != nil || len(args) != 1 || args[0] != "board limit --json -- testing 4" {
		t.Errorf("a column the workflow limits: %+v %v", e, args)
	}
	args, e := limit("backlog")
	if e == nil || e.Code != channel.CodeInvalidParams || e.Message != `"backlog" has no WIP limit; only ready, in-progress, testing, acceptance-review do` || len(args) != 0 {
		t.Errorf("a column the workflow does not limit: %+v %v", e, args)
	}
}

// ADR-0402 § 2: the dispatcher's refusal of a host action that is off keeps
// action and enable and carries the action that turns it on, served; one
// kept to a shell, settings, carries the guide's reason and no action, for
// this project's settings and every project's alike.
func TestTurnOnDispatcherRefusalsCarryWhatTurnsTheActionOn(t *testing.T) {
	p := withDocs(t)
	rec := &recorder{ran: Ran{Stdout: []byte(`{"ok":true}`)}}
	settingsHere := Host{Enabled: func(a, root string) bool { return a == ActionSettings && root == p.Root }}
	call := func(host Host, method, params string) map[string]any {
		t.Helper()
		_, e := writeMethods(rec.run, time.Now, host)[method](context.Background(), p, json.RawMessage(params))
		if e == nil || e.Code != Disabled {
			t.Fatalf("%s: want Disabled, got %+v", method, e)
		}
		data, _ := e.Data.(map[string]any)
		return data
	}

	data := call(settingsHere, "plan.run", `{"id":"E-0001",`+rid+`}`)
	acts, _ := data["actions"].([]ServedAction)
	if data["action"] != ActionPlan || data["enable"] != EnableCommand(ActionPlan) || data["reason"] != nil || len(acts) != 1 {
		t.Fatalf("plan off: %+v", data)
	}
	if a := acts[0]; a.Method != "settings.action" || a.Params["action"] != ActionPlan || a.Params["on"] != true || a.HostAction != ActionSettings || !a.Enabled {
		t.Errorf("plan off is turned on by settings.action, served: %+v", a)
	}

	data = call(Host{}, "settings.action", `{"action":"push","on":true,`+rid+`}`)
	if _, has := data["actions"]; has || data["action"] != ActionSettings || data["enable"] != EnableCommand(ActionSettings) || data["reason"] != shellReasons[ActionSettings] || data["guide"] != shellGuide {
		t.Errorf("settings off carries the guide's reason and no action: %+v", data)
	}

	data = call(settingsHere, "settings.check", good["settings.check"].params)
	if _, has := data["actions"]; has || data["hostwide"] != true || data["enable"] != EnableEverywhere(ActionSettings) || data["reason"] != shellReasons[ActionSettings] || data["guide"] != shellGuide {
		t.Errorf("settings off for every project carries the guide's reason, hostwide, and no action: %+v", data)
	}
	if len(rec.runs) != 0 {
		t.Errorf("a refused write ran %+v", rec.runs)
	}
}

// ADR-0402 § 1: a write done in flai serve's process, as the merge queue's
// are, whose refusal's struct data names actions answers them served, and a
// repeat of it is answered the same; struct data that names none is answered
// as it was.
func TestTurnOnDispatcherServesTheActionsOfAStructRefusal(t *testing.T) {
	p := withDocs(t)
	type queueLike struct {
		Text    string           `json:"text"`
		Actions []actions.Action `json:"actions,omitempty"`
	}
	plain := &queueLike{Text: "not eligible"}
	refusal := func(d any) spec {
		return spec{build: func(channel.Project, json.RawMessage) ([]string, string, *channel.Error) { return nil, "", nil },
			do: func(context.Context, Host, channel.Project, json.RawMessage) (any, *channel.Error) {
				return nil, &channel.Error{Code: Refused, Message: "no", Data: d}
			}}
	}
	host := Host{Enabled: func(a, _ string) bool { return a == ActionMergeQueue }}
	m := methodsFrom(map[string]spec{
		"turnon.with":    refusal(&queueLike{Text: "held", Actions: []actions.Action{actions.ResumeQueue()}}),
		"turnon.without": refusal(plain),
	}, nil, time.Now, host)
	for range 2 {
		_, e := m["turnon.with"](context.Background(), p, json.RawMessage(`{`+rid+`}`))
		data, _ := e.Data.(map[string]any)
		acts, _ := data["actions"].([]ServedAction)
		if data["text"] != "held" || len(acts) != 1 || acts[0].Method != "queue.hold" || acts[0].HostAction != ActionMergeQueue || !acts[0].Enabled {
			t.Fatalf("a struct refusal's actions are served: %+v", e)
		}
	}
	if _, e := m["turnon.without"](context.Background(), p, json.RawMessage(`{`+rid+`}`)); e == nil || e.Data != any(plain) {
		t.Errorf("a struct refusal with no actions is answered as it was: %+v", e)
	}
}

// S-1075, ADR-0408: thread.resolve with no reason on a thread whose waiver is
// not settled is Refused in flai's words, with the action that waives served;
// with a reason it passes the reason on.
func TestThreadResolveRefusalCarriesTheWaiveAction(t *testing.T) {
	p := withDocs(t)
	reason := "TH-0001 asks the operator to waive acceptance criteria of S-0001, and criterion 2 is neither ticked nor waived"
	waive := actions.WaiveCriteria("S-0001", strings.Repeat("a", 64), []int{2}, "As asked on TH-0001")
	refused, err := json.Marshal(map[string]any{"refused": map[string]any{"id": "TH-0001", "reason": reason, "actions": []any{waive}}})
	if err != nil {
		t.Fatal(err)
	}
	rec := &recorder{ran: Ran{Exit: 4, Stdout: refused, Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": reason}}}}
	_, e := writeMethods(rec.run, time.Now, Host{})["thread.resolve"](context.Background(), p, json.RawMessage(`{"id":"TH-0001",`+rid+`}`))
	if e == nil || e.Code != Refused || e.Message != reason {
		t.Fatalf("exit 4 is Refused with flai's words: %+v", e)
	}
	data, _ := e.Data.(map[string]any)
	acts, _ := data["actions"].([]ServedAction)
	if len(acts) != 1 || acts[0].Method != "item.criteria" || acts[0].Label != "Waive criterion 2" || !acts[0].Enabled {
		t.Errorf("the refusal's actions: %+v", e.Data)
	}
	rec = &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	if _, e := writeMethods(rec.run, time.Now, Host{})["thread.resolve"](context.Background(), p, json.RawMessage(`{"id":"TH-0001","reason":"Do it as worded.",`+rid+`}`)); e != nil || !slices.Contains(rec.runs[0].Args, "--reason=Do it as worded.") {
		t.Errorf("a resolve with a reason: %+v, ran %+v", e, rec.runs)
	}
}
