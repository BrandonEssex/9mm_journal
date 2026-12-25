//go:build js && wasm

// The try-it page: 9mm in a browser, on made-up pages kept in memory.
package main

import (
	"syscall/js"
	"time"

	"github.com/BrandonEssex/9mm_journal/journal"
	"github.com/BrandonEssex/9mm_journal/ui"
)

func main() {
	days := 0
	now := func() time.Time { return time.Now().AddDate(0, 0, days) }
	on := func(n int) string { return journal.Date(time.Now().AddDate(0, 0, n)) + ".txt" }
	mem := journal.NewMem()
	for name, page := range map[string]string{
		on(-3): "> return the library books\n",
		on(-2): "> return the library books\n> call the plumber +kitchen\nx measure the counter +kitchen\n",
		on(-1): "• return the library books\n• call the plumber +kitchen\n– readers liked the short one +newsletter\n",
		on(0):  "○ 2:00 dentist\nx pick a photo +newsletter\n– the tap drips more when it's cold +kitchen\n",
		journal.ScrapFile: "\n  kitchen\n    tile: 40 sq ft +kitchen\n    paint? the green one\n\n" +
			"               who can lift a stove?\n                 ask Sam\n\n  one story, not five +newsletter\n",
	} {
		mem.Files[name] = []byte(page)
	}
	m := ui.New(&journal.Journal{Store: mem}, now)
	js.Global().Set("nine", js.ValueOf(map[string]any{
		"key": js.FuncOf(func(_ js.Value, a []js.Value) any {
			m.Press(ui.Key{Name: a[0].String(), Text: a[1].String(), Paste: a[2].Bool()})
			m.Quit = false
			return nil
		}),
		"view": js.FuncOf(func(_ js.Value, a []js.Value) any {
			m.W, m.H, m.Look = a[0].Int(), a[1].Int(), a[2].Int()
			return m.View()
		}),
		"page":   js.FuncOf(func(js.Value, []js.Value) any { return m.Tab() }),
		"asking": js.FuncOf(func(js.Value, []js.Value) any { return m.Asking() }),
		"morning": js.FuncOf(func(js.Value, []js.Value) any {
			m.Press(ui.Key{Name: "esc"})
			days++
			m.Tick()
			return nil
		}),
	}))
	js.Global().Call("nineReady")
	select {}
}
