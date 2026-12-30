#!/bin/bash
set -euo pipefail

REPO="toms74209200/aoni"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
SKILLS_DIR="${SKILLS_DIR:-$HOME/.claude/skills}"
SKILLS=(
  aoni-init
  aoni-start
  aoni-telemetry
)

OS=$(uname -s)
ARCH=$(uname -m)

case "$OS/$ARCH" in
  Linux/x86_64) ARTIFACT="aoni-linux-x86_64" ;;
  Linux/aarch64 | Linux/arm64) ARTIFACT="aoni-linux-aarch64" ;;
  Darwin/arm64) ARTIFACT="aoni-macos-aarch64" ;;
  *)
    echo "Unsupported platform: $OS $ARCH" >&2
    exit 1
    ;;
esac

TAG=$(curl -sf "https://api.github.com/repos/$REPO/releases/latest" \
  | grep -o '"tag_name": "[^"]*"' \
  | cut -d'"' -f4) || TAG=""

if [ -z "$TAG" ]; then
  echo "Failed to fetch latest release tag" >&2
  exit 1
fi

URL="https://github.com/$REPO/releases/download/$TAG/$ARTIFACT"

mkdir -p "$INSTALL_DIR"
echo "Downloading $ARTIFACT ($TAG)..."
curl -fsSL "$URL" -o "$INSTALL_DIR/aoni"
chmod +x "$INSTALL_DIR/aoni"
echo "Installed aoni $TAG to $INSTALL_DIR/aoni"

for SKILL in "${SKILLS[@]}"; do
  mkdir -p "$SKILLS_DIR/$SKILL"
  curl -fsSL "https://raw.githubusercontent.com/$REPO/$TAG/skills/$SKILL/SKILL.md" \
    -o "$SKILLS_DIR/$SKILL/SKILL.md"
  echo "Installed skill $SKILL ($TAG) to $SKILLS_DIR/$SKILL"
done
