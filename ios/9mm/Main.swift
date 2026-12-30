import SwiftUI

extension Color {
    static func pair(_ light: UInt32, _ dark: UInt32) -> Color {
        func ui(_ h: UInt32) -> UIColor {
            UIColor(red: CGFloat(h >> 16 & 255) / 255, green: CGFloat(h >> 8 & 255) / 255, blue: CGFloat(h & 255) / 255, alpha: 1)
        }
        return Color(uiColor: UIColor { $0.userInterfaceStyle == .dark ? ui(dark) : ui(light) })
    }

    static let act = pair(0x0B5CC4, 0x7DB4FF)
    static let onAct = pair(0xFFFFFF, 0x101214)
    static let paper = pair(0xFFFFFF, 0x17181A)
    static let ink = pair(0x16181C, 0xECEAE4)
    static let soft = pair(0x5D616A, 0xA3A5AB)
    static let rule = pair(0xCFE0EE, 0x2A3138)
    static let pick = pair(0xE6F0FC, 0x1F2D3F)
    static let back = pair(0xF6F4EF, 0x25272B)
    static let bad = pair(0xC02A1B, 0xFF8A7A)
}

struct Main: View {
    @Bindable var book: Book
    @State private var turner: Turner
    @State private var room = Turner.Room()
    @State private var turning = false
    @Environment(\.colorScheme) private var scheme
    @Environment(\.dynamicTypeSize) private var type
    @Environment(\.displayScale) private var scale
    @Environment(\.accessibilityReduceMotion) private var calm

    init(book: Book) {
        self.book = book
        _turner = State(initialValue: Turner(book))
    }

    var body: some View {
        ZStack(alignment: .top) {
            VStack(spacing: 0) {
                title
                switch book.tab {
                case .today: if let m = book.month { Month(book: book, turner: turner, date: m).id(m) } else { Page(book: book, turner: turner) }
                case .week: Week(book: book, turner: turner).id(book.weekDate)
                case .scrap: ScrapPage(book: book)
                }
            }
            Turning(turner: turner)
            Tools(book: book, turner: turner, high: room.head)
        }
        .background { // how much room there is, for the pictures of the pages
            GeometryReader { g in
                let i = g.safeAreaInsets
                Color.clear.onChange(of: [g.size.width, g.size.height, i.top, i.bottom], initial: true) {
                    guard book.editing == nil, !book.adding else { return } // the keyboard is up
                    room.size = CGSize(width: g.size.width, height: g.size.height + i.top + i.bottom)
                    (room.top, room.foot) = (i.top, i.bottom)
                }
            }
        }
        .onChange(of: scheme, initial: true) { room.scheme = scheme }
        .onChange(of: type, initial: true) { room.type = type }
        .onChange(of: scale, initial: true) { room.scale = scale }
        .onChange(of: calm, initial: true) { room.calm = calm }
        .onChange(of: room, initial: true) { turner.room = room }
        .onChange(of: book.changes) { turner.warm() }
        .onReceive(NotificationCenter.default.publisher(for: UIApplication.didEnterBackgroundNotification)) { _ in turner.cool() }
        .onReceive(NotificationCenter.default.publisher(for: UIApplication.didBecomeActiveNotification)) { _ in turner.warm() }
        .background(Color.paper)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .safeAreaInset(edge: .bottom, spacing: 0) { foot }
        .sheet(isPresented: $book.adding) { Add(book: book) }
        .sheet(isPresented: $book.reading) { PaperIn(book: book) }
        .sheet(item: $book.search) { Find(book: book, words: $0.words) }
        .modifier(Sending(book: book, here: book.search == nil))
    }

    /// The date over the page is part of the paper: it can be tapped for the month, and pulled to turn the page.
    @ViewBuilder
    private var title: some View {
        let t = Title(book: book, leaf: book.tab == .scrap ? nil : book.leaf)
            .contentShape(.rect)
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { room.head = $0 }
        if book.tab == .scrap {
            t
        } else {
            t.onTapGesture { if book.tab == .today { turner.month() } }
                .gesture(
                    DragGesture(minimumDistance: 14)
                        .onChanged { g in
                            if !turning {
                                turning = true
                                turner.drag(g.translation.width, from: 0.1)
                            }
                            turner.drag(g.translation.width)
                        }
                        .onEnded { g in
                            turner.drop(g.velocity.width, go: true)
                            turning = false
                        }
                )
        }
    }

    /// While a line is being written this sits right on top of the keyboard, and the page ends above it.
    private var foot: some View {
        VStack(spacing: 10) {
            Toast(book: book)
            if book.scribbling != nil {
                Bar { Button { book.stop() } label: { BarLabel("Done", "checkmark", strong: true) }.buttonStyle(Dim()) }
                    .frame(maxWidth: 120).frame(maxWidth: .infinity, alignment: .trailing)
            } else if book.editing != nil {
                Bar { Typing(book: book, whole: book.tab == .today) }
            } else {
                if let l = book.pickedLine, book.tab != .scrap, book.search == nil { Bar { Picked(book: book, line: l, whole: book.tab == .today) } }
                if let s = book.pickedScrap, book.tab == .scrap { Bar { PickedScrap(book: book, scrap: s) } }
                nav
            }
        }
        .modifier(Foot(book: book))
    }

    private var nav: some View {
        HStack {
            HStack(spacing: 0) {
                tab("Today", "list.bullet", .today)
                tab("Week", "calendar", .week)
                tab("Scrap", "scribble", .scrap)
            }
            .padding(4)
            .background(.regularMaterial, in: .capsule)
            Spacer()
            Button {
                book.stop()
                book.adding = true
            } label: {
                Image(systemName: "plus")
                    .font(.title2.weight(.semibold))
                    .frame(width: 62, height: 62)
                    .background(Color.act, in: .circle)
                    .foregroundStyle(Color.onAct)
            }
            .accessibilityLabel("Add a line")
        }
        .shadow(color: .black.opacity(0.12), radius: 9, y: 4)
    }

    private func tab(_ name: String, _ icon: String, _ t: Book.Tab) -> some View {
        Button {
            if t == .week { book.thisWeek() } else if t == .scrap { book.tab = t } else if book.tab != .today || book.month != nil || book.date != book.today { book.show(book.today) }
        } label: {
            VStack(spacing: 2) {
                Image(systemName: icon).font(.system(size: 20, weight: .medium)).frame(height: 24)
                Text(name).font(.footnote)
            }
            .frame(width: 80, height: 54)
            .foregroundStyle(book.tab == t ? Color.act : Color.ink)
            .background(book.tab == t ? Color.paper : .clear, in: .capsule)
            .contentShape(.capsule)
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(book.tab == t ? .isSelected : [])
    }
}

/// What page this is.
struct Title: View {
    let book: Book, leaf: Leaf?

    var body: some View {
        HStack(spacing: 0) {
            VStack(alignment: .leading, spacing: 1) {
                Text(small).font(.subheadline).foregroundStyle(Color.soft).monospacedDigit()
                Text(big).font(.title.bold()).lineLimit(1).minimumScaleFactor(0.6).accessibilityAddTraits(.isHeader)
            }
            Spacer(minLength: 8)
            Color.clear.frame(width: leaf == nil ? 82 : 162, height: 44) // Tools are over this
        }
        .dynamicTypeSize(...DynamicTypeSize.xxxLarge) // the page itself takes any size
        .padding(.leading, 18).padding(.trailing, 8).padding(.top, 8).padding(.bottom, 6)
    }

    private var small: String {
        switch leaf {
        case nil: return "Stays where you put it"
        case .month(let d): return Dates.date(d).formatted(.dateTime.year())
        case .week(let d):
            switch monday(d) {
            case monday(book.today): return "This week"
            case monday(Dates.add(-7, to: book.today)): return "Last week"
            case monday(Dates.add(7, to: book.today)): return "Next week"
            default: return Dates.date(d).formatted(.dateTime.year())
            }
        case .day(let d):
            if d == book.today {
                let left = book.date == d ? book.day.left : book.peek(d).left
                return left > 0 ? "Today, \(left) left" : "Today"
            }
            if d == Dates.add(-1, to: book.today) { return "Yesterday" }
            if d == Dates.add(1, to: book.today) { return "Tomorrow" }
            return Dates.date(d).formatted(.dateTime.month(.wide).year())
        }
    }

    private var big: String {
        switch leaf {
        case nil: return "Scrap"
        case .month(let d): return Dates.date(d).formatted(.dateTime.month(.wide))
        case .week(let d):
            let f = Date.FormatStyle.dateTime.month(.abbreviated).day(), a = monday(d)
            return "\(Dates.date(a).formatted(f)) to \(Dates.date(Dates.add(6, to: a)).formatted(f))"
        case .day(let d): return Dates.date(d).formatted(.dateTime.weekday(.wide).day())
        }
    }

    private func monday(_ d: String) -> String {
        Dates.add(-((Calendar(identifier: .gregorian).component(.weekday, from: Dates.date(d)) + 5) % 7), to: d)
    }
}

/// The buttons beside the title. They stay where they are while a page turns under them.
struct Tools: View {
    let book: Book, turner: Turner, high: CGFloat

    @State private var explaining = false
    @State private var choosing = false
    @State private var repeating = false
    @State private var wearing = false

    var body: some View {
        HStack(spacing: 0) {
            Spacer(minLength: 0)
            if book.tab != .scrap {
                button("The \(kind) before", "chevron.left") { turner.turn(-1) }
                button("The \(kind) after", "chevron.right") { turner.turn(1) }
            }
            button("Undo", "arrow.uturn.backward") { withAnimation(.snappy) { book.undo() } }.disabled(!book.canUndo)
            Menu {
                Button("How it works", systemImage: "questionmark.circle") { explaining = true }
                Button("Find a line", systemImage: "magnifyingglass") { book.search = .init(words: "") }
                Button("The month", systemImage: "square.grid.3x3") { book.tab = .today; if book.month == nil { turner.month() } }
                Button("Go to a day", systemImage: "calendar") { choosing = true }
                Button("Read a page", systemImage: "camera") { book.read() }
                Button("What repeats", systemImage: "repeat") { repeating = true }
                Button("App icon", systemImage: "app") { wearing = true }
                if book.isShared == false {
                    Section { Text("Only on this iPhone. Turn on iCloud Drive in Settings to keep a copy there.") }
                }
            } label: {
                Image(systemName: "ellipsis").font(.title3).frame(width: 42, height: 44).contentShape(.rect)
            }
            .accessibilityLabel("More")
        }
        .dynamicTypeSize(...DynamicTypeSize.xxxLarge)
        .frame(height: max(44, high - 14))
        .padding(.trailing, 8).padding(.top, 8).padding(.bottom, 6)
        .sheet(isPresented: $explaining) { Guide() }
        .sheet(isPresented: $repeating) { Repeats(book: book) }
        .sheet(isPresented: $wearing) { PickIcon() }
        .sheet(isPresented: $choosing) { PickDay(date: book.date) { book.show($0) } }
    }

    private var kind: String { book.tab == .week ? "week" : book.month != nil ? "month" : "day" }

    private func button(_ name: String, _ icon: String, _ act: @escaping () -> Void) -> some View {
        Button(action: act) { Image(systemName: icon).font(.title3).frame(width: 40, height: 44).contentShape(.rect) }
            .accessibilityLabel(name)
    }
}

/// What was just done, with a button that takes it back when it can be.
struct Toast: View {
    let book: Book

    var body: some View {
        if let m = book.message {
            HStack(spacing: 0) {
                Text(m).padding(.leading, 18).padding(.trailing, book.takesBack ? 0 : 18)
                if book.takesBack {
                    Button { withAnimation(.snappy) { book.undo() } } label: {
                        Text("Undo").bold().fixedSize().padding(.horizontal, 18).frame(minHeight: 44).contentShape(.rect)
                    }
                    .buttonStyle(Dim())
                    .accessibilityIdentifier("take back")
                }
            }
            .font(.subheadline)
            .frame(minHeight: 40)
            .background(Color.ink, in: .capsule)
            .foregroundStyle(Color.paper)
            .transition(.opacity)
        }
    }
}

struct Foot: ViewModifier {
    let book: Book

    func body(content: Content) -> some View {
        content
            .dynamicTypeSize(...DynamicTypeSize.xLarge) // five or six buttons have to fit beside each other
            .padding(.horizontal, 12)
            .padding(.bottom, 6)
            .animation(.snappy(duration: 0.2), value: book.message)
    }
}

/// The calendar for a line that goes to another day. It comes up over whatever is in front.
struct Sending: ViewModifier {
    let book: Book, here: Bool

    func body(content: Content) -> some View {
        content.sheet(item: Binding(get: { here ? book.sending : nil }, set: { if here { book.sending = $0 } })) { l in
            PickDay(date: l.ref.date) { book.move(l, to: $0) }
        }
    }
}

/// The row of buttons over the tabs or the keyboard.
struct Bar<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        HStack(spacing: 0) { content }
            .padding(4)
            .background(.regularMaterial, in: .rect(cornerRadius: 18))
            .shadow(color: .black.opacity(0.12), radius: 9, y: 4)
    }
}

struct BarLabel: View {
    let name: String, icon: String
    var strong = false

    init(_ name: String, _ icon: String, strong: Bool = false) { (self.name, self.icon, self.strong) = (name, icon, strong) }

    var body: some View {
        VStack(spacing: 2) {
            Image(systemName: icon).font(.system(size: 18, weight: .medium)).frame(height: 22)
            Text(name).font(.footnote.weight(strong ? .bold : .regular)).lineLimit(1).minimumScaleFactor(0.8)
        }
        .frame(maxWidth: .infinity, minHeight: 52)
        .foregroundStyle(strong ? Color.onAct : Color.ink)
        .background(strong ? Color.act : .clear, in: .rect(cornerRadius: 14))
        .contentShape(.rect)
    }
}

/// What can be done to the line that's picked.
struct Picked: View {
    let book: Book, line: Line
    /// It's on its own page, and not in the week or in what Find shows.
    var whole = true

    var body: some View {
        if book.asking == line.ref {
            Group {
                Button { withAnimation(.snappy) { book.cross(line) } } label: { BarLabel("Cross out", "strikethrough") }
                Button { withAnimation(.snappy) { book.shelve(line) } } label: { BarLabel("Shelve", "archivebox") }
                Button { withAnimation(.snappy) { book.first(line) } } label: { BarLabel("Do it", "arrow.up", strong: true) }
            }
            .buttonStyle(Dim())
        } else {
            buttons
        }
    }

    private var buttons: some View {
        Group {
            if whole {
                Button { book.nest(-1) } label: { BarLabel("Out", "arrow.left.to.line") }.disabled(!book.canUnnest)
                Button { book.nest(1) } label: { BarLabel("Under", "arrow.right.to.line") }.disabled(!book.canNest)
                Button { book.addUnder() } label: { BarLabel("Add", "arrow.turn.down.right") }.disabled(line.mark == .plain)
            } else {
                Button { book.show(line) } label: { BarLabel("Open", "doc.text") }
            }
            Menu { DayMenu(book: book, line: line) } label: { BarLabel("Move", "calendar") }.menuOrder(.fixed).disabled(!line.goes)
            ShareLink(item: book.markdown(line)) { BarLabel("Send", "square.and.arrow.up") }
            Button { book.edit(line) } label: { BarLabel("Edit", "pencil", strong: true) }.disabled(line.mark == .plain)
        }
        .buttonStyle(Dim())
    }
}

struct DayMenu: View {
    let book: Book, line: Line

    var body: some View {
        ForEach(0..<8) { n in
            let d = Dates.add(n, to: book.today)
            if d != line.ref.date {
                Button(n == 0 ? "Today" : n == 1 ? "Tomorrow" : Dates.date(d).formatted(.dateTime.weekday(.wide).day())) {
                    book.move(line, to: d)
                }
            }
        }
        Button("Another day", systemImage: "calendar") { book.sending = line }
    }
}

/// The same place while a line is being written.
struct Typing: View {
    let book: Book
    var whole = true

    var body: some View {
        Group {
            if whole {
                Button { book.nest(-1) } label: { BarLabel("Out", "arrow.left.to.line") }.disabled(!book.canUnnest)
                Button { book.nest(1) } label: { BarLabel("Under", "arrow.right.to.line") }.disabled(!book.canNest)
                Button { book.next() } label: { BarLabel("Next", "return") }
            }
            Button { book.stop() } label: { BarLabel("Done", "checkmark", strong: true) }
        }
        .buttonStyle(Dim())
    }
}

struct Dim: ButtonStyle {
    @Environment(\.isEnabled) private var on

    func makeBody(configuration: Configuration) -> some View {
        configuration.label.opacity(!on ? 0.3 : configuration.isPressed ? 0.5 : 1)
    }
}
