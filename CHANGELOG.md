# What changed

## Next

New:

- A time in front makes a line an event: `2:00 dentist` or `3pm call Ana`. `* 2:00 ...` keeps it a task, and `o lunch` is still an event with no time.
- The first page says what to do, and the first two lines say what comes next. `help`, `quit` and `exit` do what they say.
- `9mm --icloud` on a Mac shares the pages with 9mm on your iPhone.

Changed:

- The installer adds the line your terminal needs to find 9mm, and opens your first page.

## v0.3.0

New:

- **Lines under lines:** `tab` starts a line under the last one, or under the one you've picked. `enter` starts the next one beside it, and `shift+tab` comes back out.
- `shift+→` puts the picked line under the one before it, and `shift+←` takes it back out.
- What's under a line goes with it when you move it, send it to another day or delete it. A note under a task follows it to the next day.
- Lines pasted on a picked line go under it, side by side. A pasted or piped list keeps its indent, and so does a scrap sent to today with `ctrl+t`.
- `esc` goes back to today from any page.

Changed:

- `shift+tab` turns the page, now that `tab` does something else. Under another line, it comes out first. `ctrl+n` and `ctrl+p` always turn it.
- The crosshair is one small mark at the end of the top row, and the page has its space.
- `?` starts with how to write a task, an event and a note, whichever page you're on, and says which version it is.
- On the scrap sheet, `tab` goes in to the next stop, and `enter` comes back to it.
- All of a pasted block is written down at once, also when its last line has no end.
- `9mm --week` keeps the indent.

Fixed:

- When another program adds a line to the page, or a move is undone, the same line is still the one picked.
- On Windows, a pasted block no longer turns pages or loses its indent.

## v0.2.0

New:

- **Windows:** `irm https://raw.githubusercontent.com/BrandonEssex/9mm_journal/main/install.ps1 | iex` in PowerShell.
- **Homebrew:** `brew tap brandonessex/9mm https://github.com/BrandonEssex/9mm_journal`, then `brew install brandonessex/9mm/ninemm`.
- **Find:** `ctrl+f` looks through every page and the scrap sheet as you type, and `enter` opens the page. `9mm --find tap` prints the same.
- **Week:** Monday to Sunday on one page. `9mm --week` prints it, and `--week last` the one before.
- **Other days:** `ctrl+g` turns to a day, or sends the picked line there. Type `thu`, `+21`, `1/14` or `last fri`. From a shell, `9mm --on thu o 2:00 dentist`.
- **Waiting:** `~ Sam: the keys` is a task that waits on someone. It moves along each day, but 9mm doesn't count it or ask about it. `~` on a picked task does the same.
- **Chores:** `9mm --every mon take out the trash` puts it on the page each Monday. They're kept in `every.txt`, a line each.
- **Order:** `shift+↑` and `shift+↓` move a line on its page.
- **Done:** `9mm --done tap` ticks off a task without opening the app.
- **What's left:** `9mm --left` prints the gauge for a prompt or a status bar, and `9mm --yesterday` prints the last page before today.
- `+kitchen` alone opens the kitchen page, and only projects in use have a tab.
- `ctrl+t` on the scrap sheet sends the whole scrap to today, a task for each line.
- `- [ ] words` from a Markdown list is a task, and `- [x] words` a done one.
- `ctrl+y` puts back what `ctrl+z` took. On the scrap sheet, undo goes one line at a time.
- The crosshair in the corner has a crystal in the middle.

Fixed:

- Undo works when another program has written on the same page since.
- Deleting a line, or letting a task go, says so and says how to get it back.
- A task written on an older page, or opened again there, comes to today at once.
- Pages that aren't UTF-8 keep their letters when a task moves.
- Typing between two words on the scrap sheet no longer joins them.
- After a line is changed, the same line is still the one picked.
- One page that can't be read no longer stops the others.
- Wide characters, such as Japanese, no longer push the cursor out of sight.
- "o ring for the pump" and "x ray the weld" are tasks now, and `* ` makes any line one.
- Nested tasks keep their indent, `~` works in `--dir`, and looking at a line doesn't rewrite it.
- The gauge no longer loses rounds when there are many projects.

## v0.1.0

The first one: today's page, the scrap sheet, project pages and plain text files.
