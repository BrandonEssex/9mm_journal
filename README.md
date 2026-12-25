# 9mm_journal

A bullet journal on scrap paper, for the terminal.

```
 today   scrap   +kitchen   +newsletter                    ▮▮▮▯

 Tuesday, January 5
   ▬▸ return the library books
 ▌ ▬▸ call the plumber +kitchen
   ▬▸ fix the tap +kitchen
   ○  2:00 dentist
   ▬  pick a photo +newsletter                               │
   –  the tap drips more when it's cold +kitchen           ──△──
                                                             │
 ›
```

Open it and type. Put `+kitchen` on any line and the kitchen page fills itself in. What you don't finish follows you
to the next day, and after three moves it asks whether to keep it or let it go. On screen a task is a round, a done one
is spent brass, and the magazine in the corner counts what's left.

9mm: a bullet, and the space between two lines on notebook paper.

## Install

With Go 1.24 or newer:

```
go install github.com/BrandonEssex/9mm_journal/cmd/9mm@latest
```

## Use

```
9mm                          open today
9mm fix the tap +kitchen     add a task from anywhere
9mm - it drips               a note
9mm o 2:00 dentist           an event
9mm +kitchen                 show a project
```

Inside, `tab` turns the page and `?` shows the keys. On the scrap sheet you can type anywhere, and nothing moves unless
you move it.

## Your pages are yours

They're plain text in `~/9mm_journal`: one file a day, and `scrap.txt`. Edit them with anything. No account, no sync,
no network. To keep them somewhere else, set `JOURNAL_9MM` to a folder.

In the files:

| mark | means |
|---|---|
| `•` | to do (`*` works too) |
| `x` | done |
| `>` | moved to a later day |
| `○` | event (`o` works too) |
| `–` | note (`-` works too) |

## About

Part of this project was made with AI. MIT license.
