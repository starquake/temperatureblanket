#!/usr/bin/env bash
# after-merge.sh PR: from dependabot-auto-merge.yml, once auto-merge is on.
# It waits for the merge, starts CI on main, which deploys, and waits for that.
# GitHub starts no workflows for a merge made with a workflow's token, except
# when asked to, and tells nobody when such a run fails. So this comments on the
# pull request, which does reach the owner.
#
# It reads GH_REPO, GH_TOKEN and OWNER (the name to mention), and optionally
# POLL_SECONDS, the wait between two checks.
set -euo pipefail

pr="$1"
poll="${POLL_SECONDS:-15}"

tell() {
  echo "::error::$1"
  gh pr comment "$pr" --body "@$OWNER $1"
  exit 1
}

merged=""
for _ in $(seq 120); do # half an hour
  state="$(gh pr view "$pr" --json state,mergedBy -q '.state + " " + ((.mergedBy.is_bot // false) | tostring)')" || state=""
  case "$state" in
    "MERGED true") merged=yes; break ;;
    MERGED*) echo "merged by a person, whose push runs CI by itself"; exit 0 ;;
    CLOSED*) echo "closed without a merge"; exit 0 ;;
  esac
  sleep "$poll"
done
# Usually a failed check: nothing is merged, and the pull request stays open.
[[ -n "$merged" ]] || tell "This update didn't merge within half an hour. If it still does, run the workflow CI on main by hand to deploy it."

out="$(gh workflow run ci.yml --ref main)" || tell "This update is merged, but CI on main didn't start, so it isn't deployed."
[[ "$out" =~ /actions/runs/([0-9]+) ]] || tell "This update is merged and CI on main started, but its run can't be found. Check whether it deployed."
run="${BASH_REMATCH[1]}"
url="https://github.com/$GH_REPO/actions/runs/$run"

for _ in $(seq 160); do # 40 minutes
  state="$(gh run view "$run" --json status,conclusion -q '.status + " " + .conclusion')" || state=""
  case "$state" in
    "completed success") echo "deployed: $url"; exit 0 ;;
    # A newer run on main took its place, and deploys this too.
    "completed cancelled") echo "cancelled: $url"; exit 0 ;;
    completed*) tell "This update is merged, but its checks or deploy on main failed: $url" ;;
  esac
  sleep "$poll"
done
tell "This update is merged, but its checks and deploy on main haven't finished after 40 minutes: $url"
