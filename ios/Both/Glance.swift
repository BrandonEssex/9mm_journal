import Foundation

/// One day for the Lock Screen: how much is left, what comes first, and the events by the minute they start. The app
/// writes a week of these, so the widget turns the page by itself.
struct Glance: Codable, Hashable, Sendable {
    struct Event: Codable, Hashable, Sendable {
        var minute: Int
        var text: String
    }

    var date: String
    var left: Int
    var first: String
    var events: [Event]
}

enum Glances {
    /// A folder that the app and the widget share. There's none when the app isn't signed for one.
    private static var file: URL? {
        guard let group = Bundle.main.object(forInfoDictionaryKey: "NineGroup") as? String else { return nil }
        return FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: group)?.appending(path: "glance.json")
    }

    /// Says whether there's anything new in it.
    static func save(_ days: [Glance]) -> Bool {
        guard let file, let data = try? JSONEncoder().encode(days), days != load() else { return false }
        return (try? data.write(to: file, options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])) != nil
    }

    static func load() -> [Glance] {
        guard let file, let data = try? Data(contentsOf: file) else { return [] }
        return (try? JSONDecoder().decode([Glance].self, from: data)) ?? []
    }
}

/// What the Lock Screen says from a moment on: the next event, or the first thing to do when there are no more.
struct Moment: Hashable, Sendable {
    var from: Date
    var left: Int
    var line: String

    var count: String { left == 0 ? "Nothing left" : "\(left) left" }

    static func all(_ days: [Glance], from now: Date) -> [Moment] {
        let calendar = Calendar(identifier: .gregorian)
        var out: [Moment] = []
        for d in days {
            let n = d.date.split(separator: "-").compactMap { Int($0) }
            guard n.count == 3, let start = calendar.date(from: DateComponents(year: n[0], month: n[1], day: n[2])) else { continue }
            let events = d.events.sorted { $0.minute < $1.minute }
            let turns = [start] + events.map { calendar.date(byAdding: .minute, value: $0.minute, to: start) ?? start }
            for (i, t) in turns.enumerated() {
                out.append(Moment(from: t, left: d.left, line: i < events.count ? events[i].text : d.first))
            }
        }
        // the one that has begun, and the ones to come
        let begun = out.last { $0.from <= now }.map { Moment(from: now, left: $0.left, line: $0.line) }
        return (begun.map { [$0] } ?? []) + out.filter { $0.from > now }
    }
}
