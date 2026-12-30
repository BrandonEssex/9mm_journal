import SwiftUI

struct MarkView: View {
    let mark: Mark

    var body: some View {
        switch mark {
        case .task: Circle().frame(width: 10, height: 10)
        case .done: Cross().stroke(Color.soft, style: pen).frame(width: 13, height: 13)
        case .event: Circle().strokeBorder(Color.act, lineWidth: 2.4).frame(width: 14, height: 14)
        case .note: Capsule().fill(Color.soft).frame(width: 11, height: 2.4)
        case .waiting: Text("~").font(.system(size: 24, weight: .bold)).foregroundStyle(Color.act).frame(height: 14)
        case .plain: Color.clear.frame(width: 10, height: 10)
        }
    }
}

/// The words, with the +projects picked out.
func colored(_ text: String) -> AttributedString {
    var out = AttributedString(text)
    for m in text.matches(of: /(?:^|\s)(\+\p{L}[\p{L}\p{N}_-]*)/) {
        if let r = Range(m.output.1.startIndex..<m.output.1.endIndex, in: out) {
            out[r].foregroundColor = .act
            out[r].inlinePresentationIntent = .stronglyEmphasized
        }
    }
    return out
}

struct Page: View {
    @Bindable var book: Book
    let turner: Turner

    var body: some View {
        ScrollViewReader { scroll in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 0) {
                    ForEach(rows, id: \.id) { row in
                        DayRow(book: book, line: row.line)
                            .background(row.line.ref == book.picked ? Color.pick : .clear)
                            .spot(row.line.ref)
                            .contextMenu { if row.line.ref != book.editing { LineMenu(book: book, line: row.line) } } // holding the words is for pasting then
                            .transition(.asymmetric(insertion: .opacity, removal: .offset(x: -70).combined(with: .opacity)))
                    }
                    if book.fresh, book.editing == nil { Welcome(book: book) } else if book.editing == nil { blank }
                }
                .felt(book, turner)
            }
            .id(book.date) // another day starts at its top
            .onChange(of: book.editing) { _, r in
                guard let r, let id = rows.first(where: { $0.line.ref == r })?.id else { return }
                // once now, and once more when the keyboard is all the way up
                withAnimation { scroll.scrollTo(id) }
                Task {
                    try? await Task.sleep(for: .milliseconds(400))
                    withAnimation { scroll.scrollTo(id) }
                }
            }
            .onChange(of: book.picked) { _, r in
                guard book.editing == nil, let r, let id = rows.first(where: { $0.line.ref == r })?.id else { return }
                Task {
                    try? await Task.sleep(for: .milliseconds(150)) // the bar is there by then
                    withAnimation { scroll.scrollTo(id) }
                }
            }
            .onChange(of: book.words.count / 8) { // a long line has more rows as it goes
                guard let r = book.editing, let id = rows.first(where: { $0.line.ref == r })?.id else { return }
                scroll.scrollTo(id)
            }
        }
    }

    /// The paper under the last line. A tap anywhere on it starts a new one.
    private var blank: some View {
        Button { if !book.sweep.busy, turner.idle { book.writeHere() } } label: { Blank().contentShape(.rect) }
            .buttonStyle(.plain)
            .accessibilityLabel("Write a line")
    }

    /// A line keeps its row while its mark or place changes, so the page moves instead of jumping.
    private var rows: [(id: String, line: Line)] {
        var seen: [String: Int] = [:]
        return book.lines.map { l in
            seen[l.text, default: 0] += 1
            return ("\(book.date) \(l.text) \(seen[l.text]!)", l)
        }
    }
}

struct Blank: View {
    var body: some View {
        HStack(spacing: 0) {
            Image(systemName: "plus").font(.system(size: 13, weight: .semibold)).frame(width: 52, height: 54)
            Text("Write a line")
        }
        .foregroundStyle(Color.soft)
        .frame(maxWidth: .infinity, minHeight: 240, alignment: .topLeading)
    }
}

/// A line and the rule under it.
struct DayRow: View {
    let book: Book, line: Line

    var body: some View {
        Row(book: book, line: line).overlay(alignment: .bottom) { Rectangle().fill(Color.rule).frame(height: 0.5) }
    }
}

/// A day's lines the way the page has them, for its picture.
struct DayLines: View {
    let book: Book, day: Day

    var body: some View {
        ForEach(book.shown(day.lines)) { DayRow(book: book, line: $0) }
        if book.fresh { Welcome(book: book) } else { Blank() }
    }
}

/// Everything else that can be done to a line, when it's held.
struct LineMenu: View {
    let book: Book, line: Line
    var whole = true

    private var projects: [String] { line.text.matches(of: /(?:^|\s)(\+\p{L}[\p{L}\p{N}_-]*)/).map { String($0.output.1) } }

    var body: some View {
        if line.mark != .plain {
            Button("Edit", systemImage: "pencil") { book.edit(line) }
            Section("Change to") {
                ForEach(Mark.kinds.filter { $0 != line.mark }, id: \.self) { m in Button(m.name) { book.mark(line, m) } }
            }
        }
        if whole {
            Section {
                Button("Move up", systemImage: "arrow.up") { book.slide(line, -1) }
                Button("Move down", systemImage: "arrow.down") { book.slide(line, 1) }
            }
        }
        if book.search == nil {
            ForEach(projects, id: \.self) { p in
                Button("Everything with \(p)", systemImage: "magnifyingglass") { book.search = .init(words: p) }
            }
        }
        if line.goes { Menu("Move", systemImage: "calendar") { DayMenu(book: book, line: line) } }
        if whole, line.mark != .plain, UIPasteboard.general.hasStrings {
            Button("Paste under it", systemImage: "doc.on.clipboard") {
                if let text = UIPasteboard.general.string { book.paste(text, under: line) }
            }
        }
        Button("Delete", systemImage: "trash", role: .destructive) { book.drop(line) }
    }
}

struct Row: View {
    @Bindable var book: Book
    let line: Line
    /// In the week and in Find the lines sit closer, and have no arrow to fold them with.
    var small = false
    /// Find covers the page, so a line that's in both is written in only one of them.
    var over = false
    /// What a tap on the words does, when that isn't picking the line.
    var tapped: (() -> Void)?

    private var tall: CGFloat { small ? 44 : 54 }

    /// How far a finger has taken this line, and what that makes of it.
    private var x: CGFloat { book.sweep.ref == line.ref ? book.sweep.x : 0 }
    private var far: CGFloat { min(1, abs(x) / Sweep.full) }
    private var done: CGFloat {
        let now: CGFloat = line.mark == .done ? 1 : 0
        return x > 0 && line.ticks ? abs(now - far) : now
    }
    private var gone: CGFloat { x < 0 && line.goes ? far : 0 }
    private var shift: CGFloat { x == 0 ? 0 : x * ((x > 0 ? line.ticks : line.goes) ? 0.24 : 0.07) }

    var body: some View {
        HStack(spacing: 0) {
            Button { withAnimation(.easeOut(duration: 0.3)) { book.toggle(line) } } label: {
                Symbol(mark: line.mark, done: done, gone: gone).scaleEffect(small ? 0.85 : 1).frame(width: small ? 44 : 52, height: tall).contentShape(.rect)
            }
            .accessibilityLabel(line.mark == .done ? "Finished" : line.mark.name)
            .accessibilityHint(line.mark == .done ? "Opens it again" : line.mark == .task || line.mark == .waiting ? "Ticks it off" : "")
            if book.editing == line.ref, over == (book.search != nil) {
                Field(text: $book.words, name: "The line", id: "line", style: small ? .callout : .body, key: small ? .done : .next, pasted: { book.paste($0) }) { book.next() }
                    .padding(.trailing, 16)
                    .frame(maxWidth: .infinity, minHeight: tall)
            } else {
                Button { tapped.map { $0() } ?? book.pick(line) } label: {
                    Inked(text: colored(line.text), done: done, color: line.mark == .waiting ? .soft : .ink)
                        .multilineTextAlignment(.leading)
                        .padding(.vertical, 6)
                        .padding(.trailing, !small && (line.kids > 0 || line.days != nil) ? 0 : 16)
                        .frame(maxWidth: .infinity, minHeight: tall, alignment: .leading)
                        .contentShape(.rect)
                }
                .accessibilityValue(line.mark == .task || line.mark == .plain ? "" : line.mark.name)
                .accessibilityActions { // what the swipes do
                    if line.ticks { Button(line.mark == .done ? "Open again" : "Finish") { book.done(line) } }
                    if line.goes { Button("Move to \(Dates.say(book.after(line)))") { book.move(line, to: book.after(line)) } }
                }
            }
            if let n = line.days, line.mark == .task, !small {
                Button { book.question(line) } label: {
                    Text("\(n)").font(.footnote.bold()).monospacedDigit().foregroundStyle(Color.act)
                        .dynamicTypeSize(...DynamicTypeSize.xxLarge)
                        .frame(minWidth: 26, minHeight: 26)
                        .overlay(Circle().strokeBorder(Color.act, lineWidth: 1.8))
                        .frame(minWidth: 50, minHeight: tall).contentShape(.rect)
                }
                .accessibilityLabel("Moved \(n) times. Do it, shelve it or cross it out")
            }
            if line.kids > 0, !small {
                Button { withAnimation(.snappy) { book.fold(line) } } label: {
                    HStack(spacing: 3) {
                        if book.isFolded(line) { Text("\(line.kids)").font(.subheadline) }
                        Image(systemName: "chevron.down")
                            .font(.footnote.weight(.semibold))
                            .rotationEffect(.degrees(book.isFolded(line) ? -90 : 0))
                    }
                    .foregroundStyle(Color.soft)
                    .frame(minWidth: 48, minHeight: tall)
                    .contentShape(.rect)
                }
                .accessibilityLabel("\(book.isFolded(line) ? "Show" : "Hide") \(line.kids) under it")
            }
        }
        .buttonStyle(.plain)
        .font(small ? .callout : .body)
        .padding(.leading, CGFloat(min(line.depth, 6)) * (small ? 18 : 24))
        .offset(x: shift)
        .overlay(alignment: .trailing) {
            if x < 0, line.goes {
                Text(upper(Dates.say(book.after(line))))
                    .font(.footnote.bold()).foregroundStyle(Color.act)
                    .padding(.horizontal, 16).padding(.vertical, 6)
                    .background(Color.paper, in: .capsule)
                    .scaleEffect(far < 1 ? 0.92 : 1, anchor: .trailing)
                    .opacity(far)
                    .animation(.snappy(duration: 0.15), value: far < 1)
                    .allowsHitTesting(false)
                    .accessibilityHidden(true)
            }
        }
    }

    private func upper(_ s: String) -> String { s.prefix(1).uppercased() + s.dropFirst() }
}

struct Week: View {
    let book: Book, turner: Turner

    var body: some View {
        ScrollViewReader { scroll in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 0) {
                    ForEach(book.week, id: \.date) { WeekDay(book: book, day: $0) }
                }
                .padding(.bottom, 16)
                .felt(book, turner)
            }
            .onChange(of: book.editing) { _, r in
                guard let r else { return }
                Task {
                    try? await Task.sleep(for: .milliseconds(400)) // the keyboard is up by then
                    withAnimation { scroll.scrollTo(r) }
                }
            }
        }
    }
}

struct WeekDay: View {
    let book: Book, day: Day

    var body: some View {
        let now = day.date == book.today, date = Dates.date(day.date)
        VStack(alignment: .leading, spacing: 0) {
            Rectangle().fill(Color.rule).frame(height: 0.5)
            Button { book.show(day.date) } label: {
                HStack(spacing: 16) {
                    Text(date, format: .dateTime.day()).font(.title3.bold()).frame(width: 34)
                    Text(date, format: .dateTime.weekday(.wide)).font(.body.bold())
                    Spacer()
                    Image(systemName: "chevron.right").font(.footnote.weight(.semibold)).foregroundStyle(Color.soft)
                }
                .foregroundStyle(now ? Color.act : Color.ink)
                .padding(.horizontal, 14)
                .frame(minHeight: 48)
                .contentShape(.rect)
            }
            .buttonStyle(.plain)
            .accessibilityAddTraits(.isHeader)
            .accessibilityHint("Opens the page")
            ForEach(day.lines) { l in
                Row(book: book, line: l, small: true)
                    .padding(.leading, 38)
                    .background(l.ref == book.picked ? Color.pick : .clear)
                    .spot(l.ref)
                    .contextMenu { if l.ref != book.editing { LineMenu(book: book, line: l, whole: false) } }
                    .id(l.ref)
            }
        }
        .padding(.bottom, day.lines.isEmpty ? 0 : 8)
    }
}
