import AVFoundation
import PhotosUI
import SwiftUI
import Vision
import VisionKit

/// A page written by hand, as lines. The iPhone reads the photo itself, and nothing goes in the journal before it's been
/// looked over.
struct PaperIn: View {
    let book: Book
    @Environment(\.dismiss) private var dismiss

    private struct Read: Identifiable {
        let id = UUID()
        var line: Penned
        var goes: Bool
    }
    private enum At { case start, reading, check }
    @State private var at = At.start
    @State private var lines: [Read] = []
    @State private var picked: [PhotosPickerItem] = []
    @State private var camera = false
    @State private var trouble: String?
    @State private var date: String
    @State private var choosing = false
    @FocusState private var typing: UUID?

    init(book: Book) {
        self.book = book
        _date = State(initialValue: book.tab == .today && book.month == nil ? book.date : book.today)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text("Read a page").font(.headline).accessibilityAddTraits(.isHeader)
                Spacer()
                Button("Cancel") { dismiss() }.frame(minHeight: 44)
            }
            .padding(.horizontal, 18).padding(.top, 12)
            switch at {
            case .start: start
            case .reading: ProgressView("Reading").controlSize(.large).frame(maxWidth: .infinity, maxHeight: .infinity)
            case .check: check
            }
        }
        .background(Color.paper)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .presentationBackground(Color.paper)
        .presentationDetents(at == .start ? [.height(330), .large] : [.large])
        .interactiveDismissDisabled(at == .check)
        .fullScreenCover(isPresented: $camera) {
            Scanner { pages in
                camera = false
                if let pages { read(pages) }
            }
            .ignoresSafeArea()
        }
        .onChange(of: picked) { _, items in
            guard !items.isEmpty else { return }
            at = .reading
            Task {
                var pages: [UIImage] = []
                for i in items { if let d = try? await i.loadTransferable(type: Data.self), let p = UIImage(data: d) { pages.append(p) } }
                picked = []
                read(pages)
            }
        }
        #if DEBUG
        .task { if ProcessInfo.processInfo.arguments.contains("-paper") { read([Sample.page()]) } }
        #endif
    }

    private var start: some View {
        VStack(spacing: 12) {
            if VNDocumentCameraViewController.isSupported {
                Button {
                    if AVCaptureDevice.authorizationStatus(for: .video) == .denied {
                        trouble = "The camera is off for 9mm. It's in Settings, under Apps."
                    } else {
                        camera = true
                    }
                } label: { big("Take a photo", "camera", strong: true) }
            }
            PhotosPicker(selection: $picked, maxSelectionCount: 5, selectionBehavior: .ordered, matching: .images) { big("Choose a photo", "photo", strong: !VNDocumentCameraViewController.isSupported) }
            Text(trouble ?? "Your iPhone reads it. The photo isn't kept.")
                .font(.subheadline).foregroundStyle(trouble == nil ? Color.soft : Color.bad)
                .multilineTextAlignment(.center)
                .frame(maxWidth: .infinity).padding(.top, 6)
        }
        .buttonStyle(Dim())
        .padding(18)
        .frame(maxHeight: .infinity, alignment: .top)
    }

    private func big(_ name: String, _ icon: String, strong: Bool) -> some View {
        Label(name, systemImage: icon)
            .bold()
            .frame(maxWidth: .infinity, minHeight: 56)
            .background(strong ? Color.act : Color.pick, in: .capsule)
            .foregroundStyle(strong ? Color.onAct : Color.act)
    }

    // MARK: Looking it over

    private var check: some View {
        VStack(spacing: 0) {
            ScrollView {
                VStack(spacing: 0) { ForEach($lines) { $r in row($r) } }.padding(.bottom, 20)
            }
            .scrollDismissesKeyboard(.interactively)
            HStack(spacing: 10) {
                Menu {
                    ForEach(0..<8) { n in
                        let d = Dates.add(n, to: book.today)
                        Button(name(d)) { date = d }
                    }
                    Button("Another day", systemImage: "calendar") { choosing = true }
                } label: {
                    Label(name(date), systemImage: "calendar").lineLimit(1).padding(.horizontal, 16).frame(minHeight: 52).background(Color.pick, in: .capsule)
                }
                Button { put() } label: {
                    Text(count == 1 ? "Add 1 line" : "Add \(count) lines").bold()
                        .frame(maxWidth: .infinity, minHeight: 52).background(Color.act, in: .capsule).foregroundStyle(Color.onAct)
                }
                .disabled(count == 0)
            }
            .buttonStyle(Dim())
            .dynamicTypeSize(...DynamicTypeSize.xxLarge)
            .padding(.horizontal, 16).padding(.vertical, 10)
        }
        .sheet(isPresented: $choosing) { PickDay(date: date) { date = $0 } }
    }

    private func row(_ r: Binding<Read>) -> some View {
        let l = r.wrappedValue
        return HStack(spacing: 0) {
            Menu {
                ForEach(Mark.kinds + [.done], id: \.self) { m in Button(m.name) { (r.wrappedValue.line.mark, r.wrappedValue.goes) = (m, true) } }
            } label: {
                MarkView(mark: l.line.mark == .plain ? .task : l.line.mark).foregroundStyle(Color.ink).frame(width: 52, height: 54).contentShape(.rect)
            }
            .accessibilityLabel("\(l.line.mark == .plain ? Mark.task.name : l.line.mark.name), \(l.line.text)")
            TextField("The line", text: r.line.text, axis: .vertical)
                .focused($typing, equals: l.id)
                .submitLabel(.done)
                .onChange(of: l.line.text) { _, now in // Return is done here, not another row
                    if now.contains("\n") { (r.wrappedValue.line.text, typing) = (now.replacing("\n", with: ""), nil) }
                }
                .strikethrough(!l.goes)
                .padding(.vertical, 8)
            Button { withAnimation(.snappy) { r.wrappedValue.goes.toggle() } } label: {
                Image(systemName: l.goes ? "xmark" : "plus").font(.subheadline.weight(.semibold)).foregroundStyle(l.goes ? Color.soft : Color.act)
                    .frame(width: 50, height: 54).contentShape(.rect)
            }
            .buttonStyle(.plain)
            .accessibilityLabel(l.goes ? "Leave out \(l.line.text)" : "Put in \(l.line.text)")
        }
        .opacity(l.goes ? 1 : 0.5)
        .padding(.leading, CGFloat(min(l.line.depth, 6)) * 24)
        .overlay(alignment: .bottom) { Rectangle().fill(Color.rule).frame(height: 0.5) }
    }

    private var count: Int { lines.count { $0.goes && !$0.line.text.trimmingCharacters(in: .whitespaces).isEmpty } }

    private func name(_ d: String) -> String {
        let s = Dates.say(d)
        return s.prefix(1).uppercased() + s.dropFirst()
    }

    private func put() {
        let all = lines.filter(\.goes).map { Penned(depth: $0.line.depth, mark: $0.line.mark == .plain ? .task : $0.line.mark, text: $0.line.text) }
        if book.enter(all, on: date) { dismiss() } else { trouble = "That didn't work. Nothing was changed." }
    }

    // MARK: Reading

    private func read(_ pages: [UIImage]) {
        (at, trouble) = (.reading, nil)
        Task {
            var out: [Penned] = []
            for p in pages { out += book.lines(from: await Reader.words(on: p)) }
            lines = out.map { Read(line: $0, goes: $0.mark != .plain) }
            if out.isEmpty { trouble = "No words found. Try again with more light." }
            at = out.isEmpty ? .start : .check
        }
    }
}

/// Reads the words on a photo, on this iPhone.
enum Reader {
    static func words(on photo: UIImage) async -> [Box] {
        await Task.detached(priority: .userInitiated) { () -> [Box] in
            // upright, and no larger than it helps
            let k = min(1, 3200 / max(photo.size.width * photo.scale, photo.size.height * photo.scale, 1)) * photo.scale
            let size = CGSize(width: photo.size.width * k, height: photo.size.height * k), format = UIGraphicsImageRendererFormat()
            (format.scale, format.opaque) = (1, true)
            guard size.width > 1, size.height > 1,
                  let page = UIGraphicsImageRenderer(size: size, format: format).image(actions: { _ in photo.draw(in: CGRect(origin: .zero, size: size)) }).cgImage
            else { return [] }
            let ask = VNRecognizeTextRequest()
            ask.recognitionLevel = .accurate
            ask.usesLanguageCorrection = true
            let known = (try? ask.supportedRecognitionLanguages()) ?? []
            let mine = Locale.preferredLanguages.compactMap { l in known.first { $0 == l } ?? known.first { $0.prefix(2) == l.prefix(2) } }
            ask.recognitionLanguages = mine.contains { $0.hasPrefix("en") } ? mine : mine + ["en-US"]
            #if targetEnvironment(simulator)
            ask.usesCPUOnly = true
            #endif
            try? VNImageRequestHandler(cgImage: page).perform([ask])
            return (ask.results ?? []).compactMap { r in
                guard let t = r.topCandidates(1).first else { return nil }
                let b = r.boundingBox // from the bottom left, as parts of the whole
                return Box(x: b.minX * size.width, y: (1 - b.maxY) * size.height, w: b.width * size.width, h: b.height * size.height, text: t.string)
            }
        }.value
    }
}

/// Apple's camera for paper: it finds the page and straightens it.
struct Scanner: UIViewControllerRepresentable {
    let done: ([UIImage]?) -> Void

    final class Eyes: NSObject, VNDocumentCameraViewControllerDelegate {
        let done: ([UIImage]?) -> Void
        init(_ done: @escaping ([UIImage]?) -> Void) { self.done = done }
        func documentCameraViewController(_ c: VNDocumentCameraViewController, didFinishWith scan: VNDocumentCameraScan) {
            done((0..<scan.pageCount).map { scan.imageOfPage(at: $0) })
        }
        func documentCameraViewControllerDidCancel(_ c: VNDocumentCameraViewController) { done(nil) }
        func documentCameraViewController(_ c: VNDocumentCameraViewController, didFailWithError error: Error) { done(nil) }
    }

    func makeCoordinator() -> Eyes { Eyes(done) }
    func makeUIViewController(context: Context) -> VNDocumentCameraViewController {
        let c = VNDocumentCameraViewController()
        c.delegate = context.coordinator
        return c
    }
    func updateUIViewController(_ c: VNDocumentCameraViewController, context: Context) {}
}
