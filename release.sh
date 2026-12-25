#!/bin/sh
# Builds the files a release carries, into dist/. Usage: sh release.sh v0.1.0
set -eu
v=${1:?which version, like v0.1.0}
rm -rf dist
mkdir dist
for t in darwin_arm64 darwin_amd64 linux_arm64 linux_amd64; do
  mkdir "dist/$t"
  GOOS=${t%_*} GOARCH=${t#*_} CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$v" -o "dist/$t/9mm" ./cmd/9mm
  cp LICENSE "dist/$t/"
  tar -C "dist/$t" --owner=0 --group=0 -czf "dist/9mm_$t.tar.gz" 9mm LICENSE
  rm -r "dist/$t"
done
cd dist
sha256sum 9mm_*.tar.gz > checksums.txt
cat checksums.txt
