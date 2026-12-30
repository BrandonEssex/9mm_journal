import Accessibility
import Foundation
import Observation
import WidgetKit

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
    var tab = Tab.today { didSet { if tab != oldValue { stop(); leave(week: oldValue == .week); month = nil; load() } } }
    /// A day of the month that's showing, when it's a month and not a day.
    private(set) var month: String?
    private(set) var monthDays: [Day] = []
    let sweep = Sweep()

    /// The line the bar at the bottom is about.
    private(set) var picked: Ref?
    /// The line being written, and its words so far.
    private(set) var editing: Ref?
    var words = "" { didSet { if new != nil { hold(words, on: day.date) } } }

    /// A new line is only on the screen until it's finished: which line it goes under or beside, and where that is.
    private struct New {
        var ref: Ref?, by: Int, mark: Mark
        var at: Int, deep: Int
    }
    private var new: New?
    private var newRef: Ref { Ref(date: day.date, at: -1, raw: "") }

    /// The quick add sheet is up.
    var adding = false
    /// A written page is being read from a photo.
    var reading = false
    /// The line that a day is being picked for.
    var sending: Line?

    /// Find is up, with these words to begin with.
    struct Search: Hashable, Identifiable {
        var words: String
        var id: String { words }
    }
    var search: Search? { didSet { if search != oldValue { stop(); found = []; load() } } }
    /// What it shows.
    var found: [Line] = []
    /// Goes up whenever something may have changed, so Find can look again.
    private(set) var changes = 0

    /// The task that's being asked about: do it, shelve it or cross it out.
    var asking: Ref?

    /// Words being written on the scrap sheet: where, and the ones they take the place of.
    struct Scribble: Hashable { var x: Int, y: Int, scrap: Scrap? }
    private(set) var scraps: [Scrap] = []
    private(set) var pickedScrap: Scrap?
    private(set) var scribbling: Scribble?

    private var folded: Set<String> = []
    private(set) var message: String?
    /// The message is about something that one press can take back.
    private(set) var takesBack = false
    private var messages = 0

    private let shared: Shared
    /// Words that aren't on a page yet, in case the app is closed while they're being written.
    private let draft: URL
    private(set) var isShared: Bool?
    private var joining = false
    private var again = false

    init(pages: URL, shared: Shared) {
        self.shared = shared
        draft = pages.appending(path: "draft.txt")
        day = Day(date: Dates.name(.now), lines: [], left: 0)
        let dir = pages.appending(path: "pages").path, base = pages.appending(path: "shared").path
        for d in [dir, base] { try? FileManager.default.createDirectory(atPath: d, withIntermediateDirectories: true) }
        _ = Core.ask(Ask(do: "open", dir: dir, base: base))
        _ = Core.ask(Ask(do: "tidy"))
        if let kept = try? String(contentsOf: draft, encoding: .utf8), let cut = kept.firstIndex(of: "\n") {
            let a = Core.ask(Ask(do: "add", date: String(kept[..<cut]), text: String(kept[kept.index(after: cut)...]), by: 0))
            if a.error == nil { hold("", on: today) }
        }
        load()
    }

    // MARK: Looking

    var date: String { day.date }

    /// The day's lines, with the one that's being written among them.
    private var page: [Line] {
        var out = day.lines
        if let n = new {
            let i = out.firstIndex { $0.ref.at >= n.at } ?? out.count
            out.insert(Line(ref: newRef, depth: n.deep, kids: 0, mark: n.mark, text: ""), at: i)
        }
        return out
    }

    /// The lines on the page that aren't folded away.
    var lines: [Line] { shown(page) }

    func shown(_ lines: [Line]) -> [Line] {
        var hidden = Int.max
        return lines.filter { l in
            if l.depth > hidden { return false }
            hidden = isFolded(l) ? l.depth : .max
            return true
        }
    }

    func isFolded(_ l: Line) -> Bool { l.kids > 0 && folded.contains(l.ref.date + l.text) }

    func fold(_ l: Line) {
        folded.formSymmetricDifference([l.ref.date + l.text])
        changes += 1
    }

    // Pages that aren't open, for the pictures of them.
    func peek(_ date: String) -> Day {
        date == day.date ? day : Core.ask(Ask(do: "day", date: date, today: today)).days?.first ?? Day(date: date, lines: [], left: 0)
    }
    func peekWeek(_ date: String) -> [Day] { Core.ask(Ask(do: "week", date: date)).days ?? [] }
    func peekMonth(_ date: String) -> [Day] { Core.ask(Ask(do: "month", date: date)).days ?? [] }

    /// The page that's open.
    var leaf: Leaf { tab == .week ? .week(weekDate) : month.map { .month($0) } ?? .day(day.date) }

    func go(_ leaf: Leaf) {
        switch leaf {
        case .day(let d): show(d)
        case .week(let d):
            weekDate = d
            if tab == .week { stop(); load() } else { tab = .week }
        case .month(let d):
            stop()
            tab = .today
            month = d
            load()
        }
    }

    func line(_ r: Ref) -> Line? { known.first { $0.ref == r } }

    var pickedLine: Line? { picked.flatMap { p in known.first { $0.ref == p } } }

    /// The lines that can be picked now: on the day, in the week or in what Find shows.
    private var known: [Line] { search != nil ? found : tab == .week ? week.flatMap(\.lines) : page }
    private var onPage: Bool { search == nil && tab == .today }

    /// Under and Out are off when there's nowhere to go.
    var canNest: Bool {
        if let n = new { return n.ref != nil && n.by > 0 }
        guard let l = pickedLine, let i = day.lines.firstIndex(of: l), i > 0 else { return false }
        return day.lines[..<i].last { $0.depth <= l.depth }.map { $0.depth == l.depth && $0.mark != .plain } ?? false
    }
    var canUnnest: Bool { (pickedLine?.depth ?? 0) > 0 }

    func load() {
        if let m = month { monthDays = peekMonth(m) }
        if tab == .week { week = Core.ask(Ask(do: "week", date: weekDate)).days ?? [] }
        if tab == .scrap { scraps = Core.ask(Ask(do: "scrap")).scraps ?? [] }
        let a = Core.ask(Ask(do: "day", date: day.date, today: today))
        if let d = a.days?.first { day = d }
        if var n = new, let p = spot(n.ref, n.by) { (n.at, n.deep) = p; new = n }
        fresh = day.lines.isEmpty && Core.ask(Ask(do: "fresh")).text != nil
        canUndo = a.undo
        changes += 1
        glance()
    }

    /// What the Lock Screen shows, a moment after the last change.
    private func glance() {
        glancing?.cancel()
        glancing = Task {
            try? await Task.sleep(for: .milliseconds(400))
            guard !Task.isCancelled, let days = Core.ask(Ask(do: "glance", today: Dates.name(.now))).glance else { return }
            // the shared folder and the widgets can take their time, and nobody should wait for them
            await Task.detached(priority: .utility) {
                if Glances.save(days) { WidgetCenter.shared.reloadAllTimelines() }
            }.value
        }
    }
    @ObservationIgnored private var glancing: Task<Void, Never>?

    func thisWeek() {
        weekDate = today
        if tab == .week { load() } else { tab = .week }
    }

    func show(_ date: String) {
        stop()
        leave()
        day = Day(date: date, lines: [], left: 0)
        month = nil
        tab = .today
        load()
    }

    /// A task that was written or opened again on an older page comes along to today when that page is left.
    private func leave(week: Bool = false) {
        if day.date < today || week { _ = Core.ask(Ask(do: "roll", today: today)) }
    }

    /// Says something for a moment, with a button that takes it back when it can be.
    func say(_ text: String, undo: Bool = false, for time: Duration = .seconds(3)) {
        messages += 1
        let mine = messages
        (message, takesBack) = (text, undo)
        AccessibilityNotification.Announcement(text).post()
        Task {
            try? await Task.sleep(for: undo ? .seconds(6) : time)
            if mine == messages { message = nil }
        }
    }

    // MARK: Changing

    @discardableResult
    private func act(_ ask: Ask) -> Answer? {
        if takesBack { (message, takesBack) = (nil, false) } // undo would be about this now
        let a = Core.ask(ask)
        load()
        if let e = a.error {
            say(e == "changed" ? "That line changed somewhere else." : "That didn't work. Nothing was changed.")
            return nil
        }
        join(after: .seconds(1))
        return a
    }

    func pick(_ l: Line) {
        guard !sweep.busy else { return }
        if editing != nil { finish() }
        // a line above it may just have been written
        guard let l = known.first(where: { $0.ref == l.ref }) ?? known.first(where: { $0.ref.date == l.ref.date && $0.ref.raw == l.ref.raw }) else { return }
        asking = nil
        if picked == l.ref { edit(l) } else { picked = l.ref }
    }

    func edit(_ l: Line) {
        if l.mark != .plain { open(l.ref, l.text) }
    }

    private func open(_ r: Ref, _ text: String) { (editing, picked, words) = (r, r, text) }

    /// Puts down what was being written.
    @discardableResult
    func finish() -> Ref? {
        guard let r = editing else { return picked }
        let text = words.trimmingCharacters(in: .whitespacesAndNewlines)
        let was = (found + known + page).first { $0.ref == r }?.text, n = new
        (editing, new) = (nil, nil)
        if text.isEmpty {
            picked = nil
        } else if let n {
            let first = fresh
            picked = write(text, n)
            if first, picked != nil { tip() }
        } else if text != was {
            // when the line has changed on the Mac meanwhile, both stay
            picked = act(Ask(do: "words", ref: r, text: text))?.ref ?? act(Ask(do: "add", date: r.date, text: text, by: 0))?.ref
        }
        if n != nil, text.isEmpty || picked != nil { hold("", on: day.date) }
        return picked
    }

    private func write(_ text: String, _ n: New) -> Ref? {
        // a task has no mark sent along, so "3pm dentist" can be an event and "- it drips" a note
        let mark = n.mark == .task ? nil : n.mark
        if let r = act(Ask(do: "add", date: day.date, ref: n.ref, text: text, mark: mark, by: n.by))?.ref { return r }
        // the line it was to go under is gone, or there's nothing here but a dash
        return act(Ask(do: "add", date: day.date, text: text, mark: n.mark, by: 0))?.ref
    }

    /// Keeps words that aren't on a page yet. With none there's nothing to keep.
    func hold(_ text: String, on date: String) {
        let text = text.trimmingCharacters(in: .whitespacesAndNewlines)
        if text.isEmpty {
            try? FileManager.default.removeItem(at: draft)
        } else {
            try? Data((date + "\n" + text).utf8).write(to: draft)
        }
    }

    func stop() {
        finishScrap()
        finish()
        (picked, pickedScrap, asking) = (nil, nil, nil)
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

    /// Where a new line would go: before which line of the file, and how deep.
    private func spot(_ ref: Ref?, _ by: Int) -> (at: Int, deep: Int)? {
        let a = Core.ask(Ask(do: "place", date: day.date, ref: ref, by: by))
        return a.error == nil ? (a.at, a.deep) : nil
    }

    private func begin(_ ref: Ref?, by: Int, mark: Mark = .task) {
        guard let p = spot(ref, by) else { return }
        new = New(ref: ref, by: by, mark: mark, at: p.at, deep: p.deep)
        open(newRef, "")
    }

    /// Next: the line after this one, beside it.
    func next() {
        guard let l = editing else { return }
        guard onPage else { finish(); return } // a new line has its place on the day's own page
        guard !words.trimmingCharacters(in: .whitespaces).isEmpty else { return stop() }
        let mark = new?.mark ?? day.lines.first { $0.ref == l }?.mark
        if let r = finish() { begin(r, by: 1, mark: mark == .note ? .note : .task) }
    }

    func addUnder() {
        guard let r = finish() else { return }
        if let l = pickedLine { unfold(l) }
        begin(r, by: 0)
    }

    private func unfold(_ l: Line) { folded.remove(l.ref.date + l.text) }

    /// Under (1) or Out (-1), for the picked line or for this one. A line that's being written stays open.
    func nest(_ by: Int, _ line: Line? = nil) {
        if line == nil, let n = new {
            guard n.ref != nil, n.by >= by, by > 0 || n.deep > 0, let p = spot(n.ref, n.by - by) else { return }
            new = New(ref: n.ref, by: n.by - by, mark: n.mark, at: p.at, deep: p.deep)
            return
        }
        let open = line == nil && editing != nil, text = words
        let mine = line == nil || line?.ref == editing, put = finish()
        guard let r = mine ? put : line?.ref else { return }
        let to = act(Ask(do: "nest", ref: r, by: by))?.ref
        if mine { picked = to }
        if open, let to { self.open(to, text) }
    }

    /// Where a line is, once what was being written is on the page.
    private func put(_ l: Line) -> Ref {
        let mine = editing == l.ref, r = finish()
        stop()
        return mine ? r ?? l.ref : l.ref
    }

    func toggle(_ l: Line) {
        guard !sweep.busy else { return }
        let mine = picked == l.ref, open = editing == l.ref, put = finish()
        guard let r = open ? put : l.ref else { return }
        switch l.mark {
        case .task, .waiting, .done:
            let to = act(Ask(do: "toggle", ref: r))?.ref
            if mine { picked = to }
        default: picked = r
        }
    }

    func mark(_ l: Line, _ m: Mark) { act(Ask(do: "mark", ref: put(l), mark: m)) }
    func slide(_ l: Line, _ by: Int) { act(Ask(do: "slide", ref: put(l), by: by)) }

    func move(_ l: Line, to date: String) {
        if act(Ask(do: "move", date: date, ref: put(l))) != nil { say("Moved to \(Dates.say(date))", undo: true) }
    }

    func drop(_ l: Line) {
        if act(Ask(do: "drop", ref: put(l))) != nil { say("Deleted", undo: true) }
    }

    /// A swipe to the right: done, or open again.
    func done(_ l: Line) {
        guard l.ticks else { return }
        let r = put(l)
        act(Ask(do: "finish", ref: r))
    }

    /// Where a swipe to the left sends a line: tomorrow, or the day after a page that's further on.
    func after(_ l: Line) -> String { Dates.add(1, to: max(l.ref.date, today)) }

    /// It has moved three times: is it still worth doing?
    func question(_ l: Line) {
        guard !sweep.busy else { return }
        let was = asking
        stop()
        if was != l.ref { (picked, asking) = (l.ref, l.ref) }
    }

    /// First on the page, and nothing asks about it for another three days.
    func first(_ l: Line) {
        if act(Ask(do: "first", ref: put(l))) != nil { say("First on the page", undo: true) }
    }

    func shelve(_ l: Line) {
        if act(Ask(do: "shelve", ref: put(l))) != nil { say("On the Scrap sheet", undo: true) }
    }

    func cross(_ l: Line) {
        if act(Ask(do: "drop", ref: put(l))) != nil { say("Crossed out", undo: true) }
    }

    func bringBack(_ l: Line) {
        if act(Ask(do: "add", date: today, text: l.text, by: 0)) != nil { say("Back on today's page", undo: true) }
    }

    // MARK: What comes back

    func said(_ when: String) -> String { Core.ask(Ask(do: "said", when: when)).text ?? "" }
    var chores: [Chore] { Core.ask(Ask(do: "chores")).chores ?? [] }

    func `repeat`(_ text: String, _ mark: Mark?, when: String) -> Bool {
        act(Ask(do: "chore", today: today, text: text, mark: mark, when: when))?.chores != nil
    }

    func stopRepeating(_ c: Chore) { act(Ask(do: "unchore", text: c.raw, when: c.when)) }

    func undo() {
        if scribbling != nil { return finishScrap() }
        if editing != nil { finish(); return }
        (picked, pickedScrap) = (nil, nil)
        act(Ask(do: "undo"))
    }

    func add(_ text: String, _ mark: Mark?, on date: String, under: Ref?) -> Bool {
        let first = fresh
        let ref = act(Ask(do: "add", date: date, ref: under, text: text, mark: mark, by: 0))?.ref
            ?? act(Ask(do: "add", date: date, text: text, mark: mark ?? .task, by: 0))?.ref
        if first, ref != nil { tip() }
        if date < today { act(Ask(do: "roll", today: today)) }
        return ref != nil
    }

    // MARK: Lists from other apps

    /// Every row a line, under this one.
    func paste(_ text: String, under l: Line) {
        unfold(l)
        paste(text, on: day.date, at: put(l), by: 0)
    }

    /// The same while a line is being written: in its place when it's still empty, and otherwise under it.
    func paste(_ text: String) {
        if let n = new, words.trimmingCharacters(in: .whitespaces).isEmpty {
            stop()
            paste(text, on: day.date, at: n.ref, by: n.by)
        } else if let r = finish() {
            paste(text, on: day.date, at: r, by: 0)
        }
    }

    @discardableResult
    func paste(_ text: String, on date: String, at ref: Ref?, by: Int) -> Int {
        let n = act(Ask(do: "paste", date: date, ref: ref, text: text, by: by))?.count ?? 0
        picked = nil
        if n > 0 { say(n == 1 ? "1 line added" : "\(n) lines added", undo: true) }
        return n
    }

    // MARK: A written page

    func lines(from boxes: [Box]) -> [Penned] { Core.ask(Ask(do: "paper", boxes: boxes)).lines ?? [] }

    /// Writes what was read, all of it in one go that one undo takes back.
    func enter(_ lines: [Penned], on date: String) -> Bool {
        stop()
        guard let n = act(Ask(do: "enter", date: date, lines: lines))?.count, n > 0 else { return false }
        say((n == 1 ? "1 line" : "\(n) lines") + " added to \(Dates.say(date))", undo: true)
        if date < today { leave() }
        return true
    }

    /// Up comes the camera, after whatever is up now has gone down.
    func read() {
        let wait = adding || search != nil
        (adding, search) = (false, nil)
        stop()
        Task {
            if wait { try? await Task.sleep(for: .milliseconds(700)) }
            reading = true
        }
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
        if act(Ask(do: "scraplift", date: today, scrap: s)) != nil { say("On today's page now", undo: true) }
    }

    func drop(_ s: Scrap) {
        pickedScrap = nil
        if act(Ask(do: "scrapwrite", text: "", scrap: s, x: s.x, y: s.y)) != nil { say("Deleted", undo: true) }
    }

    // MARK: Finding, and Siri

    func find(_ words: String) -> Answer {
        let a = Core.ask(Ask(do: "find", today: today, text: words))
        found = (a.days ?? []).filter { !$0.date.isEmpty }.flatMap(\.lines)
        return a
    }

    /// Opens the page a line is on, with the line picked.
    func show(_ l: Line) {
        search = nil
        if l.ref.date == "scrap" {
            tab = .scrap
            let row = l.ref.at
            pickedScrap = scraps.first { ($0.y..<$0.y + max($0.high, 1)).contains(row) && $0.text.contains(l.text) }
            return
        }
        show(l.ref.date)
        picked = day.lines.first { $0.ref == l.ref }?.ref
        folded = folded.filter { !$0.hasPrefix(l.ref.date) }
    }

    /// Straight to an empty line, from the Lock Screen or the Action button.
    func write() {
        let wait = search != nil || sending != nil
        (search, sending) = (nil, nil)
        stop()
        guard !adding else { return }
        // a sheet that's up has to go down first
        Task {
            if wait { try? await Task.sleep(for: .milliseconds(700)) }
            adding = true
        }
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
            month = nil
        }
        load()
        // What was finished on the Mac shouldn't come along, so the folder goes first, for a few seconds at the most.
        await join(within: 30)
        if editing == nil, scribbling == nil {
            act(Ask(do: "roll", today: today))
        }
    }

    /// Joins, and goes on without waiting for the end of it when that takes more than so many tenths of a second.
    func join(within tenths: Int) async {
        Task { await join() }
        for _ in 0..<tenths {
            try? await Task.sleep(for: .milliseconds(100))
            if !joining { break }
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
