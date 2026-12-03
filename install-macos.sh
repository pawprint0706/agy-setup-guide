#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN_DIR="$HOME/.gemini/antigravity-cli/bin"
SETTINGS_FILE="$HOME/.gemini/antigravity-cli/settings.json"
SRC_GO="$SCRIPT_DIR/agy-statusline.go"
SRC_BIN="$SCRIPT_DIR/agy-statusline"
TARGET_GO="$BIN_DIR/agy-statusline.go"
TARGET_BIN="$BIN_DIR/agy-statusline"

mkdir -p "$BIN_DIR"

if [[ ! "$SRC_GO" -ef "$TARGET_GO" ]]; then
  cp "$SRC_GO" "$TARGET_GO"
fi

if [[ -f "$SRC_BIN" ]]; then
  if [[ ! "$SRC_BIN" -ef "$TARGET_BIN" ]]; then
    cp "$SRC_BIN" "$TARGET_BIN"
  fi
else
  (
    cd "$SCRIPT_DIR"
    GOCACHE="${GOCACHE:-/tmp/go-cache}" go build -trimpath -ldflags="-s -w" -o "$TARGET_BIN" "$SRC_GO"
  )
fi
chmod +x "$TARGET_BIN"

python3 - "$SETTINGS_FILE" "$TARGET_BIN" <<'PY'
import json
import os
import sys

settings_path, target_bin = sys.argv[1], sys.argv[2]
os.makedirs(os.path.dirname(settings_path), exist_ok=True)

data = {}
if os.path.exists(settings_path):
    with open(settings_path, "r", encoding="utf-8-sig") as f:
        content = f.read().strip()
        if content:
            data = json.loads(content)

data["statusLine"] = {
    "type": "command",
    "command": target_bin,
    "enabled": True,
    "stack_with_default": False,
}

with open(settings_path, "w", encoding="utf-8") as f:
    json.dump(data, f, indent=2, ensure_ascii=False)
    f.write("\n")

print(f"Updated {settings_path} successfully.")
PY

echo "Installed binary: $TARGET_BIN"
echo ""
echo "Verification output:"
SAMPLE='{"model":{"id":"gemini-4-neon-medium","display_name":"Gemini 4 Neon (Medium)","effort":"medium"},"context_window":{"used_percentage":14.2,"context_window_size":1048576},"quota":{"gemini-5h":{"remaining_fraction":0.85},"gemini-weekly":{"remaining_fraction":0.93}},"cycle_mode":"auto","task_count":1,"terminal_width":120}'
printf '%s' "$SAMPLE" | "$TARGET_BIN"
echo ""
echo ""
echo "Done! Run '/statusline on' in agy or restart agy to apply."
