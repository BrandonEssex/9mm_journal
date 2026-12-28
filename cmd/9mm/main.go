// 9mm is a bullet journal on scrap paper, in the terminal.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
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
  9mm 2:00 dentist             add an event, or 9mm o lunch with no time
  9mm '~ Sam: the keys'        add a task that waits on someone
  9mm --on thu 2:00 dentist    add to another day
  9mm --every mon trash day    add a chore that comes back
  9mm --done tap               tick off the task that says tap
  9mm +kitchen                 show a project

  --today      print today's page
  --yesterday  print the last page before today
  --week       print this week, or --week last, next, -2
  --on DAY     print a day: thu, last fri, -3, +21, 1/14
               any of these takes a +project: --week last +kitchen
  --find WORDS print the lines that have these words
  --left       print what's left today, for a prompt or a status bar
  --every      list the chores: mon, mon,thu, weekday, day, 1, 4/15
  --scrap      print the scrap sheet
  --projects   list the projects
  --icloud     share the pages with 9mm on your iPhone (on a Mac)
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
		case "--today", "--yesterday", "--scrap", "--projects", "--left", "--icloud":
			show, args = a, args[1:]
			continue
		case "--find", "--done", "--on", "--every", "--week":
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
	if h, err := os.UserHomeDir(); err == nil && len(args) > 1 && args[0] == h {
		args[0] = "~" // the shell put the home folder where a ~ was typed
	}
	text := strings.Join(args, " ")
	if (show == "--find" || show == "--done") && strings.TrimSpace(text) == "" {
		return fmt.Errorf("%s needs a word to look for", show)
	}
	day, only := today, ""
	switch show {
	case "--on":
		var ok bool
		if day, args, ok = onDay(args, today); !ok {
			return fmt.Errorf("--on needs a day: thu, last fri, +21, 1/14 or 2027-01-14")
		}
		text = strings.Join(args, " ")
		if ps := journal.Projects(text); len(ps) == 1 && strings.EqualFold(text, "+"+ps[0]) {
			only, text = ps[0], ""
		}
		if text == "" {
			show = "--today"
		}
	case "--today", "--yesterday", "--week":
		if n := len(args); n > 0 {
			if ps := journal.Projects(args[n-1]); len(ps) == 1 && strings.EqualFold(args[n-1], "+"+ps[0]) {
				only, args = ps[0], args[:n-1]
			}
		}
		if show == "--week" && len(args) > 0 {
			var ok bool
			if day, ok = someWeek(strings.Join(args, " "), today); !ok {
				return fmt.Errorf("--week takes last, next, -2 or a day")
			}
			args = nil
		}
		fallthrough
	case "--scrap", "--projects", "--left", "--icloud":
		if len(args) > 0 {
			return fmt.Errorf("%s stands on its own", show)
		}
	}
	if show == "--icloud" {
		return icloud(dir, out)
	}
	if show == "--left" {
		if s := ui.Rounds(j.Left(today)); s != "" {
			fmt.Fprintln(out, s)
		}
		return nil
	}
	if len(args) == 0 && show == "" && tty(in) && tty(out) {
		return open(j)
	}
	if _, err := j.Roll(today); err != nil {
		return err
	}
	switch {
	case show == "--yesterday":
		days, err := j.Days()
		if err != nil {
			return err
		}
		day = ""
		for _, d := range days {
			if d < today {
				day = max(day, d)
			}
		}
		if day == "" {
			return fmt.Errorf("there's no page before today")
		}
		fallthrough
	case show == "--today":
		ls, err := j.Day(day)
		if err != nil {
			return err
		}
		if day != today {
			fmt.Fprintln(out, heading(day))
		}
		for _, l := range ls {
			if only == "" || names(l.Text, only) {
				fmt.Fprintln(out, journal.Clean(l.Raw))
			}
		}
		return nil
	case show == "--week":
		var all []journal.Found
		for _, d := range journal.Week(day) {
			for _, f := range j.Lines(d) {
				if only == "" || names(f.Line.Text, only) {
					all = append(all, f)
				}
			}
		}
		list(all, out)
		return nil
	case show == "--every":
		return every(j, today, text, out)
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
		if ps := journal.Projects(text); show == "" && len(ps) == 1 && strings.EqualFold(text, "+"+ps[0]) {
			return project(j, ps[0], out)
		}
		l, ok := journal.Typed(text)
		if !ok {
			return fmt.Errorf("nothing to write down")
		}
		if _, err := j.Add(day, l); err != nil {
			return err
		}
		if day != today {
			fmt.Fprintln(out, heading(day))
		}
		fmt.Fprintln(out, l.Raw)
		_, err := j.Roll(today) // an open task on an older page comes along
		return err
	case tty(in):
		return fmt.Errorf("the journal needs a terminal to open in (9mm --today prints the page)")
	}
	// Something was piped in: a line each.
	var rows []string
	sc := bufio.NewScanner(in)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		rows = append(rows, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return err
	}
	add := journal.Outline(rows, journal.Copied)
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

// onDay takes a day off the front of what was typed. It can be up to three words: jan 14 2027.
func onDay(args []string, today string) (day string, rest []string, ok bool) {
	for n := min(3, len(args)); n > 0; n-- {
		if d, ok := journal.ParseDay(strings.Join(args[:n], " "), today, len(args) == n); ok {
			return d, args[n:], true
		}
	}
	return "", nil, false
}

// someWeek reads last, next, -2 or +1 in weeks, or the week a day is in.
func someWeek(s, today string) (string, bool) {
	switch s {
	case "this":
		return today, true
	case "last":
		return journal.AddDays(today, -7), true
	case "next":
		return journal.AddDays(today, 7), true
	}
	if n, err := strconv.Atoi(s); err == nil && (s[0] == '-' || s[0] == '+') {
		return journal.AddDays(today, 7*n), true
	}
	return journal.ParseDay(s, today, true)
}

// names says a line is in a project.
func names(text, project string) bool {
	for _, p := range journal.Projects(text) {
		if p == project {
			return true
		}
	}
	return false
}

// every adds a chore, or lists them.
func every(j *journal.Journal, today, text string, out io.Writer) error {
	if text == "" {
		cs, err := j.Chores()
		for _, c := range cs {
			fmt.Fprintln(out, c.When, c.Words)
		}
		return err
	}
	c, ok := journal.ParseChore(text)
	if !ok {
		return fmt.Errorf("--every needs a day and what to do: mon take out the trash (or mon,thu, weekday, day, 1, 4/15)")
	}
	if _, err := j.AddChore(c, today); err != nil {
		return err
	}
	fmt.Fprintln(out, c.When, c.Words)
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
		if !f.Line.Open() || !journal.Has(f.Line.Text, text) {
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
		if _, err := j.Finish(open[0].Ref); err != nil {
			return err
		}
		fmt.Fprintln(out, open[0].Line.Set(journal.Done, open[0].Line.Text).Raw)
		return nil
	}
	list(open, out)
	return fmt.Errorf("%d tasks say %s, so none is ticked", len(open), journal.Clean(text))
}

func heading(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "scrap sheet"
	}
	return date + t.Format(" Monday")
}

// list prints lines under the day they're on.
func list(found []journal.Found, out io.Writer) {
	last := "-"
	for i, f := range found {
		if f.Date != last {
			if i > 0 {
				fmt.Fprintln(out)
			}
			fmt.Fprintln(out, heading(f.Date))
			last = f.Date
		}
		if f.Date == "" {
			fmt.Fprintln(out, "  "+f.Line.Text)
		} else {
			fmt.Fprintln(out, "  "+strings.TrimRight(journal.Clean(f.Line.Raw), " "))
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
	if os.Getenv("TERM") == "linux" {
		ui.Sight = "+" // the console's own font has no crosshair
	}
	ui.Version = strings.TrimPrefix(built(), "v")
	_, err := tea.NewProgram(screen{ui.New(j, time.Now), new([]ui.Key)}, tea.WithAltScreen()).Run()
	return err
}

// screen joins the journal to the terminal.
type screen struct {
	m     *ui.Model
	burst *[]ui.Key // keys that came together, on Windows
}

// calm says no key has come since there were this many.
type calm int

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
		if runtime.GOOS == "windows" {
			*s.burst = append(*s.burst, key(msg))
			n := calm(len(*s.burst))
			return s, tea.Tick(25*time.Millisecond, func(time.Time) tea.Msg { return n })
		}
		s.m.Press(key(msg))
	case calm:
		if int(msg) != len(*s.burst) {
			return s, nil
		}
		for _, k := range pasted(*s.burst) {
			s.m.Press(k)
		}
		*s.burst = nil
	}
	if s.m.Quit {
		return s, tea.Quit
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
