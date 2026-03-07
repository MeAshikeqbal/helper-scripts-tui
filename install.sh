#!/usr/bin/env bash

set -e

REPO="MeAshikeqbal/helper-scripts-tui"
VERSION="${VERSION:-latest}"
BIN="hst"

if [[ "$VERSION" == "latest" ]]; then
	DOWNLOAD_URL="https://github.com/$REPO/releases/latest/download/hst-linux-amd64"
	echo "Installing Helper Scripts TUI (latest release)..."
else
	DOWNLOAD_URL="https://github.com/$REPO/releases/download/$VERSION/hst-linux-amd64"
	echo "Installing Helper Scripts TUI ${VERSION}..."
fi

curl -fL "$DOWNLOAD_URL" -o "$BIN"

chmod +x "$BIN"

sudo mv "$BIN" /usr/local/bin/

echo
echo "Installed successfully!"
echo "Run with: hst"