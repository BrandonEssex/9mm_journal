import AppIntents

/// "Add to 9mm", from Siri, Shortcuts or the Action button, without opening the app.
struct AddLine: AppIntent {
    static let title: LocalizedStringResource = "Add a line"
    static let description = IntentDescription("Writes a line on today's page. A time in front makes it an event.")

    @Parameter(title: "Line", requestValueDialog: "What's the line?")
    var line: String

    static var parameterSummary: some ParameterSummary { Summary("Add \(\.$line) to today") }

    @MainActor
    func perform() async throws -> some IntentResult & ProvidesDialog {
        guard Book.main.jot(line) else { throw Problem.empty }
        await Book.main.join(within: 20) // it's on this phone already, so a slow iCloud doesn't hold up the answer
        return .result(dialog: "It's on today's page.")
    }
}

/// Opens the app ready to type, which suits the Action button.
struct WriteLine: AppIntent {
    static let title: LocalizedStringResource = "Write a line"
    static let description = IntentDescription("Opens 9mm with the keyboard up.")
    static let openAppWhenRun = true

    @MainActor
    func perform() async throws -> some IntentResult {
        Book.main.stop()
        Book.main.adding = true
        return .result()
    }
}

/// Reads out what's left today.
struct ReadToday: AppIntent {
    static let title: LocalizedStringResource = "What's left today"
    static let description = IntentDescription("Reads today's events and the tasks that aren't done.")

    @MainActor
    func perform() async throws -> some IntentResult & ProvidesDialog {
        await Book.main.wake()
        return .result(dialog: "\(Book.main.spoken)")
    }
}

enum Problem: Error, CustomLocalizedStringResourceConvertible {
    case empty
    var localizedStringResource: LocalizedStringResource { "There were no words to write down." }
}

struct Phrases: AppShortcutsProvider {
    static var appShortcuts: [AppShortcut] {
        AppShortcut(intent: AddLine(), phrases: ["Add to \(.applicationName)", "Add a line to \(.applicationName)", "Write in \(.applicationName)"],
                    shortTitle: "Add a line", systemImageName: "plus")
        AppShortcut(intent: WriteLine(), phrases: ["Open \(.applicationName) to write"], shortTitle: "Write a line", systemImageName: "square.and.pencil")
        AppShortcut(intent: ReadToday(), phrases: ["What's left in \(.applicationName)", "Read \(.applicationName)"],
                    shortTitle: "What's left today", systemImageName: "list.bullet")
    }
}
