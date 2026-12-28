import SwiftUI

/// The first page, before anything is on it.
struct Welcome: View {
    let book: Book

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            Text("This is today's page. Write down what you have to do, one thing to a line.")
                .fixedSize(horizontal: false, vertical: true)
            Button { book.writeHere() } label: {
                Text("Write your first line")
                    .bold()
                    .padding(.horizontal, 22)
                    .frame(minHeight: 50)
                    .background(Color.act, in: .capsule)
                    .foregroundStyle(Color.onAct)
            }
            .buttonStyle(Dim())
            Marks()
            Text("What you don't finish is on tomorrow's page too.")
                .foregroundStyle(Color.soft)
                .fixedSize(horizontal: false, vertical: true)
        }
        .padding(.horizontal, 20)
        .padding(.vertical, 14)
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// What each mark means, by example.
struct Marks: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            row(.task, "Fix the tap", "Something to do. Tap the dot when it's done.")
            row(.event, "3pm dentist", "Something at a time.")
            row(.note, "It only drips at night", "A note.")
            row(.waiting, "Sam: the spare keys", "Something you're waiting for.")
        }
    }

    private func row(_ mark: Mark, _ words: String, _ means: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 14) {
            MarkView(mark: mark).frame(width: 18)
            VStack(alignment: .leading, spacing: 2) {
                Text(words)
                Text(means).font(.subheadline).foregroundStyle(Color.soft).fixedSize(horizontal: false, vertical: true)
            }
        }
        .accessibilityElement(children: .combine)
    }
}

/// How it works, on one page.
struct Guide: View {
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                HStack {
                    Text("How it works").font(.title2.bold()).accessibilityAddTraits(.isHeader)
                    Spacer()
                    Button("Done") { dismiss() }.frame(minHeight: 44)
                }
                Marks()
                part("Change a line", "Tap it once for the buttons, and again to change the words. Hold it to change its mark or move it.")
                part("One line under another", "Pick a line and tap Under, or swipe it to the right. Out brings it back.")
                part("Another day", "Pick a line and tap Day. What you don't finish comes along to the next day by itself.")
                part("Keep things together", "Put +kitchen, or any word with a plus, on a line. Find a line, under the dots at the top, gathers them from every day.")
                part("Scrap", "A sheet for anything that isn't a list. Tap anywhere and write, and drag words to move them.")
                part("Siri and the Action button", "Say \"Add to 9mm\". In Shortcuts it's Add a line, and the Action button can open Write a line.")
                part("Share it", "Send gives a line, and what's under it, to any other app.")
                part("Where your pages are", "On this iPhone, and in the 9mm folder in your iCloud Drive as plain text. There's no account, and nobody else gets a copy.")
                part("On a Mac too", "9mm for the terminal shares the same pages. Type 9mm --icloud there once.")
            }
            .padding(20)
        }
        .background(Color.paper)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .presentationBackground(Color.paper)
    }

    private func part(_ name: String, _ words: String) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            Text(name).bold()
            Text(words).foregroundStyle(Color.soft).fixedSize(horizontal: false, vertical: true)
        }
    }
}

/// Turns to any day.
struct GoTo: View {
    let book: Book
    @Environment(\.dismiss) private var dismiss
    @State private var date = Date.now

    var body: some View {
        DatePicker("Day", selection: $date, displayedComponents: .date)
            .datePickerStyle(.graphical)
            .padding(.horizontal, 16).padding(.top, 20)
            .frame(maxHeight: .infinity, alignment: .top)
            .tint(Color.act)
            .presentationDetents([.height(430)])
            .presentationBackground(Color.paper)
            .onAppear { date = Dates.date(book.date) }
            .onChange(of: date) { _, d in
                guard Dates.name(d) != book.date else { return }
                book.show(Dates.name(d))
                dismiss()
            }
    }
}
