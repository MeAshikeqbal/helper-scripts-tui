#!/usr/bin/env bash

set -e

REPO="MeAshikeqbal/helper-scripts-tui"
BIN="hst"

echo "Installing Helper Scripts TUI..."

curl -L https://github.com/$REPO/releases/latest/download/hst-linux-amd64 \
-o $BIN

chmod +x $BIN

sudo mv $BIN /usr/local/bin/

echo
echo "Installed successfully!"
echo "Run with: hst"