<img src="docs/logo.svg" width="88" alt="">

# 9mm_journal

A bullet journal on scrap paper, for the terminal. [Try it in the browser](https://bessex.dev/9mm).

![Adding a task with another under it, an event, a note and something to wait for, moving the event to Thursday, ticking the task off, moving words on the scrap sheet, the week, a project page that filled itself in, and finding a word](docs/9mm.gif)

It's for people who live in a terminal and keep their list on the back of an envelope.

Open it and type. Put `+kitchen` on any line and the kitchen page fills itself in. What you don't finish follows you to
the next day, and after three moves it asks whether to keep it or let it go.

A task is a round, a done one is spent brass, and the magazine in the corner counts what's left today.

9mm: a bullet, and the space between two lines on notebook paper.

## Install

Mac or Linux: open a terminal (on a Mac it's called Terminal, in Applications under Utilities), paste this line and press
Enter:

```
curl -fsSL https://raw.githubusercontent.com/BrandonEssex/9mm_journal/main/install.sh | sh
```

Or with Homebrew:

```
brew tap brandonessex/9mm https://github.com/BrandonEssex/9mm_journal
brew install brandonessex/9mm/ninemm
```

The first way needs no sudo, checks the download, puts one file in `~/.local/bin`, adds a line to your terminal's startup
file if it doesn't look there yet, and opens your first page. [Read it first](install.sh) if you like. To remove 9mm,
delete that file. Your pages stay.

Windows: open PowerShell from the Start menu, paste this line and press Enter:

```
irm https://raw.githubusercontent.com/BrandonEssex/9mm_journal/main/install.ps1 | iex
```

It needs no admin, checks the download, puts `9mm.exe` in `%LOCALAPPDATA%\Programs\9mm`, and adds that folder to your
PATH. [Read it first](install.ps1) if you like. It looks best in Windows Terminal.

Or with Go 1.24 or newer: `go install github.com/BrandonEssex/9mm_journal/cmd/9mm@latest`

## Use

```
9mm                          open today
9mm fix the tap +kitchen     add a task from anywhere
9mm - it drips               a note
9mm 2:00 dentist             an event
9mm --on thu call Sam        a task for another day
9mm '~ Sam: the keys'        a task that waits on someone
9mm --every mon trash day    a chore that comes back
9mm --done tap               tick off a task
9mm +kitchen                 show a project
9mm --week                   print this week
9mm --find tap               find a line
```

The first page tells you what to do. Plain words are a task, `2:00 dentist` is an event or a meeting, and `- it drips` is a note. `tab` starts a line
under the last one, or under one you've picked with the arrows, `enter` starts the next one beside it, and `shift+tab`
comes back out. From the left edge, `shift+tab` turns the page. A list pasted on a picked line goes under it. `ctrl+g`
turns to a day, `ctrl+f` finds a line, and `?` shows the rest.

On the scrap sheet you can type anywhere, and nothing moves unless you move it. `esc` goes back to today. `ctrl+c` closes
9mm. There's nothing to save.

In your shell's startup file, `9mm --today` prints the page in each new window. For tmux,
`set -g status-right '#(9mm --left)'` keeps what's left today in the status bar.

## Your pages are yours

They're plain text in `~/9mm_journal`: one file a day, and `scrap.txt`. No account, no sync, no network. Edit them with
anything. To keep them somewhere else, set `JOURNAL_9MM` to a folder.

For two computers, make that a folder that syncs, like one in iCloud Drive, Dropbox or Syncthing. A phone can read and edit
the same pages in any plain text editor. Let one computer finish syncing before you write on the other.

[FORMAT.md](FORMAT.md) says exactly how the files work, so your own scripts can use them. [SCOPE.md](SCOPE.md) says what
9mm leaves out on purpose, and [CHANGELOG.md](CHANGELOG.md) says what's new.

Part of this project was made with AI. MIT license.
