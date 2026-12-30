#if DEBUG
import SwiftUI

/// The Lock Screen's widget at its real size, for the pictures that the tests take.
struct GlanceSamples: View {
    private let samples = [
        Moment(from: .now, left: 3, line: "2:00 dentist"),
        Moment(from: .now, left: 12, line: "ask about a lighter grey for the hall, and two cans"),
        Moment(from: .now, left: 0, line: ""),
    ]

    var body: some View {
        VStack(spacing: 30) {
            ForEach(samples, id: \.self) { m in GlanceRow(moment: m).frame(width: 160, height: 72).border(.white.opacity(0.2)) }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color(red: 0.11, green: 0.15, blue: 0.2))
        .environment(\.colorScheme, .dark)
        .foregroundStyle(.white)
    }
}

/// What moves, held still at a few moments, for the pictures that the tests take.
struct MotionSamples: View {
    let book: Book
    @State private var turner: Turner
    @State private var took: String
    private let size = CGSize(width: 393, height: 852)

    init(book: Book) {
        self.book = book
        let t = Turner(book)
        t.room = .init(size: size, top: 59, foot: 110, head: 70, scheme: ProcessInfo.processInfo.arguments.contains("-dark") ? .dark : .light, scale: 2)
        _turner = State(initialValue: t)
        let from = Date.now
        _ = t.picture(.day(book.today))
        let then = Date.now
        _ = t.picture(.day(Dates.add(1, to: book.today)))
        let last = Date.now
        _ = t.picture(.day(book.today)) // from the ones that are kept
        _took = State(initialValue: "\(Int(then.timeIntervalSince(from) * 1000)), \(Int(last.timeIntervalSince(then) * 1000)) and \(Int(Date.now.timeIntervalSince(last) * 1000))")
    }

    var body: some View {
        let day = turner.picture(.day(book.today)) ?? UIImage(), next = turner.picture(.day(Dates.add(1, to: book.today))) ?? UIImage()
        let month = turner.picture(.month(book.today)) ?? UIImage(), cell = MonthShape(book.today, turner.room).cell(book.today)
        LazyVGrid(columns: Array(repeating: GridItem(spacing: 8), count: 3), spacing: 8) {
            ForEach([0.12, 0.4, 0.75], id: \.self) { p in
                small { ZStack(alignment: .topLeading) { Image(uiImage: next); Fold(page: day, size: size, over: p, from: 0.8) } }
            }
            ForEach([0.25, 0.5, 0.85], id: \.self) { p in
                small { Pulling(pull: .init(day: day, month: month, date: book.today, cell: cell), size: size, far: p) }
            }
            ForEach([0.2, 0.55, 1], id: \.self) { p in
                VStack(spacing: 24) {
                    HStack { Symbol(mark: .task, done: p, gone: 0); Symbol(mark: .task, done: 0, gone: p); Symbol(mark: .waiting, done: p, gone: 0) }.scaleEffect(2).frame(height: 40)
                    Inked(text: AttributedString("return the library books"), done: p, color: .ink)
                }
            }
        }
        .overlay(alignment: .bottom) { Text("pictures take \(took) ms").offset(y: 40) }
        .padding(8)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color.gray.opacity(0.4))
    }

    private func small(_ v: () -> some View) -> some View {
        let k = 0.3
        return v().frame(width: size.width, height: size.height, alignment: .topLeading).clipped()
            .scaleEffect(k, anchor: .topLeading).frame(width: size.width * k, height: size.height * k, alignment: .topLeading)
    }
}

/// A page in a hand of sorts, on lined paper, a little crooked, for the tests.
enum Sample {
    @MainActor
    static func page() -> UIImage {
        let rows: [(String, String, CGFloat)] = [
            ("", "Tuesday, Dec 29", 0), (".", "return the library books", 0), (".", "plan the kitchen", 0),
            (".", "measure the counter", 1), ("-", "the wall is not square", 2), ("o", "3:00 plumber", 1),
            ("x", "send Ana the draft", 0), (">", "call the bank", 0), (".", "buy lighter grey paint", 0),
        ]
        let size = CGSize(width: 1500, height: 2000), f = UIGraphicsImageRendererFormat()
        f.scale = 1
        return UIGraphicsImageRenderer(size: size, format: f).image { c in
            let g = c.cgContext
            UIColor(red: 0.95, green: 0.93, blue: 0.88, alpha: 1).setFill()
            c.fill(CGRect(origin: .zero, size: size))
            g.translateBy(x: 20, y: 0)
            g.rotate(by: 0.012)
            for n in 0..<18 {
                UIColor(red: 0.7, green: 0.8, blue: 0.9, alpha: 1).setFill()
                c.fill(CGRect(x: -50, y: 210 + CGFloat(n) * 150, width: 1700, height: 3))
            }
            let ink = UIColor(red: 0.1, green: 0.12, blue: 0.3, alpha: 1), font = UIFont(name: "BradleyHandITCTT-Bold", size: 88) ?? .italicSystemFont(ofSize: 80)
            ink.set()
            g.setLineWidth(9)
            g.setLineCap(.round)
            for (n, r) in rows.enumerated() {
                let x = 110 + r.2 * 110 + CGFloat(n % 3) * 6, y = 210 + CGFloat(n) * 150, m = y - 34
                switch r.0 {
                case ".": g.fillEllipse(in: CGRect(x: x, y: m - 12, width: 26, height: 24))
                case "o": g.strokeEllipse(in: CGRect(x: x - 6, y: m - 20, width: 40, height: 40))
                case "x":
                    g.strokeLineSegments(between: [CGPoint(x: x - 6, y: m - 20), CGPoint(x: x + 32, y: m + 18), CGPoint(x: x + 32, y: m - 22), CGPoint(x: x - 8, y: m + 20)])
                case ">": g.strokeLineSegments(between: [CGPoint(x: x, y: m - 20), CGPoint(x: x + 34, y: m), CGPoint(x: x + 34, y: m), CGPoint(x: x - 2, y: m + 20)])
                case "-": g.strokeLineSegments(between: [CGPoint(x: x - 4, y: m), CGPoint(x: x + 36, y: m - 2)])
                default: break
                }
                (r.1 as NSString).draw(at: CGPoint(x: x + (r.0.isEmpty ? 0 : 80), y: y - 100), withAttributes: [.font: font, .foregroundColor: ink])
            }
        }
    }
}
#endif
