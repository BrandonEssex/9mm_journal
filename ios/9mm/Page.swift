import SwiftUI

struct MarkView: View {
    let mark: Mark

    var body: some View {
        switch mark {
        case .task: Circle().frame(width: 10, height: 10)
        case .done: Image(systemName: "xmark").font(.system(size: 13, weight: .semibold)).foregroundStyle(Color.soft)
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

    var body: some View {
        ScrollViewReader { scroll in
            List {
                ForEach(rows, id: \.id) { row in
                    Row(book: book, line: row.line)
                        .listRowInsets(EdgeInsets())
                        .listRowSeparatorTint(Color.rule)
                        .listRowBackground(row.line.ref == book.picked ? Color.pick : Color.paper)
                        .alignmentGuide(.listRowSeparatorLeading) { _ in 0 }
                        .alignmentGuide(.listRowSeparatorTrailing) { $0.width }
                        .swipeActions(edge: .leading, allowsFullSwipe: true) {
                            Button("Under", systemImage: "arrow.right.to.line") { book.nest(1, row.line) }.tint(Color.act)
                        }
                        .swipeActions(edge: .trailing, allowsFullSwipe: false) {
                            if row.line.depth > 0 {
                                Button("Out", systemImage: "arrow.left.to.line") { book.nest(-1, row.line) }.tint(Color.act)
                            }
                            Button("Delete", systemImage: "trash") { book.drop(row.line) }.tint(Color.bad)
                        }
                        .contextMenu { if row.line.ref != book.editing { LineMenu(book: book, line: row.line) } } // holding the words is for pasting then
                }
                Group {
                    if book.fresh, book.editing == nil { Welcome(book: book) } else if book.editing == nil { blank }
                }
                .listRowInsets(EdgeInsets())
                .listRowSeparator(.hidden, edges: .bottom)
                .listRowSeparatorTint(Color.rule)
                .listRowBackground(Color.paper)
            }
            .listStyle(.plain)
            .scrollContentBackground(.hidden)
            .environment(\.defaultMinListRowHeight, 54)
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
        Button { book.writeHere() } label: {
            HStack(spacing: 0) {
                Image(systemName: "plus").font(.system(size: 13, weight: .semibold)).frame(width: 52, height: 53)
                Text("Write a line")
            }
            .foregroundStyle(Color.soft)
            .frame(maxWidth: .infinity, minHeight: 240, alignment: .topLeading)
            .contentShape(.rect)
        }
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

    private var tall: CGFloat { small ? 44 : 53 }

    var body: some View {
        HStack(spacing: 0) {
            Button { book.toggle(line) } label: {
                MarkView(mark: line.mark).scaleEffect(small ? 0.85 : 1).frame(width: small ? 44 : 52, height: tall).contentShape(.rect)
            }
            .accessibilityLabel(line.mark == .done ? "Finished" : line.mark.name)
            .accessibilityHint(line.mark == .done ? "Opens it again" : line.mark == .task || line.mark == .waiting ? "Ticks it off" : "")
            if book.editing == line.ref, over == (book.search != nil) {
                Field(text: $book.words, name: "The line", id: "line", style: small ? .callout : .body, key: small ? .done : .next, pasted: { book.paste($0) }) { book.next() }
                    .padding(.trailing, 16)
                    .frame(maxWidth: .infinity, minHeight: tall)
            } else {
                Button { tapped.map { $0() } ?? book.pick(line) } label: {
                    Text(colored(line.text))
                        .strikethrough(line.mark == .done)
                        .foregroundStyle(line.mark == .done || line.mark == .waiting ? Color.soft : Color.ink)
                        .multilineTextAlignment(.leading)
                        .padding(.vertical, 6)
                        .padding(.trailing, !small && (line.kids > 0 || line.days != nil) ? 0 : 16)
                        .frame(maxWidth: .infinity, minHeight: tall, alignment: .leading)
                        .contentShape(.rect)
                }
                .accessibilityValue(line.mark == .task || line.mark == .plain ? "" : line.mark.name)
            }
            if let n = line.days, line.mark == .task, !small {
                Button { book.question(line) } label: {
                    Text("\(n) days").font(.footnote.bold()).foregroundStyle(Color.act)
                        .padding(.horizontal, 12).frame(minHeight: tall).contentShape(.rect)
                }
                .accessibilityLabel("\(n) days. Keep it, or let it go")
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
    }
}

struct Week: View {
    let book: Book

    var body: some View {
        ScrollViewReader { scroll in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 0) {
                    ForEach(book.week, id: \.date) { d in
                        Divider().overlay(Color.rule)
                        day(d)
                    }
                }
                .padding(.bottom, 16)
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

    private func day(_ d: Day) -> some View {
        let now = d.date == book.today, date = Dates.date(d.date)
        return VStack(alignment: .leading, spacing: 0) {
            Button { book.show(d.date) } label: {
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
            ForEach(d.lines) { l in
                Row(book: book, line: l, small: true)
                    .padding(.leading, 38)
                    .background(l.ref == book.picked ? Color.pick : .clear)
                    .contextMenu { if l.ref != book.editing { LineMenu(book: book, line: l, whole: false) } }
                    .id(l.ref)
            }
        }
        .padding(.bottom, d.lines.isEmpty ? 0 : 8)
    }
}
