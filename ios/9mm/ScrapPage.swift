import SwiftUI

/// The scrap sheet: words anywhere, and they stay where they're put.
struct ScrapPage: View {
    @Bindable var book: Book
    @ScaledMetric(relativeTo: .body) private var size = 16.0
    @State private var drag: (scrap: Scrap, by: CGSize)?
    @FocusState private var typing: Bool

    private var font: Font { .system(size: size, design: .monospaced) }
    private var cell: CGSize {
        let f = UIFont.monospacedSystemFont(ofSize: size, weight: .regular)
        return CGSize(width: ("0" as NSString).size(withAttributes: [.font: f]).width, height: (f.lineHeight * 1.12).rounded())
    }
    private let edge = CGSize(width: 14, height: 8)

    var body: some View {
        GeometryReader { room in
            ScrollViewReader { scroll in
                ScrollView([.horizontal, .vertical]) {
                    ZStack(alignment: .topLeading) {
                        Color.paper
                            .frame(width: max(room.size.width, width), height: max(room.size.height, height))
                            .contentShape(.rect)
                            .onTapGesture { tapped($0) }
                            .accessibilityLabel("The scrap sheet")
                            .accessibilityIdentifier("sheet")
                        if book.scraps.isEmpty, book.scribbling == nil {
                            Text("Tap anywhere and write. Drag the words to move them.")
                                .foregroundStyle(Color.soft)
                                .frame(width: max(room.size.width - 48, 0), alignment: .leading)
                                .offset(x: 24, y: 24)
                                .allowsHitTesting(false)
                        }
                        ForEach(book.scraps, id: \.self) { s in
                            if book.scribbling?.scrap != s { piece(s) }
                        }
                        if let at = book.scribbling { field(at) }
                    }
                }
                .scrollIndicators(.hidden)
                .onChange(of: book.scribbling) { _, now in
                    guard now != nil else { return }
                    Task {
                        try? await Task.sleep(for: .milliseconds(400)) // the keyboard is up by then
                        withAnimation { scroll.scrollTo("field") }
                    }
                }
            }
        }
    }

    private var width: CGFloat { (book.scraps.map { CGFloat($0.x + $0.wide) }.max() ?? 0) * cell.width + 80 }
    private var height: CGFloat { (book.scraps.map { CGFloat($0.y + $0.high) }.max() ?? 0) * cell.height + 160 }

    private func piece(_ s: Scrap) -> some View {
        let on = book.pickedScrap == s, by = drag?.scrap == s ? drag!.by : .zero
        return words(s.text)
            .background(on ? Color.pick : .clear, in: .rect(cornerRadius: 8))
            .overlay { if on { RoundedRectangle(cornerRadius: 8).strokeBorder(Color.act, lineWidth: 1.5) } }
            .contentShape(.rect)
            .onTapGesture { on ? book.scribble(on: s) : book.pick(s) }
            .highPriorityGesture(
                DragGesture(minimumDistance: 6)
                    .onChanged { drag = (s, $0.translation) }
                    .onEnded { g in
                        drag = nil
                        book.move(s, x: s.x + Int((g.translation.width / cell.width).rounded()), y: s.y + Int((g.translation.height / cell.height).rounded()))
                    }
            )
            .offset(x: place(s.x, s.y).x + by.width, y: place(s.x, s.y).y + by.height)
            .zIndex(by == .zero ? 0 : 1)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(s.text)
            .accessibilityAddTraits(.isButton)
            .accessibilityAction { book.pick(s) }
    }

    private func words(_ text: String) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            ForEach(Array(text.split(separator: "\n", omittingEmptySubsequences: false).enumerated()), id: \.offset) { _, row in
                Text(colored(String(row))).font(font).fixedSize().frame(height: cell.height)
            }
        }
        .padding(.horizontal, 6).padding(.vertical, 4)
    }

    private func field(_ at: Book.Scribble) -> some View {
        TextField("", text: $book.words, axis: .vertical)
            .font(font)
            .focused($typing)
            .frame(width: 280, alignment: .leading)
            .padding(.horizontal, 6).padding(.vertical, 4)
            .background(Color.pick, in: .rect(cornerRadius: 8))
            .id("field")
            .accessibilityLabel("The words")
            .accessibilityIdentifier("scrap")
            .offset(x: place(at.x, at.y).x, y: place(at.x, at.y).y)
            .zIndex(2)
            .task {
                for _ in 0..<4 {
                    typing = true
                    try? await Task.sleep(for: .milliseconds(80))
                }
            }
    }

    private func place(_ x: Int, _ y: Int) -> CGPoint {
        CGPoint(x: edge.width + CGFloat(x) * cell.width - 6, y: edge.height + CGFloat(y) * cell.height - 4)
    }

    private func tapped(_ p: CGPoint) {
        if book.scribbling != nil || book.pickedScrap != nil { return book.stop() }
        book.scribble(x: max(Int((p.x - edge.width) / cell.width), 0), y: max(Int((p.y - edge.height) / cell.height), 0))
    }
}

/// What can be done to the words that are picked.
struct PickedScrap: View {
    let book: Book, scrap: Scrap

    var body: some View {
        Group {
            Button { book.lift(scrap) } label: { BarLabel("To today", "arrow.up.doc") }
            Button { book.scribble(on: scrap) } label: { BarLabel("Change", "pencil") }
            Button { book.drop(scrap) } label: { BarLabel("Delete", "trash") }
            ShareLink(item: scrap.text) { BarLabel("Send", "square.and.arrow.up", strong: true) }
        }
        .buttonStyle(Dim())
    }
}
