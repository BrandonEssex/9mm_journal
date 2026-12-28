import Foundation

/// The 9mm folder in iCloud Drive, where a Mac's 9mm reads and writes the same pages. The app works on its own copy and
/// joins the two here, so it never waits for iCloud and works with no signal.
actor Shared {
    struct Look: Sendable {
        var files: [String: String] = [:]
        /// Copies that iCloud set aside because two devices saved the file at the same moment.
        var aside: [String: [String]] = [:]
        /// Files that are there but haven't been fetched to this phone, or can't be read as text.
        var coming: [String] = []
    }

    private var folder: URL?
    private var seen: [String: (date: Date, size: Int, text: String)] = [:]

    /// A folder to use in place of iCloud, for tests.
    init(folder: URL? = nil) { self.folder = folder }

    /// Finds the folder. This can take a while the first time, and there's none when the person isn't using iCloud Drive.
    func open() -> Bool {
        if folder == nil, let home = FileManager.default.url(forUbiquityContainerIdentifier: nil) {
            folder = home.appending(path: "Documents", directoryHint: .isDirectory)
        }
        guard let folder else { return false }
        try? FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        return FileManager.default.fileExists(atPath: folder.path)
    }

    static func ours(_ name: String) -> Bool {
        [".kept", ".letgo", ".every", "scrap.txt", "every.txt"].contains(name)
            || name.wholeMatch(of: /\d{4}-\d\d-\d\d\.txt/) != nil
    }

    func look() -> Look? {
        guard let folder, let names = try? FileManager.default.contentsOfDirectory(atPath: folder.path) else { return nil }
        var out = Look()
        for var name in names {
            // Until it's fetched, 2027-01-05.txt can stand there as .2027-01-05.txt.icloud
            if name.hasSuffix(".icloud"), name.hasPrefix(".") { name = String(name.dropFirst().dropLast(7)) }
            guard Self.ours(name) else { continue }
            let url = folder.appending(path: name)
            let keys: Set<URLResourceKey> = [.ubiquitousItemDownloadingStatusKey, .contentModificationDateKey, .fileSizeKey]
            let about = try? url.resourceValues(forKeys: keys)
            // one that's older than what iCloud has waits too, because reading it can block until there's a signal
            let status = about?.ubiquitousItemDownloadingStatus
            if about == nil || status == .notDownloaded || status == .downloaded {
                try? FileManager.default.startDownloadingUbiquitousItem(at: url)
                out.coming.append(name)
                continue
            }
            if let old = seen[name], let date = about?.contentModificationDate, old.date == date, old.size == about?.fileSize,
               date.timeIntervalSinceNow < -3 {
                out.files[name] = old.text
            } else if let text = read(url) {
                out.files[name] = text
                if let date = about?.contentModificationDate, let size = about?.fileSize { seen[name] = (date, size, text) }
            } else {
                out.coming.append(name)
            }
            for v in NSFileVersion.unresolvedConflictVersionsOfItem(at: url) ?? [] {
                if let text = try? String(contentsOf: v.url, encoding: .utf8) { out.aside[name, default: []].append(text) }
            }
        }
        return out
    }

    private func read(_ url: URL) -> String? {
        var out: String?
        NSFileCoordinator().coordinate(readingItemAt: url, options: .withoutChanges, error: nil) {
            out = try? String(contentsOf: $0, encoding: .utf8)
        }
        return out
    }

    /// Writes these files, and answers with the ones that were written. One that changed since it was looked at is left
    /// for the next time.
    func write(_ files: [String: String], after look: Look) -> [String: String] {
        guard let folder else { return [:] }
        var done: [String: String] = [:]
        for (name, text) in files where Self.ours(name) {
            let url = folder.appending(path: name)
            NSFileCoordinator().coordinate(writingItemAt: url, options: .forReplacing, error: nil) { url in
                let now = try? String(contentsOf: url, encoding: .utf8)
                guard now == look.files[name], now != nil || !FileManager.default.fileExists(atPath: url.path) else { return }
                if (try? Data(text.utf8).write(to: url, options: .atomic)) != nil { done[name] = text }
            }
            guard done[name] != nil, look.aside[name] != nil else { continue }
            settle(url)
        }
        for name in look.aside.keys where files[name] == nil { settle(folder.appending(path: name)) }
        return done
    }

    /// The copies set aside are in the page now, so iCloud can let them go.
    private func settle(_ url: URL) {
        for v in NSFileVersion.unresolvedConflictVersionsOfItem(at: url) ?? [] { v.isResolved = true }
        try? NSFileVersion.removeOtherVersionsOfItem(at: url)
    }
}
