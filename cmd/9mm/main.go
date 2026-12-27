// 9mm is a bullet journal on scrap paper, in the terminal.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-isatty"

	"github.com/BrandonEssex/9mm_journal/journal"
	"github.com/BrandonEssex/9mm_journal/ui"
)

var version = "dev"

const usage = `9mm: a bullet journal on scrap paper

  9mm                          open today
  9mm fix the tap +kitchen     add a task
  9mm - the tap drips          add a note
  9mm o 2:00 dentist           add an event
  9mm +kitchen                 show a project

  --done WORDS tick off the task that has these words
  --today      print today's page
  --week       print this week
  --find WORDS print the lines that have these words
  --scrap      print the scrap sheet
  --projects   list the projects
  --dir PATH   keep the pages somewhere else (or set JOURNAL_9MM)
  --version, --help

Pages are plain text files in %s
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "9mm:", err)
		os.Exit(1)
	}
}

func folder() (string, error) {
	if d := os.Getenv("JOURNAL_9MM"); d != "" {
		return home(d), nil
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, "9mm_journal"), nil
}

// home reads a ~ in front, which the shell leaves alone in --dir=~/notes and in quotes.
func home(path string) string {
	if h, err := os.UserHomeDir(); err == nil && (path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, "~"+string(filepath.Separator))) {
		return filepath.Join(h, path[1:])
	}
	return path
}

func tty(f any) bool {
	x, ok := f.(*os.File)
	return ok && (isatty.IsTerminal(x.Fd()) || isatty.IsCygwinTerminal(x.Fd()))
}

func run(args []string, in io.Reader, out io.Writer) error {
	dir, err := folder()
	if err != nil {
		return err
	}
	show := ""
flags:
	for len(args) > 0 {
		a := args[0]
		if v, ok := strings.CutPrefix(a, "--dir="); ok {
			dir, args = home(v), args[1:]
			continue
		}
		switch a {
		case "--dir":
			if len(args) < 2 {
				return fmt.Errorf("--dir needs a folder")
			}
			dir, args = home(args[1]), args[2:]
			continue
		case "--help", "-h":
			fmt.Fprintf(out, usage, dir)
			return nil
		case "--version", "-v":
			fmt.Fprintln(out, "9mm", built())
			return nil
		case "--today", "--week", "--scrap", "--projects":
			show, args = a, args[1:]
			continue
		case "--find", "--done":
			show, args = a, args[1:]
			break flags
		case "--":
			args = args[1:]
			break flags
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			return fmt.Errorf("no such option %s (to write it down: 9mm -- %s)", a, strings.Join(args, " "))
		}
		break
	}
	ui.Plain = os.Getenv("NO_COLOR") != "" || !tty(out)

	j := &journal.Journal{Store: journal.NewDir(dir)}
	defer func() {
		if j.Skipped != nil {
			fmt.Fprintln(os.Stderr, "9mm: left a page out:", j.Skipped)
		}
	}()
	today := journal.Date(time.Now())
	text := strings.Join(args, " ")
	if (show == "--find" || show == "--done") && strings.TrimSpace(text) == "" {
		return fmt.Errorf("%s needs a word to look for", show)
	}
	if show != "" && show != "--find" && show != "--done" && len(args) > 0 {
		return fmt.Errorf("%s stands on its own", show)
	}
	if len(args) == 0 && show == "" && tty(in) && tty(out) {
		return open(j)
	}
	if _, err := j.Roll(today); err != nil {
		return err
	}
	switch {
	case show == "--today":
		ls, err := j.Day(today)
		if err != nil {
			return err
		}
		for _, l := range ls {
			fmt.Fprintln(out, journal.Clean(l.Raw))
		}
		return nil
	case show == "--week":
		var all []journal.Found
		for _, d := range journal.Week(today) {
			all = append(all, j.Lines(d)...)
		}
		list(all, out)
		return nil
	case show == "--done":
		return done(j, today, text, out)
	case show == "--find":
		found, err := j.Find(text)
		if err == nil && len(found) == 0 {
			err = fmt.Errorf("nothing says %s", journal.Clean(text))
		}
		list(found, out)
		return err
	case show == "--scrap":
		s, err := j.Scrap()
		if err != nil {
			return err
		}
		fmt.Fprint(out, s)
		return nil
	case show == "--projects":
		ps, err := j.ProjectNames()
		for _, p := range ps {
			fmt.Fprintln(out, "+"+p)
		}
		return err
	case text != "":
		if ps := journal.Projects(text); len(ps) == 1 && strings.EqualFold(text, "+"+ps[0]) {
			return project(j, ps[0], out)
		}
		l, ok := journal.Typed(text)
		if !ok {
			return fmt.Errorf("nothing to write down")
		}
		if _, err := j.Add(today, l); err != nil {
			return err
		}
		fmt.Fprintln(out, l.Raw)
		return nil
	case tty(in):
		return fmt.Errorf("the journal needs a terminal to open in (9mm --today prints the page)")
	}
	// Something was piped in: a line each.
	var add []journal.Line
	sc := bufio.NewScanner(in)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if l, ok := journal.Copied(sc.Text()); ok {
			add = append(add, l)
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if len(add) == 0 {
		return nil
	}
	if _, err := j.Add(today, add...); err != nil {
		return err
	}
	for _, l := range add {
		fmt.Fprintln(out, l.Raw)
	}
	return nil
}

func project(j *journal.Journal, name string, out io.Writer) error {
	found, err := j.Project(name)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return fmt.Errorf("nothing says +%s yet", name)
	}
	list(found, out)
	return nil
}

// done ticks off the one open task on today's page that has these words. When more than one does, it ticks none.
func done(j *journal.Journal, today, text string, out io.Writer) error {
	ls := j.Lines(today)
	var open, same []journal.Found
	for _, f := range ls {
		if f.Line.Mark != journal.Task || !journal.Has(f.Line.Text, text) {
			continue
		}
		open = append(open, f)
		if strings.EqualFold(f.Line.Text, strings.TrimSpace(text)) {
			same = append(same, f)
		}
	}
	if len(same) > 0 {
		open = same[:1] // all of its words were given
	}
	switch len(open) {
	case 0:
		return fmt.Errorf("no open task today says %s", journal.Clean(text))
	case 1:
		if _, err := j.Toggle(open[0].Ref); err != nil {
			return err
		}
		fmt.Fprintln(out, open[0].Line.Set(journal.Done, open[0].Line.Text).Raw)
		return nil
	}
	list(open, out)
	return fmt.Errorf("%d tasks say %s, so none is ticked", len(open), journal.Clean(text))
}

// list prints lines under the day they're on.
func list(found []journal.Found, out io.Writer) {
	last := "-"
	for i, f := range found {
		if f.Date != last {
			if i > 0 {
				fmt.Fprintln(out)
			}
			head := f.Date
			if head == "" {
				head = "scrap sheet"
			} else if t, err := time.Parse("2006-01-02", head); err == nil {
				head += t.Format(" Monday")
			}
			fmt.Fprintln(out, head)
			last = f.Date
		}
		if f.Date == "" {
			fmt.Fprintln(out, "  "+f.Line.Text)
		} else {
			fmt.Fprintln(out, "  "+strings.TrimSpace(journal.Clean(f.Line.Raw)))
		}
	}
}

func built() string {
	if version == "dev" {
		if b, ok := debug.ReadBuildInfo(); ok && b.Main.Version != "" && b.Main.Version != "(devel)" {
			return b.Main.Version
		}
	}
	return version
}

func open(j *journal.Journal) error {
	_, err := tea.NewProgram(screen{ui.New(j, time.Now)}, tea.WithAltScreen()).Run()
	return err
}

// screen joins the journal to the terminal.
type screen struct{ m *ui.Model }

type tick struct{}

func again() tea.Cmd { return tea.Tick(2*time.Second, func(time.Time) tea.Msg { return tick{} }) }

func (s screen) Init() tea.Cmd { return again() }

func (s screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.m.W, s.m.H = msg.Width, msg.Height
	case tick:
		s.m.Tick()
		return s, again()
	case tea.KeyMsg:
		s.m.Press(key(msg))
		if s.m.Quit {
			return s, tea.Quit
		}
	}
	return s, nil
}

func (s screen) View() string { return s.m.View() }

func key(k tea.KeyMsg) ui.Key {
	switch {
	case k.Type == tea.KeyRunes && !k.Alt:
		return ui.Key{Text: string(k.Runes), Paste: k.Paste}
	case k.Type == tea.KeySpace && !k.Alt:
		return ui.Key{Text: " "}
	}
	return ui.Key{Name: k.String()}
}
