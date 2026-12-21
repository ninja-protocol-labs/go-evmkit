#!/usr/bin/env bash
# Runs every Fuzz target in the given packages (default ./...), JOBS targets at a time.
# FUZZTIME is per target, PARALLEL is the worker count inside each target, so peak load is about JOBS*PARALLEL.
#
#   scripts/fuzz.sh                         every package
#   scripts/fuzz.sh ./core/... ./tx         some packages
#   FUZZTIME=5s JOBS=8 scripts/fuzz.sh      shorter and wider
#   RUN='^FuzzHash$' scripts/fuzz.sh ./standards/eip191
set -u

FUZZTIME=${FUZZTIME:-30s}
PARALLEL=${PARALLEL:-2}

# Worker mode: xargs calls this script back once per target as --one <pkg> <target>.
if [ "${1:-}" = "--one" ]; then
	pkg=$2
	name=$3
	log="$FUZZ_TMP/$(echo "$pkg.$name" | tr / _).log"
	if go test -run '^$' -fuzz "^$name\$" -fuzztime="$FUZZTIME" -parallel="$PARALLEL" "$pkg" >"$log" 2>&1; then
		echo "ok   $pkg $name"
	else
		echo "FAIL $pkg $name"
		tail -n 30 "$log" | sed 's/^/    /'
		touch "$log.fail"
	fi
	touch "$log.done"
	exit 0
fi

JOBS=${JOBS:-$(($(getconf _NPROCESSORS_ONLN) / PARALLEL))}
RUN=${RUN:-^Fuzz}
[ "$JOBS" -ge 1 ] || JOBS=1
[ $# -gt 0 ] || set -- ./...

list=$(go list -f '{{.ImportPath}} {{.Dir}}' "$@") || exit 1
targets=$(echo "$list" | while read -r pkg dir; do
	for f in "$dir"/*_test.go; do
		[ -f "$f" ] && sed -n 's/^func \(Fuzz[A-Za-z0-9_]*\)(.*/\1/p' "$f"
	done | grep -E "$RUN" | sort -u | sed "s|^|$pkg |"
done)
total=$(echo "$targets" | grep -c .)
if [ "$total" -eq 0 ]; then
	echo "no fuzz targets match $RUN in $*"
	exit 0
fi
echo "fuzzing $total targets, $FUZZTIME each, JOBS=$JOBS PARALLEL=$PARALLEL"

FUZZ_TMP=$(mktemp -d)
trap 'rm -rf "$FUZZ_TMP"' EXIT
start=$(date +%s)

export FUZZTIME PARALLEL FUZZ_TMP
echo "$targets" | xargs -P "$JOBS" -L 1 "$0" --one
status=$?

failed=$(find "$FUZZ_TMP" -name '*.fail' | wc -l | tr -d ' ')
finished=$(find "$FUZZ_TMP" -name '*.done' | wc -l | tr -d ' ')
echo "$((finished - failed)) ok, $failed failed, $((total - finished)) not run in $(($(date +%s) - start))s"
if [ "$status" -ne 0 ] || [ "$finished" -ne "$total" ]; then
	echo "xargs exited $status and only $finished of $total targets finished"
	exit 1
fi
if [ "$failed" -ne 0 ]; then
	echo "failing inputs are saved under each package's testdata/fuzz"
	exit 1
fi
