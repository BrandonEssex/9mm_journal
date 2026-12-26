#!/bin/sh
# Builds the files a release carries, into dist/, and the Homebrew formula for them. Usage: sh release.sh v0.1.0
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
for t in windows_amd64 windows_arm64; do
  mkdir "dist/$t"
  GOOS=${t%_*} GOARCH=${t#*_} CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$v" -o "dist/$t/9mm.exe" ./cmd/9mm
  cp LICENSE "dist/$t/"
  (cd "dist/$t" && zip -qX "../9mm_$t.zip" 9mm.exe LICENSE)
  rm -r "dist/$t"
done
cd dist
sha256sum 9mm_*.tar.gz 9mm_*.zip > checksums.txt
cat checksums.txt

# The Homebrew formula follows the release. A Ruby class can't start with a digit, so it's ninemm.
sum() { awk -v f="9mm_$1.tar.gz" '$2 == f { print $1 }' checksums.txt; }
at=https://github.com/BrandonEssex/9mm_journal/releases/download/$v
mkdir -p ../Formula
cat > ../Formula/ninemm.rb <<RUBY
class Ninemm < Formula
  desc "Bullet journal on scrap paper, for the terminal"
  homepage "https://bessex.dev/9mm"
  version "${v#v}"
  license "MIT"

  on_macos do
    on_arm do
      url "$at/9mm_darwin_arm64.tar.gz"
      sha256 "$(sum darwin_arm64)"
    end
    on_intel do
      url "$at/9mm_darwin_amd64.tar.gz"
      sha256 "$(sum darwin_amd64)"
    end
  end
  on_linux do
    on_arm do
      url "$at/9mm_linux_arm64.tar.gz"
      sha256 "$(sum linux_arm64)"
    end
    on_intel do
      url "$at/9mm_linux_amd64.tar.gz"
      sha256 "$(sum linux_amd64)"
    end
  end

  def install
    bin.install "9mm"
  end

  test do
    assert_match "fix the tap", shell_output("#{bin}/9mm --dir #{testpath} fix the tap")
  end
end
RUBY
