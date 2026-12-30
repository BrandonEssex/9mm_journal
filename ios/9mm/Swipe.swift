import SwiftUI

/// The line that's under a finger, and how far it has gone. To the right finishes it, to the left sends it to tomorrow.
@MainActor
@Observable
final class Sweep {
    /// How far a finger goes to mean it.
    static let full: CGFloat = 92

    private(set) var ref: Ref?
    private(set) var x: CGFloat = 0
    /// Where each line is on the page.
    @ObservationIgnored var spots: [Ref: CGRect] = [:]
    @ObservationIgnored private var still = Date.distantPast
    @ObservationIgnored private let tick = UIImpactFeedbackGenerator(style: .light)
    @ObservationIgnored private var turns = 0

    /// Lifting the finger isn't a tap on what's under it.
    var busy: Bool { ref != nil || .now < still }

    func at(_ p: CGPoint) -> Ref? { spots.first { $0.value.minY <= p.y && p.y < $0.value.maxY }?.key }

    func begin(_ r: Ref) {
        turns += 1
        (ref, x) = (r, 0)
        tick.prepare()
    }

    func move(_ to: CGFloat) {
        if (abs(x) < Self.full) != (abs(to) < Self.full) { tick.impactOccurred(intensity: abs(to) < Self.full ? 0.5 : 1) }
        x = to
    }

    /// Finishes the stroke and then does it, or lets go.
    func end(_ speed: CGFloat, can: (Int) -> Bool, then act: @escaping (Int) -> Void) {
        let way = x > 0 ? 1 : -1, flung = abs(speed) > 600 && (speed > 0) == (x > 0) && abs(x) > 30
        let go = (abs(x) >= Self.full || flung) && can(way), mine = turns
        withAnimation(go ? .easeOut(duration: 0.12) : .snappy(duration: 0.3), completionCriteria: .logicallyComplete) {
            x = go ? CGFloat(way) * Self.full : 0
        } completion: { [self] in
            guard mine == turns else { return }
            still = .now + 0.1
            if go { withAnimation(.snappy(duration: 0.32)) { act(way); done() } } else { done() }
        }
    }

    private func done() { (ref, x) = (nil, 0) }
}

/// Where the lines are, for the one finger that's felt for all of them.
struct Spots: PreferenceKey {
    static let defaultValue: [Ref: CGRect] = [:]
    static func reduce(value: inout [Ref: CGRect], nextValue: () -> [Ref: CGRect]) { value.merge(nextValue()) { $1 } }
}

extension View {
    func spot(_ r: Ref) -> some View {
        background { GeometryReader { g in Color.clear.preference(key: Spots.self, value: [r: g.frame(in: .named("page"))]) } }
    }

    /// Feels for swipes on the lines in this stack, and for pages being turned and pinched.
    func felt(_ book: Book, _ turner: Turner) -> some View {
        let sweep = book.sweep
        return coordinateSpace(.named("page"))
            .onPreferenceChange(Spots.self) { s in MainActor.assumeIsolated { sweep.spots = s } }
            .background { Hand(book: book, turner: turner) }
    }
}

/// One finger moving sideways, and two fingers pinching. SwiftUI's own drag would hold up the scrolling.
struct Hand: UIViewRepresentable {
    let book: Book, turner: Turner

    func makeUIView(context: Context) -> Feel { Feel(book, turner) }
    func updateUIView(_ view: Feel, context: Context) {}

    final class Feel: UIView, UIGestureRecognizerDelegate {
        private let book: Book, turner: Turner
        private let pan = UIPanGestureRecognizer(), pinch = UIPinchGestureRecognizer()
        private weak var scroll: UIScrollView?
        private enum Doing { case nothing, line(Ref), page }
        private var doing = Doing.nothing

        init(_ book: Book, _ turner: Turner) {
            (self.book, self.turner) = (book, turner)
            super.init(frame: .zero)
            isUserInteractionEnabled = false
            pan.maximumNumberOfTouches = 1
            pan.addTarget(self, action: #selector(panned))
            pinch.addTarget(self, action: #selector(pinched))
            pan.delegate = self
            pinch.delegate = self
        }

        @available(*, unavailable) required init?(coder: NSCoder) { fatalError() }

        override func didMoveToWindow() {
            super.didMoveToWindow()
            guard window != nil else {
                scroll?.removeGestureRecognizer(pan)
                pinch.view?.removeGestureRecognizer(pinch)
                return scroll = nil
            }
            var up = superview
            while let v = up, !(v is UIScrollView) { up = v.superview }
            guard let s = up as? UIScrollView, s !== scroll else { return }
            scroll = s
            turner.scroll = s
            s.addGestureRecognizer(pan)
            (window?.rootViewController?.view ?? s).addGestureRecognizer(pinch) // a finger may be on the date or the buttons
            s.panGestureRecognizer.require(toFail: pan)
        }

        override func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
            guard let scroll else { return false }
            if g === pinch { return book.tab == .today && book.editing == nil && turner.idle }
            let v = pan.velocity(in: scroll), by = pan.translation(in: scroll), now = pan.location(in: self)
            guard abs(v.x) > abs(v.y) * 1.2, turner.pull == nil else { return false }
            let from = CGPoint(x: now.x - by.x, y: now.y - by.y), edge = from.x < 20 || from.x > bounds.width - 20
            if !edge || book.tab == .week, let r = book.sweep.at(from) {
                guard r != book.editing, !book.sweep.busy, turner.idle else { return false }
                doing = .line(r)
            } else if book.tab == .today {
                doing = .page
            } else {
                return false
            }
            return true
        }

        /// Two fingers move the page a little before they're a pinch.
        func gestureRecognizer(_ g: UIGestureRecognizer, shouldRecognizeSimultaneouslyWith other: UIGestureRecognizer) -> Bool {
            g === pinch && other !== pan
        }

        @objc private func panned() {
            let x = pan.translation(in: scroll).x, speed = pan.velocity(in: scroll).x
            switch (pan.state, doing) {
            case (.began, .line(let r)): book.sweep.begin(r)
            case (.changed, .line): book.sweep.move(x)
            case (.ended, .line(let r)), (.cancelled, .line(let r)), (.failed, .line(let r)):
                let l = book.line(r), book = book
                book.sweep.end(pan.state == .ended ? speed : 0, can: { way in pan.state == .ended && (l.map { way > 0 ? $0.ticks : $0.goes } ?? false) }) { way in
                    if let l { way > 0 ? book.done(l) : book.move(l, to: book.after(l)) }
                }
                doing = .nothing
            case (.began, .page): turner.drag(x == 0 ? speed : x, from: scroll.map { pan.location(in: $0.superview).y / max($0.bounds.height, 1) } ?? 0.5)
            case (.changed, .page): turner.drag(x)
            case (.ended, .page), (.cancelled, .page), (.failed, .page):
                turner.drop(pan.state == .ended ? speed : 0, go: pan.state == .ended)
                doing = .nothing
            default: break
            }
        }

        @objc private func pinched() {
            #if DEBUG
            if ProcessInfo.processInfo.arguments.contains("-felt") { book.say("\(pinch.state.rawValue) \(pinch.numberOfTouches) \(pinch.scale) \(turner.idle)", for: .seconds(20)) }
            #endif
            switch pinch.state {
            case .began, .changed:
                if turner.pull == nil, pinch.scale < 0.98 {
                    if let s = scroll { (s.panGestureRecognizer.isEnabled, s.panGestureRecognizer.isEnabled) = (false, true) } // it was moving with the fingers
                    turner.pull(back: true)
                }
                turner.pulled((0.98 - pinch.scale) / 0.55)
            case .ended: turner.release(pinch.velocity < -0.8 ? true : pinch.velocity > 0.8 ? false : nil)
            case .cancelled, .failed: turner.release(false)
            default: break
            }
        }
    }
}

// MARK: Ink

/// The two strokes of an x, one after the other.
struct Cross: Shape {
    var drawn: CGFloat = 1

    func path(in r: CGRect) -> Path {
        func at(_ x: CGFloat, _ y: CGFloat) -> CGPoint { CGPoint(x: r.minX + r.width * x, y: r.minY + r.height * y) }
        var one = Path(), two = Path()
        one.move(to: at(0.1, 0.12))
        one.addQuadCurve(to: at(0.9, 0.9), control: at(0.52, 0.42))
        two.move(to: at(0.92, 0.08))
        two.addQuadCurve(to: at(0.1, 0.94), control: at(0.46, 0.44))
        one = one.trimmedPath(from: 0, to: min(1, max(0, drawn * 2)))
        two = two.trimmedPath(from: 0, to: min(1, max(0, drawn * 2 - 1)))
        one.addPath(two)
        return one
    }
}

/// The > that says it's on another page now.
struct Onward: Shape {
    var drawn: CGFloat = 1

    func path(in r: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: r.minX + r.width * 0.24, y: r.minY + r.height * 0.06))
        p.addLine(to: CGPoint(x: r.minX + r.width * 0.86, y: r.midY))
        p.addLine(to: CGPoint(x: r.minX + r.width * 0.2, y: r.minY + r.height * 0.94))
        return p.trimmedPath(from: 0, to: min(1, max(0, drawn)))
    }
}

let pen = StrokeStyle(lineWidth: 2.3, lineCap: .round, lineJoin: .round)

/// A mark on its way to being another one.
struct Symbol: View, Animatable {
    let mark: Mark
    var done: CGFloat, gone: CGFloat

    var animatableData: AnimatablePair<CGFloat, CGFloat> {
        get { .init(done, gone) }
        set { (done, gone) = (newValue.first, newValue.second) }
    }

    var body: some View {
        let left = 1 - min(1, max(done, gone, 0))
        ZStack {
            MarkView(mark: mark == .done ? .task : mark).scaleEffect(max(left, 0.01)).opacity(left < 0.02 ? 0 : 1)
            Cross(drawn: done).stroke(mark == .done ? Color.soft : Color.ink, style: pen).frame(width: 13, height: 13).opacity(done > 0.01 ? 1 : 0)
            Onward(drawn: gone).stroke(Color.act, style: pen).frame(width: 12, height: 14).opacity(gone > 0.01 ? 1 : 0)
        }
    }
}

/// The words, with the line through them following the pen.
struct Inked: View, Animatable {
    let text: AttributedString
    var done: CGFloat
    let color: Color

    var animatableData: CGFloat {
        get { done }
        set { done = newValue }
    }

    var body: some View {
        if done <= 0 {
            Text(text).foregroundStyle(color).transition(.identity)
        } else if done >= 1 {
            struck.transition(.identity)
        } else {
            Text(text).foregroundStyle(color)
                .mask { Rectangle().scaleEffect(x: 1 - done, anchor: .trailing) }
                .overlay { struck.mask { Rectangle().scaleEffect(x: done, anchor: .leading) }.accessibilityHidden(true) }
                .transition(.identity)
        }
    }

    private var struck: some View { Text(text).strikethrough().foregroundStyle(Color.soft) }
}
