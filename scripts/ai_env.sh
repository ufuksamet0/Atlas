#!/bin/bash
# Load CV/AIprovider.md into env without committing the secret.
# Usage: source scripts/ai_env.sh
set -euo pipefail
_SRC="${BASH_SOURCE[0]:-$0}"
_DIR="$(cd "$(dirname "$_SRC")" && pwd)"
F="$(cd "$_DIR/../.." && pwd)/AIprovider.md"
[ -f "$F" ] || { echo "AIprovider.md not found at $F" >&2; return 1 2>/dev/null || exit 1; }
export AI_BASE_URL="$(grep -E '^baseurl=' "$F" | cut -d= -f2- | tr -d ' ')"
export AI_API_KEY="$(grep -E '^api=' "$F" | cut -d= -f2- | tr -d ' ')"
export AI_MODEL="$(grep -E '^model id=' "$F" | cut -d= -f2- | sed 's/^ *//')"
echo "AI env loaded: base=$AI_BASE_URL model=$AI_MODEL key_len=${#AI_API_KEY}"
