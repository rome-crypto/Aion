#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
[[ -e .git && $(git branch --show-current) == main ]]
[[ $(git remote get-url --push --all origin) == https://github.com/rome-crypto/Aion.git ]]
[[ $(gh repo view https://github.com/rome-crypto/Aion --json visibility --jq .visibility) == PRIVATE ]]
changes=$(git status --porcelain)
[[ -z "$changes" ]]
python3 scripts/check-foundation.py
git push origin HEAD:refs/heads/main
