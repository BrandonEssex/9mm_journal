import SwiftUI

@main
struct NineApp: App {
    @State private var book = Book.main
    @Environment(\.scenePhase) private var phase

    var body: some Scene {
        WindowGroup {
            start
                .preferredColorScheme(ProcessInfo.processInfo.arguments.contains("-dark") ? .dark : nil) // for the tests
                .task { await watch() }
                .onOpenURL { if $0.host() == "write" { book.write() } }
                // midnight, or another time zone, with the app open
                .onReceive(NotificationCenter.default.publisher(for: UIApplication.significantTimeChangeNotification)) { _ in
                    Task { await book.wake() }
                }
        }
        .onChange(of: phase) { _, now in
            switch now {
            case .active: Task { await book.wake() }
            case .background:
                book.stop()
                let app = UIApplication.shared
                var id = UIBackgroundTaskIdentifier.invalid
                id = app.beginBackgroundTask { app.endBackgroundTask(id) }
                Task {
                    await book.join()
                    app.endBackgroundTask(id)
                }
            default: break
            }
        }
    }

    @ViewBuilder
    private var start: some View {
        #if DEBUG
        if ProcessInfo.processInfo.arguments.contains("-glance") {
            GlanceSamples()
        } else if ProcessInfo.processInfo.arguments.contains("-motion") {
            MotionSamples(book: book)
        } else {
            Main(book: book)
        }
        #else
        Main(book: book)
        #endif
    }

    /// Joins the pages again when iCloud says something in the folder changed.
    private func watch() async {
        let query = NSMetadataQuery()
        query.searchScopes = [NSMetadataQueryUbiquitousDocumentsScope]
        query.predicate = NSPredicate(format: "%K LIKE '*.txt'", NSMetadataItemFSNameKey)
        query.start()
        defer { query.stop() }
        for await _ in NotificationCenter.default.notifications(named: .NSMetadataQueryDidUpdate).map({ _ in () }) {
            await book.join()
        }
    }
}

extension Book {
    /// The one that's open. Siri and Shortcuts use it too, with or without a window.
    static let main = start()

    /// The person's own pages, or with -demo made-up ones that are thrown away.
    static func start() -> Book {
        let files = FileManager.default
        let args = ProcessInfo.processInfo.arguments
        if args.contains("-new") { // a first launch, on pages that are thrown away
            let home = files.temporaryDirectory.appending(path: "new-\(UUID().uuidString)")
            try? files.createDirectory(at: home.appending(path: "mac"), withIntermediateDirectories: true)
            return Book(pages: home, shared: Shared(folder: home.appending(path: "mac")))
        }
        guard args.contains("-demo") else {
            return Book(pages: .applicationSupportDirectory.appending(path: "9mm"), shared: Shared())
        }
        let home = files.temporaryDirectory.appending(path: "demo-\(UUID().uuidString)")
        let pages = home.appending(path: "pages"), mac = home.appending(path: "mac")
        for d in [pages, mac] { try? files.createDirectory(at: d, withIntermediateDirectories: true) }
        let today = Dates.name(.now)
        let demo = """
            • return the library books
            • plan the kitchen +kitchen
              • measure the counter
              ○ 3:00 plumber
                – ask about the drain
              x pick a tile
            ○ 2:00 dentist
            ~ Sam: the spare keys
            x send Ana the draft +newsletter

            """
        try? Data(demo.utf8).write(to: pages.appending(path: today + ".txt"))
        if args.contains("-old") {
            for n in 1...3 { try? Data("> clean the garage\n".utf8).write(to: pages.appending(path: Dates.add(-n, to: today) + ".txt")) }
            try? Data(("• clean the garage\n" + demo).utf8).write(to: pages.appending(path: today + ".txt"))
        }
        // and one line that was written on the Mac
        try? Data("• order the faucet +kitchen\n".utf8).write(to: mac.appending(path: Dates.add(1, to: today) + ".txt"))
        try? Data("\n  kitchen\n    tile: 40 sq ft\n    paint? green one\n\n\n              who can lift\n              a stove?\n".utf8)
            .write(to: pages.appending(path: "scrap.txt"))
        return Book(pages: home, shared: Shared(folder: mac))
    }
}
