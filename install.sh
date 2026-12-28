#!/bin/sh
# Puts 9mm on a Mac or a Linux machine. No sudo: it goes in ~/.local/bin, or where BIN says.
set -eu

main() {
from=${FROM:-https://github.com/BrandonEssex/9mm_journal/releases/latest/download}
bin=${BIN:-$HOME/.local/bin}

no() { echo "9mm: $1" >&2; exit 1; }

case $(uname -s) in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) no "there's no build for $(uname -s) yet" ;;
esac
case $(uname -m) in
  arm64 | aarch64) cpu=arm64 ;;
  x86_64 | amd64) cpu=amd64 ;;
  *) no "there's no build for $(uname -m) yet" ;;
esac
file=9mm_${os}_$cpu.tar.gz

if command -v curl >/dev/null; then
  get() { curl -fsSL "$1" -o "$2"; }
elif command -v wget >/dev/null; then
  get() { wget -qO "$2" "$1"; }
else
  no "this needs curl or wget"
fi

# Something else may go by this name here. A link to it is easy to replace by accident.
if [ -L "$bin/9mm" ]; then
  no "$bin/9mm is a link to $(readlink "$bin/9mm"), so it was left alone. To put this one beside it: BIN=another/folder"
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
get "$from/$file" "$tmp/$file" || no "couldn't download $file"
get "$from/checksums.txt" "$tmp/checksums.txt" || no "couldn't download the checksums"

want=$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/checksums.txt")
if command -v sha256sum >/dev/null; then
  got=$(sha256sum "$tmp/$file" | cut -d' ' -f1)
else
  got=$(shasum -a 256 "$tmp/$file" | cut -d' ' -f1)
fi
[ -n "$want" ] && [ "$want" = "$got" ] || no "the download doesn't match its checksum, so nothing was installed"

tar -xzf "$tmp/$file" -C "$tmp" 9mm
mkdir -p "$bin"
had=
[ -e "$bin/9mm" ] && had=1
# A new file each time: a Mac won't run a program that was written over in place.
rm -f "$bin/9mm"
mv "$tmp/9mm" "$bin/9mm"
chmod 755 "$bin/9mm"
"$bin/9mm" --version

first=$(command -v 9mm || true)
if [ -n "$first" ] && [ "$first" != "$bin/9mm" ]; then
  echo "Another 9mm comes first when you type it: $first"
  return
fi

new=
case ":$PATH:" in
  *":$bin:"*) ;;
  *)
    # The terminal has to be told where to look. That's one line in its startup file, added once.
    new=1
    mark="# so the terminal finds 9mm"
    case ${SHELL:-} in
      */fish) rc=${XDG_CONFIG_HOME:-$HOME/.config}/fish/config.fish line="fish_add_path \"$bin\"" ;;
      */zsh) rc=${ZDOTDIR:-$HOME}/.zprofile ;;
      */bash) rc=$HOME/.bashrc; [ "$os" = darwin ] && rc=$HOME/.bash_profile ;;
      *) rc=$HOME/.profile ;;
    esac
    line=${line:-"export PATH=\"$bin:\$PATH\""}
    if ! grep -qsF "$line" "$rc"; then
      mkdir -p "$(dirname "$rc")"
      printf '\n%s %s\n' "$line" "$mark" >> "$rc" || no "it's in $bin, but $rc couldn't be changed. Add this to it: $line"
      echo "Added a line to $rc, so your terminal finds it."
    fi
    ;;
esac

# The first time, open it, when there's a person at a terminal to see it.
if [ -z "$had" ] && [ -t 1 ] && (: < /dev/tty) 2>/dev/null; then
  "$bin/9mm" < /dev/tty || true
  echo "Your pages are saved in ${JOURNAL_9MM:-$HOME/9mm_journal}."
fi
if [ -n "$new" ]; then echo "Open a new terminal window and type 9mm to open it."
else echo "Type 9mm to open it."
fi
}

main # last, so half a download does nothing
