#!/usr/bin/env sh
# Keep the publishable Assetus backend independent from delivery and host
# modules, with a measured non-decreasing coverage floor.
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_root"

if git grep -nE 'github\.com/sneat-co/(sneat-bots|sneat-go)(/|"|$)' -- backend; then
	echo "Assetus backend boundary violation: delivery or host dependency found" >&2
	exit 1
fi

backend_imports=$(git grep -nE 'github\.com/sneat-co/[^" ]+/backend' -- backend || true)
if [ -n "$backend_imports" ]; then
	foreign_backend_imports=$(printf '%s\n' "$backend_imports" | grep -Ev 'github\.com/sneat-co/(assetus|ext-[^/]+)/backend' || true)
	if [ -n "$foreign_backend_imports" ]; then
		printf '%s\n' "$foreign_backend_imports" >&2
		echo "Assetus backend boundary violation: sibling concrete backend dependency found" >&2
		exit 1
	fi
fi

floor=$(tr -d '[:space:]' < backend/coverage_floor.txt)
coverage_file=$(mktemp)
trap 'rm -f "$coverage_file"' EXIT
(
	cd backend
	go test -coverprofile="$coverage_file" ./...
)
awk 'NR>1 && $NF==0 {print; bad=1} END{exit bad}' "$coverage_file"
coverage=$(cd backend && go tool cover -func="$coverage_file" | awk '/^total:/{gsub(/%/, "", $3); print $3}')
if [ -z "$coverage" ]; then
	echo "could not determine Assetus backend coverage" >&2
	exit 1
fi
if ! awk -v coverage="$coverage" -v floor="$floor" 'BEGIN { exit !(coverage >= floor) }'; then
	echo "Assetus backend coverage ${coverage}% is below floor ${floor}%" >&2
	exit 1
fi
printf 'Assetus backend boundary passed (coverage %s%%; floor %s%%).\n' "$coverage" "$floor"
