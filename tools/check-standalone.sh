#!/bin/sh
# check-standalone.sh (Tier 0): archive each engine repo's HEAD into an
# isolated temp directory with no sibling checkouts and verify that every Go
# module builds and vets cleanly with GOWORK=off and zero cross-repo replaces.
#
# Usage:
#   sh tools/check-standalone.sh [REPO...]
#
# Environment:
#   ENGINE_DIR         Directory holding sibling engine checkouts (default: ..)
#   SLAYER_ROAD_ROOTS  Optional local bare *-road.git roots for unpublished pins
set -eu

slayer_root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
engine_dir=${ENGINE_DIR:-$(CDPATH= cd -- "$slayer_root/.." && pwd)}
road_roots=${SLAYER_ROAD_ROOTS:-}

all_repos="tooling scrith typography ninjafilm manufactory assets slayer omnipositor azazel grissom ferruccio slash local-models"
if [ "$#" -gt 0 ]; then
    repos="$*"
else
    repos="$all_repos"
fi

tmp=$(mktemp -d "${TMPDIR:-/tmp}/slayer-standalone.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT HUP INT TERM

export GOWORK=off
export GIT_TERMINAL_PROMPT=0

if [ -n "$road_roots" ]; then
    gitcfg="$tmp/road.gitconfig"
    {
        for r in $all_repos; do
            if [ -d "$road_roots/$r-road.git" ]; then
                printf '[url "%s/%s-road.git"]\n' "$road_roots" "$r"
                printf '\tinsteadOf = https://github.com/slayer-engine/%s.git\n' "$r"
                printf '\tinsteadOf = https://github.com/slayer-engine/%s\n' "$r"
            fi
        done
    } > "$gitcfg"
    export GIT_CONFIG_GLOBAL="$gitcfg"
    export GOPRIVATE="github.com/slayer-engine/*"
    export GONOSUMDB="github.com/slayer-engine/*"
fi

failed=0
checked=0
t0=$(date +%s)

for repo in $repos; do
    src="$engine_dir/$repo"
    if [ ! -d "$src/.git" ]; then
        printf 'FAIL  %-24s  missing git checkout at %s\n' "$repo" "$src" >&2
        failed=1
        continue
    fi

    iso="$tmp/$repo"
    mkdir -p "$iso"
    git -C "$src" archive HEAD | tar -xf - -C "$iso"
    iso_real=$(CDPATH= cd -- "$iso" && pwd -P)

    # Reject any cross-repo relative replace directives pointing outside the repo.
    bad_replaces=""
    for gomod in $(find "$iso" -maxdepth 3 -name go.mod ! -path '*/third_party/*' | sort); do
        moddir=$(dirname "$gomod")
        while IFS= read -r line; do
            target=$(printf '%s\n' "$line" | awk -F '=>' '{gsub(/^[[:space:]]+|[[:space:]]+$/, "", $2); print $2}')
            case "$target" in
                ../*|..|./*)
                    resolved=$(CDPATH= cd -- "$moddir" && CDPATH= cd -- "$target" 2>/dev/null && pwd -P || true)
                    case "$resolved" in
                        "$iso_real"|"$iso_real"/*) ;;
                        *)
                            # Allow ./third_party/gogpu (populated by patch-gogpu.sh)
                            if [ "$target" != "./third_party/gogpu" ]; then
                                bad_replaces="${bad_replaces}${gomod#"$iso"/}: ${line}
"
                            fi
                            ;;
                    esac
                    ;;
            esac
        done <<EOF
$(grep -E '^replace[[:space:]]' "$gomod" || true)
EOF
    done
    if [ -n "$bad_replaces" ]; then
        printf 'FAIL  %-24s  cross-repo replace directive(s):\n%s' "$repo" "$bad_replaces" >&2
        failed=1
        continue
    fi

    if [ "$repo" = "ferruccio" ] && [ -f "$iso/scripts/patch-gogpu.sh" ]; then
        if ! (cd "$iso" && sh scripts/patch-gogpu.sh >"$tmp/$repo.patch.log" 2>&1); then
            printf 'FAIL  %-24s  patch-gogpu.sh failed\n' "$repo" >&2
            tail -n 20 "$tmp/$repo.patch.log" >&2
            failed=1
            continue
        fi
    fi

    for gomod in $(find "$iso" -maxdepth 3 -name go.mod ! -path '*/third_party/*' | sort); do
        moddir=$(dirname "$gomod")
        rel=${moddir#"$iso"}
        label="$repo$rel"
        checked=$((checked + 1))
        m0=$(date +%s)
        log="$tmp/$(printf '%s' "$label" | tr '/' '_').log"
        if (cd "$moddir" && go build ./... && go vet ./...) >"$log" 2>&1; then
            dt=$(($(date +%s) - m0))
            printf 'PASS  %-24s  %3ds\n' "$label" "$dt"
        else
            dt=$(($(date +%s) - m0))
            printf 'FAIL  %-24s  %3ds\n' "$label" "$dt" >&2
            tail -n 25 "$log" | sed 's/^/  /' >&2
            failed=1
        fi
    done
done

total=$(($(date +%s) - t0))
if [ "$failed" -eq 0 ]; then
    printf '\ncheck-standalone: PASS (%d modules in %ds)\n' "$checked" "$total"
else
    printf '\ncheck-standalone: FAIL (%d modules checked in %ds)\n' "$checked" "$total" >&2
fi
exit "$failed"
