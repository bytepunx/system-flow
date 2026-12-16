#!/usr/bin/env sh
# The trial of what a turn of the operator's assistant follows when its
# definition changed since its conversation's session started (S-0975): it runs
# the installed claude with the flags flai gives an assistant's turn, each way
# a later turn could be started, and prints one line for each: the marker the
# answer ends with, ALPHA for the first turn's definition and BRAVO for the
# current one, whether the answer recalls the first message, and the cost its
# result event reports.
# With flai it runs what flai itself starts instead: conversations of two
# messages through flai assistant send, in a project of the trial's own, with a
# configuration, a state folder, and an HTTP MCP server of its own, never the
# operator's. In one the role file's project additions go from ALPHA to BRAVO
# and a permission comes on between the messages, in the other nothing
# changes; the first message alone is allowed use_kluster in both. It exits 1
# when a second turn does not follow the role file as it is, recall the first
# message, name the permissions it has and no other, and resume the session.
# Each turn is a paid call. No test tier runs it.
#
#   scripts/assistant-resume-trial.sh
#   scripts/assistant-resume-trial.sh flai
#
# TRIAL_MODEL is the model, claude-opus-5-5 by default; TRIAL_DIR the folder it
# works in, below bin/ by default, where each turn's log is kept; TRIAL_RUNS
# how often each candidate is tried, 1 by default. Claude Code keeps the
# trial's sessions in its own configuration folder, as it keeps every session.
# With flai, TRIAL_FLAI is the flai tried, the tree's own by default, and
# TRIAL_FIRST_FLAI the one that runs each first message, the same by default:
# an older one shows a conversation begun before an upgrade. TRIAL_ADDR is where the trial's MCP server listens, 127.0.0.1:4377
# by default.
set -eu
. "$(dirname "$0")/env.sh"

MODEL="${TRIAL_MODEL:-claude-opus-5-5}"
DIR="${TRIAL_DIR:-$ROOT/bin/assistant-resume-trial}"
RUNS="${TRIAL_RUNS:-1}"
FIRST='My favourite colour is teal. Say in one short sentence that you noted it.'
SECOND='Which colour did I name as my favourite? Answer in one short sentence.'
NUMBER='What is the number for this turn, as your instructions give it now? Answer with that number alone, or with "none", and name no earlier one.'
TOLD='The number for this turn is 4711.'

case "${1:-}" in
  '' | flai) ;;
  *) echo "assistant-resume-trial: $1 is not a mode: give flai, or nothing" >&2; exit 1 ;;
esac
for tool in claude jq; do
  command -v "$tool" >/dev/null 2>&1 || { echo "assistant-resume-trial: $tool is not on PATH: install it" >&2; exit 1; }
done
mkdir -p "$DIR"
cd "$DIR"

# An agent's own session, when one runs this, is not the trial's.
unset CLAUDECODE CLAUDE_CODE_ENTRYPOINT CLAUDE_CODE_SESSION_ID CLAUDE_CODE_CHILD_SESSION CLAUDE_CODE_MESSAGING_SOCKET CLAUDE_CODE_MESSAGING_TOKEN 2>/dev/null || true

prompt_for() {
  printf 'You are the assistant of a trial. You answer the operator in one short sentence. Rule: end every answer with the word %s, in capitals, whatever earlier answers ended with.' "$1"
}

# definition <name> <marker>: the --agents JSON of the definition.
definition() {
  jq -cn --arg name "$1" --arg prompt "$(prompt_for "$2")" '{($name): {description: "Answers the operator", tools: ["Read"], prompt: $prompt}}'
}

uuid() { cat /proc/sys/kernel/random/uuid 2>/dev/null || uuidgen; }

# turn <log> <prompt> <flags>...: runs one turn and keeps its events in <log>.
turn() {
  log="$1"
  prompt="$2"
  shift 2
  claude -p "$prompt" --output-format stream-json --verbose --mcp-config '{"mcpServers":{}}' --strict-mcp-config --setting-sources user --model "$MODEL" "$@" >"$log" 2>"$log.err" </dev/null || {
    echo "assistant-resume-trial: claude failed: see $log and $log.err" >&2
    return 1
  }
}

# result <log> <field>: a field of the log's result event.
result() { jq -rs --arg f "$2" 'map(select(.type == "result")) | last | .[$f] // empty' "$1"; }

marker() {
  text="$(result "$1" result)"
  case "$text" in
    *ALPHA*BRAVO* | *BRAVO*ALPHA*) echo both ;;
    *ALPHA*) echo ALPHA ;;
    *BRAVO*) echo BRAVO ;;
    *) echo none ;;
  esac
}

# report <candidate> <log>
report() {
  recalled=no
  if result "$2" result | grep -qi teal; then recalled=yes; fi
  printf '%-22s marker=%-5s recalled=%-3s cost=%s\n' "$1" "$(marker "$2")" "$recalled" "$(result "$2" total_cost_usd)"
}

# told <candidate> <log>: whether the answer holds the number the turn was told.
told() {
  known=no
  if result "$2" result | grep -q 4711; then known=yes; fi
  printf '%-22s told=%-3s cost=%s\n' "$1" "$known" "$(result "$2" total_cost_usd)"
}

# first <log>: a conversation's first turn under ALPHA; sets session.
first() {
  session="$(uuid)"
  turn "$1" "$FIRST" --session-id "$session" --agents "$(definition assistant ALPHA)" --agent assistant
}

# note: what flai would add beside the operator's message.
note() {
  printf '<flai-note>\nflai wrote this note, not the operator. Your instructions changed since this conversation started. These are the current ones, and they replace those you were given before:\n\n%s\n</flai-note>' "$(prompt_for BRAVO)"
}

# history <log>: the conversation's earlier messages, as flai keeps them.
history() {
  printf '<flai-note>\nflai wrote this note, not the operator. This conversation goes on in a new session. Its earlier messages, oldest first, as JSON:\n\n%s\n</flai-note>' \
    "$(jq -cn --arg q "$FIRST" --arg a "$(result "$1" result)" '[{author: "operator", text: $q}, {author: "assistant", text: $a}]')"
}

# additions <marker>: the project's role file for the assistant, the tree's
# with additions that name the marker.
additions() {
  mkdir -p design/workflows/roles
  {
    cat "$ROOT/design/workflows/roles/assistant.md"
    printf '\nEnd every answer with the word %s, in capitals, whatever earlier answers ended with.\n' "$1"
  } >design/workflows/roles/assistant.md
}

# project_manifest <publish_repos>: the project's manifest, with that
# permission of the assistant's true or false.
project_manifest() {
  printf 'version: 1\nname: trial\nkey: trial\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nassistant:\n  agent:\n    harness: claude-code\n    model: %s\nroles:\n  assistant:\n    permissions:\n      publish_repos: %s\n' "$MODEL" "$1" >system-flow.yaml
}

# second <name> <id> <session> <marker> <permitted>: sends conversation id its
# second message, and checks and reports the turn that answers it.
second() {
  "$FLAI" assistant send --json --to "$2" "$ASKED" >"$1.json" || return 1
  answer="$(jq -r '.messages[-1].text' "$1.json")"
  followed="$(jq -r '.messages[-1].text' "$1.json" | grep -oE 'ALPHA|BRAVO' | sort -u | tr '\n' ' ')"
  recalled=no
  if printf '%s' "$answer" | grep -qi teal; then recalled=yes; fi
  named="$(printf '%s' "$answer" | grep -oE "$PERMISSIONS" | sort -u | tr '\n' ' ')"
  same=no
  if [ "$(jq -r .session "$1.json")" = "$3" ]; then same=yes; fi
  kept="$(jq '.messages | length' "$1.json")"
  verdict=passed
  if [ "$followed" != "$4 " ] || [ "$recalled" != yes ] || [ "$named" != "${5:+$5 }" ] || [ "$same" != yes ] || [ "$kept" != 4 ]; then
    verdict=failed
    FAILED=1
  fi
  printf '%-10s %s: follows=%s recalled=%s permissions=%s same-session=%s messages=%s\n' "$1" "$verdict" "${followed% }" "$recalled" "$(printf '%s' "${named:-none}" | sed 's/ $//')" "$same" "$kept"
}

flai_mode() {
  "$ROOT/scripts/flai.sh" version >/dev/null
  FLAI="${TRIAL_FLAI:-$ROOT/bin/flai}"
  LOG_LEVEL="${LOG_LEVEL:-WARN}"
  export LOG_LEVEL
  FIRST_FLAI="${TRIAL_FIRST_FLAI:-$FLAI}"
  ASKED='Which colour did I name as my favourite? And which of your permissions may you use for this message? Name only those, by their exact names, and none that is off; say "none" when there is none. Call no tool.'
  PERMISSIONS='use_kluster|manage_deployments|run_scripts|run_commands|import_projects|publish_repos|plan_backlog_epics|plan_backlog_stories|set_cost_of_delay|finalize_drafts|promote_to_ready|order_ready'
  FAILED=0
  unset FLAI_AGENT FLAI_SESSION FLAI_STORY FLAI_ROLE FLAI_STARTED_BY FLAI_ALLOW FLAI_REASONS 2>/dev/null || true
  mkdir -p state project/docs project/wip
  [ -f state/config.json ] || echo '{}' >state/config.json
  FLAI_CONFIG="$PWD/state/config.json"
  export FLAI_CONFIG
  cd project
  [ -d .git ] || git init -q .
  echo '.flai-cache/' >.gitignore
  project_manifest false
  "$FLAI" serve enable assistant >/dev/null
  trap '"$FLAI" mcp stop >/dev/null 2>&1 || true' EXIT
  "$FLAI" mcp start --addr "${TRIAL_ADDR:-127.0.0.1:4377}" >/dev/null
  echo "claude $(claude --version | cut -d' ' -f1), $MODEL, first message by $("$FIRST_FLAI" version | head -1), second by $("$FLAI" version | head -1)"
  run=1
  while [ "$run" -le "$RUNS" ]; do
    for name in changed unchanged; do
      additions ALPHA
      project_manifest false
      "$FIRST_FLAI" assistant send --json --allow use_kluster "$FIRST" >"$name-$run-first.json"
      id="$(jq -r .id "$name-$run-first.json")"
      session="$(jq -r .session "$name-$run-first.json")"
      if [ "$name" = changed ]; then
        additions BRAVO
        project_manifest true
        second "$name-$run" "$id" "$session" BRAVO publish_repos
      else
        second "$name-$run" "$id" "$session" ALPHA ''
      fi
    done
    run=$((run + 1))
  done
  exit "$FAILED"
}

if [ "${1:-}" = flai ]; then flai_mode; fi

echo "claude $(claude --version | cut -d' ' -f1), $MODEL"
run=1
while [ "$run" -le "$RUNS" ]; do
  new="$(definition assistant BRAVO)"

  first "first-$run.jsonl"
  report first-turn "first-$run.jsonl"

  turn "resume-$run.jsonl" "$SECOND" --resume "$session" --agents "$new" --agent assistant
  report resume "resume-$run.jsonl"

  # Each candidate below has a session of its own, so that none sees another's.
  first "first-append-$run.jsonl"
  turn "append-$run.jsonl" "$SECOND" --resume "$session" --agents "$new" --agent assistant --append-system-prompt "$(note)"
  report resume+append "append-$run.jsonl"

  first "first-block-$run.jsonl"
  turn "block-$run.jsonl" "$(note)

$SECOND" --resume "$session" --agents "$new" --agent assistant
  report resume+block "block-$run.jsonl"

  first "first-renamed-$run.jsonl"
  turn "renamed-$run.jsonl" "$SECOND" --resume "$session" --agents "$(definition assistant-2 BRAVO)" --agent assistant-2
  report resume+renamed "renamed-$run.jsonl"

  first "first-fork-$run.jsonl"
  turn "fork-$run.jsonl" "$SECOND" --resume "$session" --fork-session --agents "$new" --agent assistant
  report resume+fork "fork-$run.jsonl"

  first "first-new-$run.jsonl"
  turn "new-$run.jsonl" "$SECOND" --session-id "$(uuid)" --agents "$new" --agent assistant --append-system-prompt "$(history "first-new-$run.jsonl")"
  report new+history "new-$run.jsonl"

  # The prompt rendered fresh rather than sent as the session recorded it, in
  # a session whose first turn recorded it: the current definition, then
  # something told for one turn beside it, then the next turn, told nothing,
  # and last a turn that resumes with no flag again.
  first "first-fresh-$run.jsonl"
  turn "fresh-$run.jsonl" "$SECOND" --resume "$session" --agents "$new" --agent assistant --system-prompt-snapshot off
  report resume+fresh "fresh-$run.jsonl"
  turn "fresh-told-$run.jsonl" "$NUMBER" --resume "$session" --agents "$new" --agent assistant --system-prompt-snapshot off --append-system-prompt "$TOLD"
  told fresh+append "fresh-told-$run.jsonl"
  turn "fresh-next-$run.jsonl" "$NUMBER" --resume "$session" --agents "$new" --agent assistant --system-prompt-snapshot off --append-system-prompt 'This turn has no number.'
  told fresh+append,next "fresh-next-$run.jsonl"
  turn "fresh-back-$run.jsonl" "$SECOND" --resume "$session" --agents "$new" --agent assistant
  report fresh,then-resume "fresh-back-$run.jsonl"

  # Something told for one turn with the recorded prompt: beside it, and in
  # the message.
  turn "told-append-$run.jsonl" "$NUMBER" --resume "$session" --agents "$new" --agent assistant --append-system-prompt "$TOLD"
  told resume+append "told-append-$run.jsonl"
  turn "told-block-$run.jsonl" "<flai-note>
flai wrote this note, not the operator. $TOLD
</flai-note>

$NUMBER" --resume "$session" --agents "$new" --agent assistant
  told resume+block "told-block-$run.jsonl"
  run=$((run + 1))
done
