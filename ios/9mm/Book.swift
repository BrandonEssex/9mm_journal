import Foundation
import Observation

/// What the app is showing, and everything that can be done to it.
@MainActor
@Observable
final class Book {
    enum Tab { case today, week, scrap }

    private(set) var today = Dates.name(.now)
    private(set) var day: Day
    private(set) var week: [Day] = []
    private(set) var canUndo = false
    /// Nothing has been written yet, on any day.
    private(set) var fresh = false
    /// A day in the week that's showing.
    private(set) var weekDate = Dates.name(.now)
    var tab = Tab.today { didSet { if tab != oldValue { stop(); load() } } }

    /// The line the bar at the bottom is about.
    private(set) var picked: Ref?
    /// The line being written, and its words so far.
    private(set) var editing: Ref?
    var words = ""
    /// A new line that nothing has been written on yet. It goes away if it stays that way.
    private var blank = false

    /// The quick add sheet is up.
    var adding = false

    /// Words being written on the scrap sheet: where, and the ones they take the place of.
    struct Scribble: Hashable { var x: Int, y: Int, scrap: Scrap? }
    private(set) var scraps: [Scrap] = []
    private(set) var pickedScrap: Scrap?
    private(set) var scribbling: Scribble?

    private var folded: Set<String> = []
    private(set) var message: String?
    private var messages = 0

    private let shared: Shared
    private(set) var isShared: Bool?
    private var joining = false
    private var again = false

    init(pages: URL, shared: Shared) {
        self.shared = shared
        day = Day(date: Dates.name(.now), lines: [], left: 0)
        let dir = pages.appending(path: "pages").path, base = pages.appending(path: "shared").path
        for d in [dir, base] { try? FileManager.default.createDirectory(atPath: d, withIntermediateDirectories: true) }
        _ = Core.ask(Ask(do: "open", dir: dir, base: base))
        load()
    }

    // MARK: Looking

    var date: String { day.date }

    /// The lines on the page that aren't folded away.
    var lines: [Line] {
        var hidden = Int.max
        return day.lines.filter { l in
            if l.depth > hidden { return false }
            hidden = isFolded(l) ? l.depth : .max
            return true
        }
    }

    func isFolded(_ l: Line) -> Bool { l.kids > 0 && folded.contains(l.ref.date + l.text) }

    func fold(_ l: Line) { folded.formSymmetricDifference([l.ref.date + l.text]) }

    var pickedLine: Line? { picked.flatMap { p in day.lines.first { $0.ref == p } } }

    /// Under and Out are off when there's nowhere to go.
    var canNest: Bool {
        guard let l = pickedLine, let i = day.lines.firstIndex(of: l), i > 0 else { return false }
        return day.lines[..<i].last { $0.depth <= l.depth }.map { $0.depth == l.depth && $0.mark != .plain } ?? false
    }
    var canUnnest: Bool { (pickedLine?.depth ?? 0) > 0 }

    func load() {
        if tab == .week { week = Core.ask(Ask(do: "week", date: weekDate)).days ?? [] }
        if tab == .scrap { scraps = Core.ask(Ask(do: "scrap")).scraps ?? [] }
        let a = Core.ask(Ask(do: "day", date: day.date))
        if let d = a.days?.first { day = d }
        fresh = day.lines.isEmpty && Core.ask(Ask(do: "fresh")).text != nil
        canUndo = a.undo
    }

    /// The day or the week before (-1) or after (1).
    func turn(_ by: Int) {
        if tab == .today { return show(Dates.add(by, to: date)) }
        weekDate = Dates.add(7 * by, to: weekDate)
        load()
    }

    func thisWeek() {
        weekDate = today
        if tab == .week { load() } else { tab = .week }
    }

    func show(_ date: String) {
        stop()
        day = Day(date: date, lines: [], left: 0)
        tab = .today
        load()
    }

    /// Says something for a moment.
    func say(_ text: String, for time: Duration = .seconds(3)) {
        messages += 1
        let mine = messages
        message = text
        Task {
            try? await Task.sleep(for: time)
            if mine == messages { message = nil }
        }
    }

    // MARK: Changing

    @discardableResult
    private func act(_ ask: Ask) -> Answer? {
        let a = Core.ask(ask)
        load()
        if let e = a.error {
            say(e == "changed" ? "That line changed somewhere else." : e)
            return nil
        }
        join(after: .seconds(1))
        return a
    }

    func pick(_ l: Line) {
        if editing != nil { finish() }
        guard let l = day.lines.first(where: { $0.ref == l.ref }) else { return }
        if picked == l.ref, l.mark != .plain { edit(l.ref, l.text) } else { picked = l.ref }
    }

    private func edit(_ r: Ref, _ text: String, blank: Bool = false) {
        (editing, picked, words, self.blank) = (r, r, text, blank)
    }

    /// Puts down what was being written.
    @discardableResult
    func finish() -> Ref? {
        guard let r = editing else { return picked }
        let text = words.trimmingCharacters(in: .whitespacesAndNewlines)
        let was = day.lines.first { $0.ref == r }?.text
        editing = nil
        if text.isEmpty {
            if blank { act(Ask(do: "undo")) }
            picked = nil
        } else if blank {
            // the empty line was only on screen's behalf: write it for real, as one step to undo
            act(Ask(do: "undo"))
            let first = fresh
            picked = write(text)
            if first { tip() }
        } else if text != was {
            picked = act(Ask(do: "words", ref: r, text: text))?.ref
        }
        blank = false
        return picked
    }

    func stop() {
        finishScrap()
        finish()
        (picked, pickedScrap) = (nil, nil)
    }

    /// Where the new line that's being written goes.
    private var place: (ref: Ref?, by: Int, mark: Mark) = (nil, 0, .task)

    private func write(_ text: String) -> Ref? {
        // a task has no mark sent along, so "3pm dentist" can be an event and "- it drips" a note
        act(Ask(do: "add", date: day.date, ref: place.ref, text: text, mark: place.mark == .task ? nil : place.mark, by: place.by))?.ref
    }

    private func tip() { say("Tap the dot when it's done.", for: .seconds(6)) }

    /// What a line would be if nobody says otherwise.
    func kind(_ text: String) -> Mark { Core.ask(Ask(do: "kind", text: text)).text.flatMap { Mark(rawValue: $0) } ?? .task }

    /// A new line at the end of the page.
    func writeHere() {
        if editing != nil { return stop() }
        if let l = day.lines.last, l.mark != .plain {
            begin(l.ref, by: l.depth + 1)
        } else {
            begin(nil, by: 0)
        }
    }

    private func begin(_ ref: Ref?, by: Int, mark: Mark = .task) {
        place = (ref, by, mark)
        // the journal doesn't keep a line with no words, so this one has a dot until it has some
        if let r = write("…") { edit(r, "", blank: true) }
    }

    /// Next: the line after this one, beside it.
    func next() {
        guard let l = editing else { return }
        guard !words.trimmingCharacters(in: .whitespaces).isEmpty else { return stop() }
        let mark = day.lines.first { $0.ref == l }?.mark ?? .task
        if let r = finish() { begin(r, by: 1, mark: mark == .done ? .task : mark) }
    }

    func addUnder() {
        guard let r = finish() else { return }
        if let l = pickedLine { folded.remove(l.ref.date + l.text) }
        begin(r, by: 0)
    }

    /// Under (1) or Out (-1). A line that's being written stays open.
    func nest(_ by: Int, _ line: Line? = nil) {
        let open = editing != nil, text = words
        if open, text.trimmingCharacters(in: .whitespaces).isEmpty {
            if blank, let r = place.ref {
                guard place.by - by >= 0 else { return }
                act(Ask(do: "undo"))
                let new = act(Ask(do: "add", date: day.date, ref: r, text: "…", mark: place.mark, by: place.by - by))
                if let n = new?.ref { place.by -= by; edit(n, "", blank: true) } else { editing = nil }
            }
            return
        }
        finish()
        guard let r = line?.ref ?? picked else { return }
        let to = act(Ask(do: "nest", ref: r, by: by))?.ref
        if line == nil { picked = to }
        if open, let to { edit(to, text) }
    }

    func toggle(_ l: Line) {
        let mine = picked == l.ref
        if editing != nil { finish() }
        switch l.mark {
        case .task, .waiting, .done:
            let to = act(Ask(do: "toggle", ref: l.ref))?.ref
            if mine { picked = to }
        default: picked = l.ref
        }
    }

    func mark(_ l: Line, _ m: Mark) { stop(); act(Ask(do: "mark", ref: l.ref, mark: m)) }
    func slide(_ l: Line, _ by: Int) { stop(); act(Ask(do: "slide", ref: l.ref, by: by)) }

    func move(_ l: Line, to date: String) {
        stop()
        if act(Ask(do: "move", date: date, ref: l.ref)) != nil { say("On \(Dates.date(date).formatted(.dateTime.weekday(.wide))) now.") }
    }

    func drop(_ l: Line) {
        stop()
        if act(Ask(do: "drop", ref: l.ref)) != nil { say("Deleted. Undo is at the top.") }
    }

    func undo() {
        if scribbling != nil { return finishScrap() }
        if editing != nil { finish(); return }
        (picked, pickedScrap) = (nil, nil)
        act(Ask(do: "undo"))
    }

    func add(_ text: String, _ mark: Mark?, on date: String, under: Ref?) -> Bool {
        let first = fresh
        let a = act(Ask(do: "add", date: date, ref: under, text: text, mark: mark, by: 0))
        if a?.ref != nil, date != day.date || tab != .today {
            say("Added to \(date == today ? "today" : Dates.date(date).formatted(.dateTime.weekday(.wide))).")
        } else if first, a?.ref != nil {
            tip()
        }
        return a?.ref != nil
    }

    /// The line and what's under it, as Markdown for another app.
    func markdown(_ l: Line) -> String { Core.ask(Ask(do: "text", ref: l.ref)).text ?? l.text }

    // MARK: The scrap sheet

    func pick(_ s: Scrap) {
        finishScrap()
        pickedScrap = scraps.first { $0 == s }
    }

    func scribble(x: Int, y: Int) {
        stop()
        (scribbling, words) = (Scribble(x: x, y: y, scrap: nil), "")
    }

    func scribble(on s: Scrap) {
        finishScrap()
        guard scraps.contains(s) else { return }
        (scribbling, pickedScrap, words) = (Scribble(x: s.x, y: s.y, scrap: s), nil, s.text)
    }

    func finishScrap() {
        guard let at = scribbling else { return }
        scribbling = nil
        let empty = words.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        if at.scrap?.text == words || at.scrap == nil && empty { return }
        act(Ask(do: "scrapwrite", text: words, scrap: at.scrap, x: at.x, y: at.y))
    }

    func move(_ s: Scrap, x: Int, y: Int) {
        guard x != s.x || y != s.y else { return }
        pickedScrap = act(Ask(do: "scrapmove", scrap: s, x: max(x, 0), y: max(y, 0)))?.scraps?.first
    }

    func lift(_ s: Scrap) {
        pickedScrap = nil
        if act(Ask(do: "scraplift", date: today, scrap: s)) != nil { say("On today's page now.") }
    }

    func drop(_ s: Scrap) {
        pickedScrap = nil
        if act(Ask(do: "scrapwrite", text: "", scrap: s, x: s.x, y: s.y)) != nil { say("Deleted. Undo is at the top.") }
    }

    // MARK: Finding, and Siri

    func find(_ words: String) -> Answer { Core.ask(Ask(do: "find", text: words)) }

    /// Opens the page a line is on, with the line picked.
    func show(_ l: Line) {
        show(l.ref.date)
        picked = day.lines.first { $0.ref == l.ref }?.ref
        folded = folded.filter { !$0.hasPrefix(l.ref.date) }
    }

    /// A line for today that came from outside the app.
    func jot(_ text: String) -> Bool {
        act(Ask(do: "add", date: Dates.name(.now), text: text, by: 0))?.ref != nil
    }

    /// Today in a sentence or two, to be read out.
    var spoken: String {
        let ls = (Core.ask(Ask(do: "day", date: today)).days?.first?.lines ?? [])
        let events = ls.filter { $0.mark == .event }.map(\.text), tasks = ls.filter { $0.mark == .task }.map(\.text)
        var out: [String] = []
        if !events.isEmpty { out.append("Today: " + events.joined(separator: ", ") + ".") }
        out.append(tasks.isEmpty ? "Nothing's left to do." : "\(tasks.count) left: " + tasks.joined(separator: ", ") + ".")
        return out.joined(separator: " ")
    }

    // MARK: The shared folder

    /// The app came to the front: join the two copies, then bring along what wasn't finished.
    func wake() async {
        let now = Dates.name(.now)
        if now != today {
            stop()
            today = now
            weekDate = now
            day = Day(date: now, lines: [], left: 0)
            tab = .today
        }
        load()
        // What was finished on the Mac shouldn't come along, so the folder goes first, for a few seconds at the most.
        Task { await join() }
        for _ in 0..<30 {
            try? await Task.sleep(for: .milliseconds(100))
            if !joining { break }
        }
        if editing == nil, scribbling == nil {
            act(Ask(do: "roll", today: today))
        }
    }

    private func join(after wait: Duration) {
        guard !again else { return }
        again = true
        Task {
            try? await Task.sleep(for: wait)
            again = false
            await join()
        }
    }

    func join() async {
        guard !joining else { return join(after: .seconds(2)) }
        joining = true
        defer { joining = false }
        if isShared != true { isShared = await shared.open() }
        guard isShared == true, let look = await shared.look() else { return }
        // Not while a line is being written: the page would move under the person's fingers.
        guard editing == nil, scribbling == nil else { return join(after: .seconds(3)) }
        for copy in look.aside.flatMap({ name, texts in texts.map { [name: $0] } }) { _ = Core.ask(Ask(do: "take", files: copy)) }
        let a = Core.ask(Ask(do: "merge", files: look.files, coming: look.coming))
        let before = pickedLine
        load()
        if let b = before, pickedLine == nil { picked = day.lines.first { $0.text == b.text && $0.mark == b.mark }?.ref }
        let files = a.files ?? [:]
        let done = await shared.write(files, after: look)
        if !done.isEmpty { _ = Core.ask(Ask(do: "merged", files: done)) }
        if done.count < files.count || !look.coming.isEmpty { join(after: .seconds(5)) }
    }
}
