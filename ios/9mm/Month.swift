import SwiftUI

/// Where the days of a month are on the screen. The zoom needs to know before the month is there.
struct MonthShape: Equatable {
    let first: String, count: Int, lead: Int
    let size: CGSize, top: CGFloat
    static let names: CGFloat = 26, side: CGFloat = 10

    /// size is one day's; top is where the grid starts under the title.
    init(_ date: String, _ room: Turner.Room) {
        first = date.prefix(8) + "01"
        let c = Calendar(identifier: .gregorian), d = Dates.date(first)
        count = c.range(of: .day, in: .month, for: d)?.count ?? 31
        lead = (c.component(.weekday, from: d) + 5) % 7 // Monday first, like the week
        top = room.top + room.head
        let rows = CGFloat((lead + count + 6) / 7), wide = (room.size.width - 2 * Self.side) / 7
        size = CGSize(width: wide, height: max(44, min(wide * 1.9, (room.size.height - top - Self.names - room.foot - 8) / max(rows, 1))))
    }

    /// Inside the grid, under the names of the days.
    func place(_ n: Int) -> CGPoint {
        let i = lead + n
        return CGPoint(x: Self.side + CGFloat(i % 7) * size.width, y: Self.names + CGFloat(i / 7) * size.height)
    }

    /// On the whole screen.
    func cell(_ date: String) -> CGRect {
        let p = place((Int(date.suffix(2)) ?? 1) - 1)
        return CGRect(x: p.x, y: p.y + top, width: size.width, height: size.height)
    }

    /// The day at a place in the grid.
    func day(at p: CGPoint) -> String? {
        let x = Int((p.x - Self.side) / size.width), y = Int((p.y - Self.names) / size.height), n = y * 7 + x - lead
        guard p.y > Self.names, (0..<7).contains(x), (0..<count).contains(n) else { return nil }
        return Dates.add(n, to: first)
    }
}

/// The month: every page, very small.
struct Month: View {
    let book: Book, turner: Turner, date: String
    @State private var turning = false
    @State private var opening = false
    @GestureState private var two = false // goes back by itself, also when something else ends the pinch

    var body: some View {
        let shape = MonthShape(date, turner.room)
        MonthGrid(book: book, shape: shape, days: book.monthDays) { turner.open($0) }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            .contentShape(.rect)
            .highPriorityGesture(
                DragGesture(minimumDistance: 14)
                    .onChanged { g in
                        guard !opening else { return }
                        if !turning, !turner.two, turner.pull == nil, abs(g.translation.width) > abs(g.translation.height) {
                            turning = true
                            turner.drag(g.translation.width, from: g.startLocation.y / max(turner.room.size.height, 1))
                        }
                        if turning { turner.drag(g.translation.width) }
                    }
                    .onEnded { g in
                        if turning { turner.drop(g.velocity.width, go: true) }
                        turning = false
                    }
            )
            .simultaneousGesture(
                MagnifyGesture()
                    .updating($two) { _, on, _ in on = true }
                    .onChanged { g in
                        turner.two = true
                        turning = false
                        if !opening, g.magnification > 1.02, let d = shape.day(at: g.startLocation) { opening = turner.pull(back: false, to: d) }
                        if opening { turner.pulled(1 - (g.magnification - 1) / 1.4) }
                    }
                    .onEnded { g in
                        if opening { turner.release(g.velocity > 0.8 ? false : g.velocity < -0.8 ? true : nil) }
                        opening = false
                    }
            )
            .onChange(of: two) { _, on in
                turner.two = on
                if !on, opening { // it was cut off
                    turner.release(true)
                    opening = false
                }
            }
            .onDisappear { turner.two = false }
    }
}

struct MonthGrid: View {
    let book: Book, shape: MonthShape, days: [Day]
    var open: (String) -> Void = { _ in }

    var body: some View {
        ZStack(alignment: .topLeading) {
            ForEach(0..<7, id: \.self) { n in
                Text(Dates.date(Dates.add(n, to: "2027-01-04")).formatted(.dateTime.weekday(.narrow)))
                    .font(.footnote.bold()).foregroundStyle(Color.soft)
                    .frame(width: shape.size.width, height: MonthShape.names)
                    .offset(x: MonthShape.side + CGFloat(n) * shape.size.width)
                    .accessibilityHidden(true)
            }
            ForEach(Array(days.enumerated()), id: \.element.date) { n, d in
                let p = shape.place(n)
                Button { open(d.date) } label: { cell(d) }
                    .buttonStyle(Dim())
                    .accessibilityLabel(say(d))
                    .offset(x: p.x, y: p.y)
            }
        }
        .dynamicTypeSize(...DynamicTypeSize.xLarge)
    }

    private func cell(_ d: Day) -> some View {
        let now = d.date == book.today
        return VStack(spacing: 3) {
            Text("\(Int(d.date.suffix(2)) ?? 0)")
                .font(.subheadline.weight(now ? .bold : .medium)).monospacedDigit()
                .foregroundStyle(now ? Color.onAct : d.lines.isEmpty ? Color.soft : Color.ink)
                .frame(width: 27, height: 27)
                .background(now ? Color.act : .clear, in: .circle)
            Canvas { c, size in Self.draw(d.lines, c, size) }.accessibilityHidden(true)
        }
        .padding(.top, 4).padding(.horizontal, 5).padding(.bottom, 4)
        .frame(width: shape.size.width, height: shape.size.height, alignment: .top)
        .overlay(alignment: .top) { Rectangle().fill(Color.rule).frame(height: 0.5) }
        .contentShape(.rect)
    }

    /// Each line as its mark and a stroke as long as its words.
    private static func draw(_ lines: [Line], _ c: GraphicsContext, _ size: CGSize) {
        let step: CGFloat = 7, room = Int(size.height / step)
        for (n, l) in lines.prefix(room).enumerated() {
            let y = CGFloat(n) * step + 3, x = CGFloat(min(l.depth, 3)) * 4 + 2.5
            let dot = CGRect(x: x - 1.8, y: y - 1.8, width: 3.6, height: 3.6)
            switch l.mark {
            case .task: c.fill(Path(ellipseIn: dot), with: .color(.ink))
            case .event: c.stroke(Path(ellipseIn: dot), with: .color(.act), lineWidth: 1.2)
            case .waiting: c.fill(Path(CGRect(x: x - 1.8, y: y - 0.6, width: 3.6, height: 1.2)), with: .color(.act))
            case .done: c.stroke(Cross().path(in: dot), with: .color(.soft), lineWidth: 1)
            case .note: c.fill(Path(CGRect(x: x - 1.8, y: y - 0.5, width: 3.6, height: 1)), with: .color(.soft))
            case .plain: break
            }
            let long = min(1, CGFloat(max(l.text.count, 4)) / 28) * (size.width - x - 5)
            let words = Path(roundedRect: CGRect(x: x + 5, y: y - 1, width: max(3, long), height: 2), cornerRadius: 1)
            c.fill(words, with: .color(.soft.opacity(l.mark == .done ? 0.28 : 0.6)))
        }
    }

    private func say(_ d: Day) -> String {
        let day = Dates.date(d.date).formatted(.dateTime.weekday(.wide).month(.wide).day())
        return d.left > 0 ? "\(day), \(d.left) left" : day
    }
}
