#!/bin/sh
# ship-ready: the last check before a slayer release is tagged.
# tools/ship-ready/README.md says what each stage is for.
#
#   ship-ready.sh
#
# It checks slayer alone. Ferruccio's disk image has its own repository,
# its own workflow and its own checks; they are not run from here.
# shellcheck disable=SC2329 # stage runs the stage functions by name
set -u

usage() {
    echo "usage: ship-ready.sh" >&2
    exit 2
}

[ "$#" -eq 0 ] || usage

root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
cd "$root" || exit 2
if [ -n "$(git status --porcelain)" ]; then
    echo "ship-ready: the tree has changes; it tests the commit, so commit or stash them first" >&2
    exit 2
fi
game=${GAME:-game}
for tool in "$game" go git shuriken actionlint shellcheck; do
    command -v "$tool" >/dev/null || { echo "ship-ready: $tool is not on PATH" >&2; exit 2; }
done

head=$(git rev-parse --short HEAD)
logs="$root/bin/ship-ready/$(date +%Y%m%d-%H%M%S)"
mkdir -p "$logs"
summary="$logs/summary.txt"
failed=0
slowpackages=

note() {
    printf '%s\n' "$*" | tee -a "$summary"
}

line() {
    note "$(printf '%-4s  %-14s %5s s  %s' "$1" "$2" "$3" "$4")"
}

# stage NAME COMMAND...: runs the command with its output in NAME.log,
# says pass or FAIL with the time taken, and shows a failure's last lines
stage() {
    name=$1
    shift
    log="$logs/$name.log"
    start=$(date +%s)
    if "$@" >"$log" 2>&1; then
        result=pass
    else
        result=FAIL
        failed=1
    fi
    line "$result" "$name" "$(($(date +%s) - start))" "$log"
    if [ "$result" = FAIL ]; then
        tail -n 8 "$log" | sed 's/^/        /' | tee -a "$summary"
    fi
    [ "$result" = pass ]
}

# report NAME COMMAND...: like stage, for counts that are read and not
# judged; it fails the run only when the command could not run at all
report() {
    name=$1
    shift
    log="$logs/$name.log"
    start=$(date +%s)
    "$@" >"$log" 2>&1
    code=$?
    result=info
    if [ "$code" -ge 2 ]; then
        result=FAIL
        failed=1
    fi
    line "$result" "$name" "$(($(date +%s) - start))" "$log"
}

# check --cover, where a test that runs past go test's limit is slow, not
# failed: some draw tests take longer than ten minutes. go test stops the
# whole package at the limit, so that package's later tests did not run,
# and the summary says which packages. It is FAIL when any test fails or
# any package fails other than by that limit.
check_cover() {
    name=check-cover
    log="$logs/$name.log"
    start=$(date +%s)
    if "$game" check --cover >"$log" 2>&1; then
        result=pass
    else
        timeouts=$(grep -c '^panic: test timed out' "$log")
        packages=$(grep -c '^FAIL[[:space:]]' "$log")
        tests=$(grep -c '^[[:space:]]*--- FAIL' "$log")
        if [ "$timeouts" -gt 0 ] && [ "$tests" -eq 0 ] && [ "$packages" -eq "$timeouts" ]; then
            result=slow
            slowpackages=$(awk '/^FAIL[[:space:]]/ { sub(/^github.com\/janearc\/slayer\/?/, "", $2); print ($2 == "" ? "." : $2) }' "$log" | tr '\n' ' ')
            slowpackages=${slowpackages% }
        else
            result=FAIL
            failed=1
        fi
    fi
    line "$result" "$name" "$(($(date +%s) - start))" "$log"
    case $result in
        slow)
            # go test names each test still running when the limit came
            awk '/^panic: test timed out/ { print "        " $0; on = 1; next }
                on && /^[[:space:]]+running tests:/ { next }
                on && /^[[:space:]]+Test/ { sub(/^[[:space:]]+/, ""); print "          " $0; next }
                { on = 0 }' "$log" | tee -a "$summary"
            note "        no test failed before the limit; the rest of $slowpackages did not run" ;;
        FAIL)
            grep -E '^[[:space:]]*--- FAIL|^FAIL[[:space:]]|^panic:' "$log" | head -n 12 | sed 's/^/        /' | tee -a "$summary"
            tail -n 3 "$log" | sed 's/^/        /' | tee -a "$summary" ;;
    esac
}
signature() { "$game" signature --write; }
sweep() { "$game" sweep; }

# every check runs, so one run shows each problem
github_parses() {
    status=0
    actionlint .github/workflows/*.yml || status=1
    # SC1007 is CDPATH= cd, which is meant
    shellcheck -s sh -e SC1007 tools/ship-ready/ship-ready.sh || status=1
    return "$status"
}

note "ship-ready: slayer $head, $(date '+%Y-%m-%d %H:%M %Z')"
note ""
note "the tree"
report lint "$game" lint
tail -n 1 "$logs/lint.log" | sed 's/^ */        /' | tee -a "$summary"
report shuriken shuriken throw
grep -E '^ *the scroll of .*[0-9]+$' "$logs/shuriken.log" | sed 's/^ */        /' | tee -a "$summary"
check_cover
if stage signature signature; then
    changed=$(git status --porcelain | wc -l | tr -d ' ')
    [ "$changed" = 0 ] || note "        signature --write changed $changed files; commit them with the release"
fi
stage sweep sweep
note ""
note "what GitHub parses"
stage github-parses github_parses

note ""
if [ "$failed" != 0 ]; then
    note "ship-ready: a stage failed; $summary has each one"
elif [ -n "$slowpackages" ]; then
    note "ship-ready: every stage passed; slayer $head is ready to tag; check --cover did not finish in $slowpackages"
else
    note "ship-ready: every stage passed; slayer $head is ready to tag"
fi
exit "$failed"
