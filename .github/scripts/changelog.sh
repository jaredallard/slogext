#!/usr/bin/env bash
# Generates CHANGELOG.md using git-cliff. Arguments are passed through
# to git-cliff.
#
# git-cliff (libgit2) does not support SHA256 repositories. When the
# current repository uses SHA256, it is exported into a temporary SHA1
# repository that git-cliff is ran against instead. Commit IDs in the
# generated changelog are then rewritten back to their SHA256
# equivalents.
#
# Known limitation: For SHA256 repositories, remote (forge) integration
# data (usernames, PR numbers, new contributors) is not available since
# the commit IDs seen by git-cliff do not exist on the remote.
set -euo pipefail

OUTPUT="CHANGELOG.md"
cliff_args=("--config" ".cliff.toml" "--output" "$OUTPUT")

object_format=$(git rev-parse --show-object-format 2>/dev/null || echo "sha1")
if [[ $object_format != "sha256" ]]; then
	exec git-cliff "${cliff_args[@]}" "$@"
fi

echo "SHA256 repository detected, converting to SHA1 for git-cliff" >&2

tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT

repo="$tmp_dir/repo"
git init --quiet --object-format=sha1 "$repo"

export_args=("--all" "--signed-tags=strip" "--export-marks=$tmp_dir/src.marks")
# Older versions of git do not support --signed-commits, but strip
# commit signatures anyways.
if git fast-export -h 2>&1 | grep -q -- "--signed-commits"; then
	export_args+=("--signed-commits=strip")
fi

git fast-export "${export_args[@]}" |
	git -C "$repo" fast-import --quiet --export-marks="$tmp_dir/dst.marks"

# Create a "<sha1> <sha256>" mapping by joining the marks files on their
# mark number.
join <(sort -k1,1 "$tmp_dir/dst.marks") <(sort -k1,1 "$tmp_dir/src.marks") |
	awk '{ print $2, $3 }' >"$tmp_dir/map"

# Point HEAD at the same commit as the source repository so that
# relative options (e.g., --current) behave the same.
head_sha256=$(git rev-parse HEAD)
head_sha1=$(awk -v id="$head_sha256" '$2 == id { print $1; exit }' "$tmp_dir/map")
if [[ -z $head_sha1 ]]; then
	echo "Failed to find converted commit for HEAD ($head_sha256)" >&2
	exit 1
fi
git -C "$repo" update-ref --no-deref HEAD "$head_sha1"

git-cliff --repository "$repo" "${cliff_args[@]}" "$@"

# Rewrite SHA1 commit IDs (and their short forms) back to SHA256.
sed_script="$tmp_dir/rewrite.sed"
: >"$sed_script"
while read -r sha1; do
	sha256=$(awk -v id="$sha1" '$1 == id { print $2; exit }' "$tmp_dir/map")
	if [[ -z $sha256 ]]; then
		continue
	fi
	echo "s/${sha1}/${sha256}/g" >>"$sed_script"
	echo "s/\[${sha1:0:7}\]/[${sha256:0:7}]/g" >>"$sed_script"
done < <(grep -oE '[0-9a-f]{40}' "$OUTPUT" | sort -u || true)

if [[ -s $sed_script ]]; then
	sed -i.bak -f "$sed_script" "$OUTPUT"
	rm "$OUTPUT.bak"
fi
