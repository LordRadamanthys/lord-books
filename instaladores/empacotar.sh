#!/bin/bash
# Gera em dist/ os pacotes que as pessoas baixam: programa pronto + instalador.
set -euo pipefail
cd "$(dirname "$0")/.."
export CGO_ENABLED=0
P=$(mktemp -d)
trap 'rm -rf "$P"' EXIT
build() { GOOS=$1 GOARCH=$2 go build -trimpath -ldflags="-s -w" -o "$3" ./cmd/lordbooks; }

mkdir -p dist "$P"/{mac,windows,linux}/"Lord Books"/programa
rm -f dist/LordBooks-*

M="$P/mac/Lord Books"
build darwin arm64 "$M/programa/lordbooks-arm64"
build darwin amd64 "$M/programa/lordbooks-intel"
cp instaladores/icones/LordBooks.icns "$M/programa/"
cp instaladores/mac/Instalar.command "$M/"

W="$P/windows/Lord Books"
build windows amd64 "$W/programa/lordbooks.exe"
cp instaladores/icones/LordBooks.ico instaladores/windows/instalar.ps1 "$W/programa/"
cp instaladores/windows/*.bat "$W/"

L="$P/linux/Lord Books"
build linux amd64 "$L/programa/lordbooks-amd64"
build linux arm64 "$L/programa/lordbooks-arm64"
cp instaladores/icones/LordBooks.png "$L/programa/"
cp instaladores/linux/instalar.sh "$L/"

for d in "$M" "$W" "$L"; do cp LICENSE "$d/programa/LICENSE.txt"; done

OUT="$PWD/dist"
(cd "$P/mac" && zip -qr "$OUT/LordBooks-Mac.zip" "Lord Books")
(cd "$P/windows" && zip -qr "$OUT/LordBooks-Windows.zip" "Lord Books")
tar -czf "$OUT/LordBooks-Linux.tar.gz" -C "$P/linux" "Lord Books"
ls -lh dist/LordBooks-*
