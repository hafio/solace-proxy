#!/usr/bin/env bash
# Dev tasks. The only place that knows how to build/test/lint/scan this repo.
# CI calls task names only. Keep dev.ps1 behaviourally identical.
#
# The toolchain is pinned by go.mod's `toolchain` directive; the tools
# (staticcheck, errcheck, govulncheck) are go.mod `tool` directives, run as
# `go tool <name>`.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
LOG_DIR="$SCRIPT_DIR/logs"
DIST="$REPO_ROOT/dist"
mkdir -p "$LOG_DIR"
cd "$REPO_ROOT"

export NO_COLOR=1

# Toolchain parity with CI: when go.mod carries a `toolchain` directive it is
# the single pin, and GOTOOLCHAIN makes any go binary honour it exactly. Set
# only when unset, so an exported value wins.
if [ -z "${GOTOOLCHAIN:-}" ] && [ -f "$REPO_ROOT/go.mod" ]; then
  t="$(sed -n 's/^toolchain //p' "$REPO_ROOT/go.mod")"
  [ -n "$t" ] && export GOTOOLCHAIN="$t"
fi

# --- output helpers ---------------------------------------------------------
c() { printf '\033[%sm%s\033[0m\n' "$1" "$2"; }
step() { c '1;36' "==> $*"; }
ok()   { c '1;32' "ok: $*"; }
warn() { c '1;33' "warn: $*"; }
die()  { c '1;31' "error: $*"; exit 1; }

now() { date +%Y-%m-%dT%H:%M:%S%z; }

# Truncate this task's log with a header, then everything tees onto it.
log_begin() {
  printf '=== %s | %s ===\n' "$(now)" "$1" > "$LOG_DIR/$1.log"
}

# finish <task> <exit-code> <elapsed-seconds>
finish() {
  local task=$1 code=$2 secs=$3 status
  if [ "$code" -eq 0 ]; then status=OK; else status="FAILED (exit $code)"; fi
  printf '%s | %s | %ss | %s\n' "$(now)" "$task" "$secs" "$status" \
    | tee -a "$LOG_DIR/$task.log"
}

# Strip ANSI/CSI so logs stay readable plain text.
strip_csi() { sed -E $'s/\x1b\\[[0-9;?]*[a-zA-Z]//g'; }

# run <task> <cmd...> -- tees combined output, returns the command's code.
run() {
  local task=$1; shift
  "$@" 2>&1 | strip_csi | tee -a "$LOG_DIR/$task.log"
  return "${PIPESTATUS[0]}"
}

# logline <task> <text> -- one line to the console and to the task's log.
logline() { printf '%s\n' "$2" | tee -a "$LOG_DIR/$1.log"; }

# --- project ----------------------------------------------------------------
CMD_PKG=./cmd/solace-proxy
BIN_BASE=solace-proxy
IMAGE_NAME=solace-proxy:dev
COMPOSE_FILE=deploy/dev/compose.yaml

# The git tag is the version, as-is (v1.2.3). An exported VERSION or COMMIT
# wins, so a release never depends on `git describe` seeing history; a local
# build describes the work tree. The stamps reach the linker and docker as
# arguments, so each one is held to a plain charset before anything runs.
VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || true)}"
COMMIT="${COMMIT:-$(git rev-parse HEAD 2>/dev/null || true)}"
[ -n "$VERSION" ] || VERSION=dev
[ -n "$COMMIT" ] || COMMIT=unknown
check_stamp() {
  case "$2" in
    [A-Za-z0-9]*) ;;
    *) die "$1 '$2' must start with a letter or digit; export a plain value such as v1.2.3" ;;
  esac
  case "$2" in
    *[!A-Za-z0-9._+-]*) die "$1 '$2' has characters outside [A-Za-z0-9._+-]; export a plain value such as v1.2.3" ;;
  esac
}
check_stamp VERSION "$VERSION"
check_stamp COMMIT "$COMMIT"
# Images drop the leading v (registry convention). The dev image is tagged
# :dev; release tags are derived by the tag workflow from the same rule.
IMAGE_TAG="${VERSION#v}"

# The coverage floor is the last total a PASSING run recorded: every run
# writes the floor it inherited first and its own total only when it passed,
# so the last `floor:` line is the bar. Read now -- log_begin truncates cov.log
# before task_cov runs.
PREV_FLOOR="$(sed -n 's/^floor: \([0-9.][0-9.]*\)% .*/\1/p' "$LOG_DIR/cov.log" 2>/dev/null | tail -n 1)"

# --- target resolution ------------------------------------------------------
# CI sets TARGET_OS/TARGET_ARCH; unset means host (go's own GOOS/GOARCH).
# Resolved inside task_build so the other tasks never need go to answer.
# resolve_target sets T_OS, T_ARCH and BIN_NAME, or logs why it cannot.
resolve_target() {
  T_OS="${TARGET_OS:-}"
  T_ARCH="${TARGET_ARCH:-}"
  [ -n "$T_OS" ]   || T_OS="$(go env GOOS)"
  [ -n "$T_ARCH" ] || T_ARCH="$(go env GOARCH)"
  case "$T_OS$T_ARCH" in
    ''|*[!a-z0-9]*)
      logline build "error: TARGET_OS '$T_OS' / TARGET_ARCH '$T_ARCH' must be lowercase letters and digits (for example linux and amd64)"
      return 1 ;;
  esac
  BIN_NAME="$BIN_BASE-$T_OS-$T_ARCH"
  [ "$T_OS" = "windows" ] && BIN_NAME="$BIN_NAME.exe"
  return 0
}

# --- tasks ------------------------------------------------------------------
task_build() {
  # Compile check of every package (tools included), then the product binary.
  run build go build ./... || return $?
  resolve_target || return 1
  mkdir -p "$DIST"
  run build env CGO_ENABLED=0 GOOS="$T_OS" GOARCH="$T_ARCH" \
    go build -trimpath \
    -ldflags "-s -w -X main.version=$VERSION -X main.commit=$COMMIT" \
    -o "$DIST/$BIN_NAME" "$CMD_PKG"
}

task_vet() {
  local code=0 out e
  local -a targets=()
  run vet env GOOS=linux go vet ./... || code=$?
  run vet env GOOS=windows go vet ./... || code=$?
  # gofmt walks hidden directories, which the go tool leaves out of ./...;
  # hand it the visible top-level entries only, so scratch checkouts under a
  # dot-directory (agent worktrees, for one) never reach the gate.
  for e in *; do
    if [ -d "$e" ] || [ "${e%.go}" != "$e" ]; then targets+=("$e"); fi
  done
  # gofmt -l exits 0 either way, so a listed file is the failure.
  out=""
  if [ "${#targets[@]}" -gt 0 ]; then
    out="$("$(go env GOROOT)/bin/gofmt" -l "${targets[@]}" 2>&1)" || code=1
  fi
  if [ -n "$out" ]; then
    logline vet 'gofmt: these files are not formatted (fix with gofmt -w):'
    logline vet "$out"
    code=1
  fi
  # Pinned as go.mod tool directives, so the toolchain pin applies to them too.
  run vet go tool staticcheck ./... || code=$?
  run vet go tool errcheck ./... || code=$?
  return $code
}

# go_test <task> [extra go test flags...] -- the suite, under the race detector
# wherever a C compiler exists. CI must not pass without it.
go_test() {
  local task=$1; shift
  # The integration suite waits about 2 s for each refused connect on Windows.
  if command -v gcc >/dev/null 2>&1; then
    run "$task" env CGO_ENABLED=1 go test -race -count=1 -timeout=20m "$@" ./...
  elif [ -n "${CI:-}" ]; then
    logline "$task" "error: go test: no gcc on PATH, and CI must run the race detector"
    return 1
  else
    logline "$task" "go test: -race skipped, no gcc on PATH"
    run "$task" go test -count=1 -timeout=20m "$@" ./...
  fi
}

task_test() {
  # With cov queued in this invocation the suite runs once, there.
  if [ -n "${COV_QUEUED:-}" ]; then
    logline test "suite: skipped here, cov runs it"
    return 0
  fi
  go_test test
}

task_cov() {
  local prof="$REPO_ROOT/coverage.out" html="$REPO_ROOT/coverage.html" total
  if [ -n "$PREV_FLOOR" ]; then logline cov "floor: ${PREV_FLOOR}% (inherited)"; fi
  go_test cov -covermode=atomic -coverprofile="$prof" || return $?
  run cov go tool cover -html="$prof" -o "$html" || return $?
  total="$(go tool cover -func="$prof" | awk '/^total:/ { sub(/%/, "", $NF); print $NF }')"
  if [ -z "$total" ]; then
    logline cov "cov: no total in the coverage profile $prof"
    return 1
  fi
  logline cov "coverage total: ${total}%"
  if [ -n "$PREV_FLOOR" ] && awk -v n="$total" -v f="$PREV_FLOOR" 'BEGIN { exit !(n + 0 < f + 0) }'; then
    logline cov "cov: total ${total}% is below the floor ${PREV_FLOOR}%: add the missing tests, or state the drop in the change and delete scripts/logs/cov.log"
    return 1
  fi
  logline cov "floor: ${total}% (recorded)"
}

# build_image <log-task> -- the actual build, logged under the calling task so
# a standalone `scan` never appends to a stale image.log.
build_image() {
  run "$1" docker build --progress=plain \
    --build-arg "VERSION=$VERSION" --build-arg "COMMIT=$COMMIT" \
    -t "$IMAGE_NAME" "$REPO_ROOT"
}

task_image() {
  build_image image
}

# docker_os -- asks the daemon for its OS type. Sets DOCKER_OS on success; on
# failure (no docker, or no reachable daemon) sets DOCKER_WHY and returns 1.
DOCKER_OS=""
DOCKER_WHY=""
docker_os() {
  local out
  DOCKER_OS=""
  command -v docker >/dev/null 2>&1 || { DOCKER_WHY="docker not on PATH"; return 1; }
  if ! out="$(docker info --format '{{.OSType}}' 2>&1)"; then
    DOCKER_WHY="$(printf '%s\n' "$out" | head -n 1)"
    return 1
  fi
  DOCKER_OS="$(printf '%s\n' "$out" | head -n 1)"
  return 0
}

# One task, every applicable check. FATAL on fixable CVEs.
#  1. govulncheck through the go.mod tool directive (`go tool`, never
#     `go run pkg@version`, which ignores the toolchain pin).
#  2. trivy over a freshly built image, never a stale one. Linux daemon only:
#     another OS type skips it with a warning; no daemon at all is a failure.
task_scan() {
  local code=0
  run scan go tool govulncheck ./... || code=$?

  if ! docker_os; then
    logline scan "error: no docker daemon reachable (${DOCKER_WHY}); start Docker (or the docker service) and re-run scan"
    return 1
  fi
  if [ "$DOCKER_OS" != linux ]; then
    logline scan "warn: docker daemon OS type is '$DOCKER_OS', not linux; skipping the image half of scan"
    return $code
  fi

  # Image half: never against a stale image -- build first, because `image`
  # is not in `all`.
  build_image scan || return $?
  # --pull=always matters more than the tag: without it docker reuses
  # whatever :latest resolved to months ago -- unpinned AND stale. The
  # docker.sock mount lets the containerised trivy see the image just built.
  run scan docker run --rm --pull=always -e NO_COLOR=1 \
    -v /var/run/docker.sock:/var/run/docker.sock \
    aquasec/trivy:latest image \
    --quiet --exit-code 1 --severity HIGH,CRITICAL --ignore-unfixed \
    "$IMAGE_NAME" || code=$?
  return $code
}

# compose_task <task> <compose args...> -- the dev stack arrives in a later
# work order; until its file exists the task warns and skips.
compose_task() {
  local task=$1; shift
  if [ ! -f "$REPO_ROOT/$COMPOSE_FILE" ]; then
    logline "$task" "warn: $COMPOSE_FILE not found; skipping $task"
    return 0
  fi
  run "$task" docker compose -f "$COMPOSE_FILE" "$@"
}

task_up()   { compose_task up up -d --build; }
task_down() { compose_task down down; }

# Local only: the graph is a developer artifact, not a CI output.
task_graphify() {
  [ -n "${CI:-}" ] && { warn "graphify is local-only; skipping in CI"; return 0; }
  command -v graphify >/dev/null || { warn "graphify not on PATH; skipping"; return 0; }
  run graphify graphify update .
}

# --- dispatch ---------------------------------------------------------------
ALL="build vet test"
FULL="build vet test cov image scan graphify"

usage() {
  cat <<EOF
usage: $(basename "$0") <task>...

  build vet test cov scan image up down graphify
  all   = $ALL            (what CI runs, as: all cov scan)
  full  = $FULL           (pre-tag sweep)
EOF
}

expand() {
  case "$1" in
    all)  echo "$ALL" ;;
    full) echo "$FULL" ;;
    *)    echo "$1" ;;
  esac
}

# Exact, case-sensitive match against the fixed list; nothing else is ever
# turned into a function name or a command.
known_task() {
  case "$1" in
    build|vet|test|cov|scan|image|up|down|graphify) return 0 ;;
    *) return 1 ;;
  esac
}

[ $# -eq 0 ] && { usage; exit 0; }
case "${1:-}" in -h|--help|help) usage; exit 0 ;; esac

TASKS=""
for a in "$@"; do TASKS="$TASKS $(expand "$a")"; done

# Every name is checked before anything runs, so a typo late in the list fails
# at once rather than after the tasks ahead of it.
COV_QUEUED=""
for task in $TASKS; do
  known_task "$task" || die "unknown task: $task"
  if [ "$task" = cov ]; then COV_QUEUED=1; fi
done

FAILED=0
for task in $TASKS; do
  step "$task"
  log_begin "$task"
  start=$SECONDS
  code=0
  "task_$task" || code=$?
  finish "$task" "$code" "$((SECONDS - start))"
  if [ "$code" -ne 0 ]; then
    FAILED=1
    warn "$task failed; stopping"
    break   # build/vet/test/scan are all fatal
  fi
  ok "$task"
done
exit "$FAILED"
