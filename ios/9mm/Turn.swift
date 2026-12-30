import SwiftUI

/// A page that can be turned to.
enum Leaf: Hashable {
    case day(String), week(String), month(String)

    func next(_ by: Int) -> Leaf {
        switch self {
        case .day(let d): .day(Dates.add(by, to: d))
        case .week(let d): .week(Dates.add(7 * by, to: d))
        case .month(let d): .month(Dates.month(by, from: d))
        }
    }
}

/// Turns the pages, and pulls back to the month. While something moves it's a picture of a page that moves; the real page
/// changes once, underneath, when it's over.
@MainActor
@Observable
final class Turner {
    struct Flip {
        let id = UUID(), by: Int
        let top: UIImage, under: UIImage
        let to: Leaf
        /// Where the paper is lifted: 0 at the top of the page, 1 at the bottom.
        let from: CGFloat
    }
    struct Pull {
        let id = UUID()
        let day: UIImage, month: UIImage
        let date: String, cell: CGRect
    }
    private(set) var flip: Flip?
    private(set) var turned: CGFloat = 0
    private(set) var pull: Pull?
    /// 0 is the day, 1 the month.
    private(set) var far: CGFloat = 0

    struct Room: Equatable {
        var size = CGSize.zero, top: CGFloat = 0, foot: CGFloat = 0, head: CGFloat = 0
        var scheme = ColorScheme.light, type = DynamicTypeSize.large, scale: CGFloat = 3, calm = false
    }
    @ObservationIgnored var room = Room() { didSet { if room != oldValue { kept = [:]; warm() } } }
    @ObservationIgnored weak var scroll: UIScrollView?
    @ObservationIgnored private let book: Book
    /// Pictures that were taken before, and what the page said then.
    @ObservationIgnored private var kept: [Leaf: (said: Int, picture: UIImage)] = [:]
    @ObservationIgnored private var warming: Task<Void, Never>?
    @ObservationIgnored private var landing: (() -> Void)?
    @ObservationIgnored private var quiet = 0
    @ObservationIgnored private let thud = UIImpactFeedbackGenerator(style: .soft)

    init(_ book: Book) { self.book = book }

    /// Two fingers are on the screen, so neither of them is turning a page.
    @ObservationIgnored var two = false {
        didSet {
            guard two, flip != nil else { return }
            if quiet == 0 { hurry() } else { (landing, flip, quiet) = (nil, nil, 0) }
        }
    }

    var idle: Bool { flip == nil && pull == nil }

    // MARK: Pictures

    private var offset: CGFloat { scroll.map { max(0, $0.contentOffset.y + $0.adjustedContentInset.top) } ?? 0 }

    func picture(_ leaf: Leaf, down: CGFloat = 0) -> UIImage? {
        let said = down == 0 ? says(leaf) : 0
        if down == 0, let k = kept[leaf], k.said == said { return k.picture }
        guard room.size.width > 0 else { return nil }
        let r = ImageRenderer(content: Still(book: book, leaf: leaf, room: room, down: down)
            .environment(\.colorScheme, room.scheme)
            .environment(\.dynamicTypeSize, room.type))
        (r.scale, r.isOpaque) = (room.scale, true)
        let p = r.uiImage
        if down == 0, let p { kept[leaf] = (said, p) }
        return p
    }

    private func says(_ leaf: Leaf) -> Int {
        var h = Hasher()
        h.combine(book.today)
        h.combine(book.fresh)
        switch leaf {
        case .day(let d):
            let day = book.peek(d)
            h.combine(day.left)
            for l in book.shown(day.lines) { h.combine(l); h.combine(book.isFolded(l)) }
        case .week(let d): h.combine(book.peekWeek(d))
        case .month(let d): h.combine(book.peekMonth(d))
        }
        return h.finalize()
    }

    /// The three pictures that are likely to be needed are taken when it's quiet, so a turn starts at once.
    func warm() {
        warming?.cancel()
        warming = Task {
            try? await Task.sleep(for: .milliseconds(300))
            for by in [1, 0, -1] {
                guard !Task.isCancelled, book.tab == .today, book.month == nil, book.editing == nil, !book.adding, !book.sweep.busy, idle,
                      scroll?.isDragging != true, scroll?.isDecelerating != true else { return }
                let near = [-1, 0, 1].map { book.leaf.next($0) }
                kept = kept.filter { near.contains($0.key) }
                _ = picture(book.leaf.next(by))
                try? await Task.sleep(for: .milliseconds(60))
            }
        }
    }

    func cool() {
        warming?.cancel()
        kept = [:]
    }

    // MARK: Turning

    /// The page after (1) or before (-1), all the way.
    func turn(_ by: Int) {
        hurry()
        if room.calm || !lift(by, from: 0.8) { return withAnimation(.easeInOut(duration: 0.2)) { book.go(book.leaf.next(by)) } }
        settle(true, .timingCurve(0.4, 0.1, 0.2, 1, duration: 0.62))
    }

    private func lift(_ by: Int, from: CGFloat) -> Bool {
        let down = offset
        book.stop()
        let now = book.leaf, to = now.next(by)
        guard let a = picture(now, down: down), let b = picture(to) else { return false }
        turned = 0
        flip = by > 0 ? Flip(by: by, top: a, under: b, to: to, from: from) : Flip(by: by, top: b, under: a, to: to, from: from)
        return true
    }

    /// A finger has the page, this far to the right or left of where it took it.
    func drag(_ x: CGFloat, from: CGFloat? = nil) {
        if let from {
            guard !two, pull == nil else { return }
            hurry()
            quiet = x < 0 ? 1 : -1
            if !room.calm { _ = lift(quiet, from: from) }
            thud.prepare()
            return
        }
        guard let flip else { return }
        turned = min(1, max(0, -x * CGFloat(flip.by) * 0.68 / max(room.size.width, 1)))
    }

    func drop(_ speed: CGFloat, go: Bool) {
        let by = CGFloat(quiet)
        defer { quiet = 0 }
        guard flip != nil else {
            if room.calm, go, speed * by < -100 { turn(quiet) }
            return
        }
        let on = go && (speed * by < -350 || turned > 0.2 && speed * by < 200)
        settle(on, .spring(duration: on ? 0.5 : 0.35, bounce: 0))
    }

    private func settle(_ on: Bool, _ how: Animation) {
        guard let f = flip else { return }
        let now = book.leaf
        landing = { [book] in if on, book.leaf == now { book.go(f.to) } } // unless something else was opened meanwhile
        withAnimation(how, completionCriteria: .logicallyComplete) { turned = on ? 1 : 0 } completion: { [self] in
            guard flip?.id == f.id else { return }
            if on { thud.impactOccurred(intensity: 0.5) }
            land()
            Task { // the real page has to be there first
                try? await Task.sleep(for: .milliseconds(60))
                if flip?.id == f.id { withAnimation(.easeOut(duration: 0.12)) { flip = nil } }
            }
        }
    }

    private func land() {
        let l = landing
        landing = nil
        l?()
    }

    /// Whatever is still moving is there now.
    func hurry() {
        land()
        (flip, pull) = (nil, nil)
    }

    // MARK: The month

    func month() {
        if let m = book.month {
            return open(m.prefix(7) == book.date.prefix(7) ? book.date : m.prefix(7) == book.today.prefix(7) ? book.today : m.prefix(8) + "01")
        }
        hurry()
        guard !room.calm, pull(back: true) else { return withAnimation(.easeInOut(duration: 0.2)) { book.go(.month(book.date)) } }
        release(true)
    }

    /// Into a day of the month that's showing.
    func open(_ date: String) {
        hurry()
        guard !room.calm, pull(back: false, to: date) else { return withAnimation(.easeInOut(duration: 0.2)) { book.go(.day(date)) } }
        release(false)
    }

    @discardableResult
    func pull(back: Bool, to: String? = nil) -> Bool {
        let down = back ? offset : 0
        if back { book.stop() }
        let date = to ?? book.date
        guard idle, !room.calm || to == nil, let day = picture(.day(date), down: down), let month = picture(.month(date)) else { return false }
        far = back ? 0 : 1
        pull = Pull(day: day, month: month, date: date, cell: MonthShape(date, room).cell(date))
        return true
    }

    func pulled(_ to: CGFloat) { if pull != nil { far = min(1, max(0, to)) } }

    /// Goes to the month or to the day; nil is whichever is nearer.
    func release(_ month: Bool?) {
        guard let p = pull else { return }
        let month = month ?? (far > 0.4)
        let now = book.leaf
        landing = { [book] in
            guard book.leaf == now else { return }
            if month != (book.month != nil) || !month && book.date != p.date { book.go(month ? .month(p.date) : .day(p.date)) }
        }
        withAnimation(room.calm ? .easeInOut(duration: 0.2) : .spring(duration: 0.5, bounce: 0), completionCriteria: .logicallyComplete) { far = month ? 1 : 0 } completion: { [self] in
            guard pull?.id == p.id else { return }
            land()
            Task {
                try? await Task.sleep(for: .milliseconds(60))
                if pull?.id == p.id { withAnimation(.easeOut(duration: 0.12)) { pull = nil } }
            }
        }
    }
}

/// What moves, over the real page and under the buttons.
struct Turning: View {
    let turner: Turner

    var body: some View {
        ZStack(alignment: .topLeading) {
            if let f = turner.flip {
                ZStack(alignment: .topLeading) {
                    Image(uiImage: f.under)
                    Fold(page: f.top, size: turner.room.size, over: f.by > 0 ? turner.turned : 1 - turner.turned, from: f.from)
                }
                .transition(.asymmetric(insertion: .identity, removal: .opacity))
            }
            if let p = turner.pull {
                Pulling(pull: p, size: turner.room.size, far: turner.far)
                    .transition(.asymmetric(insertion: .identity, removal: .opacity))
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .clipped()
        .ignoresSafeArea()
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }
}

/// Everything on one side of a line across the page.
private struct Side: Shape {
    let a: CGPoint, b: CGPoint, right: Bool

    func path(in r: CGRect) -> Path {
        let x = right ? r.width * 4 : -r.width * 4
        return Path { p in p.addLines([a, CGPoint(x: x, y: a.y), CGPoint(x: x, y: b.y), b]); p.closeSubpath() }
    }
}

/// A page of paper on its way over: 0 lies flat, 1 is gone to the left. What's past the fold is the page seen from behind.
struct Fold: View, Animatable {
    let page: UIImage, size: CGSize
    var over: CGFloat
    let from: CGFloat

    var animatableData: CGFloat {
        get { over }
        set { over = newValue }
    }

    var body: some View {
        let w = size.width, h = size.height, at = w - over * (w + 80)
        // the corner that's held goes first
        let lean = tan((from - 0.5) * 0.5 * sin(.pi * min(1, max(0, over)))) * h / 2
        let a = CGPoint(x: at + lean, y: 0), b = CGPoint(x: at - lean, y: h)
        let long = hypot(b.x - a.x, b.y - a.y), d = CGPoint(x: (b.x - a.x) / max(long, 1), y: (b.y - a.y) / max(long, 1))
        ZStack(alignment: .topLeading) {
            if over < 0.001 {
                Image(uiImage: page)
            } else {
                // what the page keeps in the dark
                shade([.black.opacity(0.28), .black.opacity(0.08), .clear], from: CGPoint(x: at, y: h / 2), d, by: 70).clipShape(Side(a: a, b: b, right: true))
                Image(uiImage: page).clipShape(Side(a: a, b: b, right: false))
                ZStack(alignment: .topLeading) {
                    Image(uiImage: page)
                    Color.back.opacity(0.9)
                    shade([.black.opacity(0.3), .black.opacity(0.06), .white.opacity(0.1), .black.opacity(0.03), .black.opacity(0.1)],
                          from: CGPoint(x: at, y: h / 2), d, by: 120)
                }
                .clipShape(Side(a: a, b: b, right: true))
                .transformEffect(mirror(a, d))
                .shadow(color: .black.opacity(0.22), radius: 14, x: -4)
            }
        }
        .frame(width: w, height: h, alignment: .topLeading)
    }

    private func shade(_ colors: [Color], from p: CGPoint, _ d: CGPoint, by: CGFloat) -> some View {
        let w = max(size.width, 1), h = max(size.height, 1), n = CGPoint(x: d.y, y: -d.x) // straight away from the fold
        return LinearGradient(colors: colors, startPoint: UnitPoint(x: p.x / w, y: p.y / h), endPoint: UnitPoint(x: (p.x + n.x * by) / w, y: (p.y + n.y * by) / h))
            .frame(width: w, height: h)
    }

    /// Turns the page over along the fold.
    private func mirror(_ a: CGPoint, _ d: CGPoint) -> CGAffineTransform {
        let xx = 2 * d.x * d.x - 1, xy = 2 * d.x * d.y, yy = 2 * d.y * d.y - 1
        return CGAffineTransform(a: xx, b: xy, c: xy, d: yy, tx: a.x - xx * a.x - xy * a.y, ty: a.y - xy * a.x - yy * a.y)
    }
}

/// Between a day and its place in the month.
struct Pulling: View, Animatable {
    let pull: Turner.Pull, size: CGSize
    var far: CGFloat

    var animatableData: CGFloat {
        get { far }
        set { far = newValue }
    }

    var body: some View {
        let c = pull.cell, near = size.width / max(c.width, 1)
        let k = pow(near, 1 - far) // even steps to the eye
        let mid = CGPoint(x: size.width / 2 + (c.midX - size.width / 2) * far, y: size.height / 2 + (c.midY - size.height / 2) * far)
        let high = size.height + (c.height * near - size.height) * far
        ZStack(alignment: .topLeading) {
            Color.paper
            Image(uiImage: pull.month)
                .scaleEffect(k, anchor: .topLeading)
                .offset(x: mid.x - c.midX * k, y: mid.y - c.midY * k)
                .opacity(min(1, max(0, far * 2.2 - 0.1)))
            Image(uiImage: pull.day)
                .frame(width: size.width, height: max(high, 1), alignment: .top)
                .clipShape(.rect(cornerRadius: 40 * min(1, far * 4)))
                .overlay { RoundedRectangle(cornerRadius: 40 * min(1, far * 4)).strokeBorder(Color.soft.opacity(0.35 * Double(min(1, far * 5))), lineWidth: 2) }
                .shadow(color: .black.opacity(0.2 * Double(min(1, far * 5))), radius: 12)
                .scaleEffect(k / near)
                .position(mid)
                .opacity(1 - min(1, max(0, far * 2.4 - 1.4)))
        }
        .frame(width: size.width, height: size.height, alignment: .topLeading)
        .clipped()
    }
}

/// A page the way it looks when nobody touches it.
struct Still: View {
    let book: Book, leaf: Leaf, room: Turner.Room, down: CGFloat

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Title(book: book, leaf: leaf)
            VStack(alignment: .leading, spacing: 0) {
                switch leaf {
                case .day(let d): DayLines(book: book, day: book.peek(d))
                case .week(let d): ForEach(book.peekWeek(d), id: \.date) { WeekDay(book: book, day: $0) }
                case .month(let d): MonthGrid(book: book, shape: MonthShape(d, room), days: book.peekMonth(d))
                }
            }
            .offset(y: -down)
            .frame(width: room.size.width, height: max(0, room.size.height - room.top - room.head), alignment: .topLeading)
            .clipped()
        }
        .padding(.top, room.top)
        .frame(width: room.size.width, height: room.size.height, alignment: .topLeading)
        .background(Color.paper)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
    }
}
