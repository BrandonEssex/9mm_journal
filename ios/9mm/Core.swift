import Foundation
import Nine

/// One line on a page, the way the journal finds it again.
struct Ref: Codable, Hashable, Sendable {
    var date: String
    var at: Int
    var raw: String
}

enum Mark: String, Codable, CaseIterable, Sendable {
    case task, event, note, waiting, done, plain

    /// The kinds a line can be given.
    static let kinds: [Mark] = [.task, .event, .note, .waiting]

    var name: String {
        switch self {
        case .task: "Task"
        case .event: "Event"
        case .note: "Note"
        case .waiting: "Waiting"
        case .done: "Done"
        case .plain: "Text"
        }
    }
}

struct Line: Codable, Hashable, Sendable {
    var ref: Ref
    var depth: Int
    var kids: Int
    var mark: Mark
    var text: String
    /// How many days it has come along, once that's worth asking about.
    var days: Int?

    /// There's something to finish, or to open again.
    var ticks: Bool { mark == .task || mark == .waiting || mark == .done }

    /// It can go to another day. One that's done stays where it is.
    var goes: Bool { mark != .done && mark != .plain }
}

extension Line: Identifiable {
    var id: Ref { ref }
}

/// Words on the scrap sheet, and the cell they start at.
struct Scrap: Codable, Hashable, Sendable {
    var x: Int
    var y: Int
    var text: String

    var wide: Int { text.split(separator: "\n").map(\.count).max() ?? 0 }
    var high: Int { text.split(separator: "\n").count }
}

struct Day: Codable, Hashable, Sendable {
    var date: String
    var lines: [Line]
    var left: Int
}

/// A line that comes back, and when.
struct Chore: Codable, Hashable, Sendable {
    var when: String
    var raw: String
    var mark: Mark
    var text: String
    var said: String
}

/// A line that was read on a photo.
struct Penned: Codable, Hashable, Sendable {
    var depth: Int
    var mark: Mark
    var text: String
}

/// Words on a photo, and where they are. Y goes down.
struct Box: Codable, Sendable {
    var x: Double, y: Double, w: Double, h: Double
    var text: String
}

/// A question for the journal. See phone/phone.go for what each one does.
struct Ask: Encodable {
    var `do`: String
    var dir: String?
    var base: String?
    var date: String?
    var today: String?
    var ref: Ref?
    var text: String?
    var mark: Mark?
    var by: Int?
    var files: [String: String]?
    var scrap: Scrap?
    var x: Int?
    var y: Int?
    var coming: [String]?
    var when: String?
    var boxes: [Box]?
    var lines: [Penned]?
}

struct Answer: Decodable {
    var error: String?
    var days: [Day]?
    var ref: Ref?
    var text: String?
    var undo: Bool
    var files: [String: String]?
    var scraps: [Scrap]?
    var projects: [String]?
    var at = 0
    var deep = 0
    var count = 0
    var gone: [Line]?
    var chores: [Chore]?
    var glance: [Glance]?
    var lines: [Penned]?
}

/// The journal itself, which is the same code as the terminal app. It's asked one thing at a time, from the main thread.
@MainActor
enum Core {
    static func ask(_ ask: Ask) -> Answer {
        guard let data = try? JSONEncoder().encode(ask), var text = String(data: data, encoding: .utf8) else {
            return Answer(error: "That line couldn't be read.", undo: false)
        }
        return text.withUTF8 { bytes in
            var c = bytes.map { CChar(bitPattern: $0) } + [0]
            guard let out = NineCall(&c) else { return Answer(error: "The journal didn't answer.", undo: false) }
            defer { NineFree(out) }
            let answer = Data(bytes: out, count: strlen(out))
            return (try? JSONDecoder().decode(Answer.self, from: answer))
                ?? Answer(error: "The journal's answer couldn't be read.", undo: false)
        }
    }
}

/// Dates are the names of the pages: 2027-01-05.
enum Dates {
    private static let calendar = Calendar(identifier: .gregorian)

    static func name(_ date: Date) -> String {
        let c = calendar.dateComponents([.year, .month, .day], from: date)
        return String(format: "%04d-%02d-%02d", c.year ?? 0, c.month ?? 0, c.day ?? 0)
    }

    static func date(_ name: String) -> Date {
        let n = name.split(separator: "-").compactMap { Int($0) }
        guard n.count == 3 else { return .now }
        return calendar.date(from: DateComponents(year: n[0], month: n[1], day: n[2], hour: 12)) ?? .now
    }

    /// A day the way someone would say it: today, Tuesday, or Tuesday, January 12 when it's further off.
    static func say(_ name: String) -> String {
        let today = Self.name(.now)
        if name == today { return "today" }
        if name == add(1, to: today) { return "tomorrow" }
        let near = (add(2, to: today)...add(7, to: today)).contains(name)
        return date(name).formatted(near ? .dateTime.weekday(.wide) : .dateTime.weekday(.wide).month(.wide).day())
    }

    /// The first of the month before or after, however long the months are.
    static func month(_ by: Int, from name: String) -> String {
        Self.name(calendar.date(byAdding: .month, value: by, to: date(name.prefix(8) + "01")) ?? date(name))
    }

    static func add(_ days: Int, to name: String) -> String {
        Self.name(calendar.date(byAdding: .day, value: days, to: date(name)) ?? date(name))
    }
}
