#!/usr/bin/env bash

set -e

REPO="MeAshikeqbal/helper-scripts-tui"
VERSION="${VERSION:-v0.0.1-alpha}"  # Update this for each release
BIN="hst"

echo "Installing Helper Scripts TUI ${VERSION}..."

curl -L https://github.com/$REPO/releases/download/$VERSION/hst-linux-amd64 \
-o $BIN

chmod +x $BIN

sudo mv $BIN /usr/local/bin/

echo
echo "Installed successfully!"
echo "Run with: hst"