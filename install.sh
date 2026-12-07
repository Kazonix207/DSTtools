#!/usr/bin/env sh
# dstt installer for Linux / macOS
# - Inside a cloned repo with Go installed: builds from source.
# - Otherwise: downloads the latest release binary from GitHub.
set -e

REPO="Kazonix207/DSTtools"
DIR="${DSTT_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$DIR"

if [ -f go.mod ] && grep -qi '^module .*dstt' go.mod && command -v go >/dev/null 2>&1; then
  echo "[INFO] Building dstt from source..."
  VER="$(git describe --tags --abbrev=0 2>/dev/null || echo dev)"
  go build -ldflags "-s -w -X main.Version=${VER#v}" -o "$DIR/dstt" .
else
  OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
  ARCH="$(uname -m)"
  case "$ARCH" in
    x86_64|amd64) ARCH=amd64 ;;
    arm64|aarch64) ARCH=arm64 ;;
    *) echo "[FAIL] Unsupported architecture: $ARCH"; exit 1 ;;
  esac
  echo "[INFO] Downloading dstt_${OS}_${ARCH} from GitHub..."
  curl -fsSL "https://github.com/$REPO/releases/latest/download/dstt_${OS}_${ARCH}" -o "$DIR/dstt"
fi
chmod +x "$DIR/dstt"

# Make sure $DIR is in PATH for future terminals
case ":$PATH:" in
  *":$DIR:"*) ;;
  *)
    LINE="export PATH=\"$DIR:\$PATH\""
    for f in "$HOME/.profile" "$HOME/.bashrc" "$HOME/.zshrc"; do
      if [ -f "$f" ] || [ "$f" = "$HOME/.profile" ]; then
        grep -qF "$LINE" "$f" 2>/dev/null || echo "$LINE" >> "$f"
      fi
    done
    echo "[WARN] Added $DIR to PATH. Open a NEW terminal (or run: $LINE)"
    ;;
esac

echo "[ OK ] Installed: $DIR/dstt"
echo "       Try: dstt help"
