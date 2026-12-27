#!/bin/sh
# Testa e compila a cnp para Windows e Linux, com os checksums da release. Precisa do Go instalado;
# no Windows, use o build.ps1, que roda este script num container.
set -eu
cd "$(dirname "$0")"
export CGO_ENABLED=0
rm -rf dist
mkdir dist
go vet ./...
go test ./...
GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags='-s -w' -o dist/cnp.exe .
GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags='-s -w' -o dist/cnp-linux-amd64 .
cd dist
sha256sum cnp.exe cnp-linux-amd64 > SHA256SUMS
cat SHA256SUMS
