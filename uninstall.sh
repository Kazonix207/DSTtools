#!/usr/bin/env sh
# dstt uninstaller for Linux / macOS
set -e

DIR="${DSTT_INSTALL_DIR:-$HOME/.local/bin}"
BIN="$DIR/dstt"

if [ -f "$BIN" ] || [ -f "$BIN.old" ]; then
  rm -f "$BIN" "$BIN.old"
  echo "[ OK ] Removed $BIN"
else
  echo "[WARN] dstt not found in $DIR (set DSTT_INSTALL_DIR if you installed it elsewhere)."
fi

# If the folder is now empty, remove it and the PATH line the installer added.
# (A non-empty folder is kept, since other tools may live there.)
if [ -d "$DIR" ] && [ -z "$(ls -A "$DIR")" ]; then
  rmdir "$DIR"
  LINE="export PATH=\"$DIR:\$PATH\""
  for f in "$HOME/.profile" "$HOME/.bashrc" "$HOME/.zshrc"; do
    if [ -f "$f" ] && grep -qxF "$LINE" "$f"; then
      grep -vxF "$LINE" "$f" > "$f.dstt.tmp" || true
      cat "$f.dstt.tmp" > "$f"
      rm -f "$f.dstt.tmp"
      echo "[ OK ] Removed PATH entry from $f"
    fi
  done
fi

echo "[INFO] Your worlds and their *_backup_* folders in the Klei folder were not touched."
echo "[ OK ] dstt uninstalled. Open a NEW terminal for PATH changes to apply."
