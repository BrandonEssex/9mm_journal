# The folder

Everything 9mm knows is in one folder of plain UTF-8 text. Any program can read it, and any program can write to it if
it follows this page. Sample pages are in [`testdata`](testdata).

The folder is `~/9mm_journal`, or wherever `JOURNAL_9MM` or `--dir` says.

| file | what it is |
|---|---|
| `2027-01-05.txt` | one day, named by its date |
| `scrap.txt` | the scrap sheet |
| `every.txt` | chores that come back |
| `.every` | the last day the chores were written down |
| `.kept` | tasks someone chose to keep after three moves |
| `.letgo` | tasks someone let go of, and lines deleted on the phone |
| `.lock` | empty, used for locking |

A file that isn't there is an empty page. Leave any other file alone.

## A day

One line for each thing. A line is some spaces, a mark, one space, and words.

| mark | means | also read as |
|---|---|---|
| `•` U+2022 | task, still open | `*` |
| `x` | done | `X` |
| `>` | moved to a later day | |
| `<` | moved to a later day, as some journals write it | |
| `○` U+25CB | event | `o` |
| `–` U+2013 | note | `-` |
| `~` | a task that waits on someone | |

- A line goes in the first column, or under another one, indented. See [below](#a-line-under-another).
- The order of the lines is the order on the page, and anyone may change it.
- A line with no mark is plain text. Keep it as it is, blank lines too.
- Don't rewrite lines you didn't change, not even `*` to `•`.
- Lines end with `\n`. A page with `\r\n`, or with a byte order mark at the start, can be read, and loses both when it's
  next written.
- When the last words leave a page, delete the file.

What's on the screen can look different. 9mm draws a task as a round, but the file says `•`.

## A line under another

```
• plan the kitchen
  • measure
    – the wall isn't square
  ○ 2:00 plumber
• milk
```

- A line is under the nearest one above it that has a mark and starts further left. A line with no mark has nothing under
  it.
- 9mm goes in by two spaces, or level with what's there already. Any indent is read, and a tab counts as four.
- What's under a line is moved, sent to another day and deleted with it.
- Ticking a line off changes only that line.

## Projects

`+kitchen` puts a line in the kitchen project. A project is only the lines that name it, so there is nothing else to
save.

- The `+` starts the line or follows a space, and the next character is a letter.
- After that come letters, digits, `_` and `-`. A `-` or `_` at the end doesn't count.
- `+Kitchen` and `+kitchen` are the same.
- A line can name more than one.
- Lines marked `>` or `<` are left out, because the task is on another page now.

## A task that moves

1. Write `• the same words` on the new day.
2. Then change the mark on the old day to `>`.

In that order, stopping halfway leaves the task twice and never loses it.

When a new day is first opened, every `•` on an earlier day moves to it. They go above what's already there, oldest
first. A `~` moves the same way and is still a `~`. A task that is already open on the new day with the same words isn't
written again, so doing this twice is safe.

A `–` right under a task that moves goes with it, and its old line is marked `>` too. What's done stays, and so do events.
A line keeps its place under one that moved. If the one it was under stays, it goes under the next one out that moved, or
in the first column.

A line that's sent to a day takes along everything under it that isn't done: tasks, events and notes.

The same goes for a task written on an older page later on: 9mm moves it as soon as it's written.

The words are what tie a task to its earlier days. How often it has moved is the number of pages in a row, going back
from the day it's on, that have the same words marked `>` or `<`. Days with no page are skipped.

After three moves 9mm asks whether to keep the task. "Keep" adds a line to `.kept`: the date, a space, and the words.
Pages before that date no longer count. "Let go" takes the line off today's page, and adds a line like that to `.letgo`.
Find shows a task marked `>` only when it's in there.

A line that's shelved goes to the scrap sheet with what's under it. Its page keeps it with a `>`, and it gets a line in
`.kept`, so that its count starts again if it comes back.

A `~` is never asked about and isn't counted as left. When it's taken up again, it gets a line in `.kept`, so that the
days it waited don't count.

## Chores

A line of `every.txt` is a day, a space, and what to write, the way you'd type it: `mon take out the trash`,
`sun o 10:00 market`.

- The day is `mon`, a list like `mon,thu`, `weekday`, `day`, a day of the month like `1`, or a date like `4/15`. The 31st
  is the last day of a shorter month.
- A line that isn't like that is left alone, so `# notes` are fine.

When a new day is first opened, 9mm adds what falls on it after the tasks that moved, unless those words are on the page
already, and puts the date in `.every`. A task whose day went by since the last date in there comes along too, once, up to
31 days back, unless a page from that day on already has its words. An event that went by doesn't.

## The scrap sheet

`scrap.txt` is a picture made of characters. The first line of the file is the top row, and the first character of a
line is the left edge. Where something is on the sheet is where it is in the file.

- Never reflow it, trim the start of a line, or drop blank lines above something.
- Two or more spaces separate one scrap from the next on the same line.
- A tab reaches the next column that is a multiple of 4, and is written back as spaces.
- Spaces at the end of a line, and blank lines at the end of the file, can go.
- Marks mean nothing here. `+projects` do.

## Two programs at once

To change a page:

1. Take an exclusive `flock` on `.lock`, making the file if needed. On Windows, that's `LockFileEx` on its first byte.
2. Read the page again. If the line you meant to change isn't there, stop and say so.
3. Write the whole new page to a temporary file in the same folder, with a name that starts with `.`.
4. Rename it over the old one.
5. Let go of the lock.

Reading needs no lock, because a rename swaps the whole page at once. Look at the files again before showing them as
current; 9mm looks every two seconds.

Some network folders can't lock. There, steps 2 to 4 still keep a page whole, but two changes in the same
moment can leave only the second.

New files are readable by their owner only (mode 600), and a file that exists keeps the mode it has. Windows
uses the folder's own permissions.

## From Go

The `journal` package does all of this:

```go
j := &journal.Journal{Store: journal.NewDir(dir)}
j.Roll(journal.Date(time.Now()))
j.Add("2027-01-05", journal.NewLine(journal.Task, "fix the tap +kitchen"))
found, err := j.Project("kitchen")
```
