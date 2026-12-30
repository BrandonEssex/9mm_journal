import Accessibility
import SwiftUI

/// Quick add. The words come first, and everything else is one tap that can be left alone.
struct Add: View {
    let book: Book
    @Environment(\.dismiss) private var dismiss
    @State private var words = ""
    /// Picked by hand. Until then the words decide: 3pm dentist is an event.
    @State private var mark: Mark?
    @State private var guess = Mark.task
    @State private var date = ""
    @State private var under: Ref?
    @State private var choosing = false
    /// When it comes back, for a line that does.
    @State private var when: String?
    @State private var repeating = false
    /// What was just added, for a moment.
    @State private var added: String?
    @State private var adds = 0
    @State private var high: CGFloat = 282

    init(book: Book) {
        self.book = book
        _date = State(initialValue: book.tab == .today ? book.date : book.today)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                if let added {
                    Label(added, systemImage: "checkmark").font(.headline).foregroundStyle(Color.act).transition(.opacity)
                } else {
                    Text("Add a line").font(.headline).accessibilityAddTraits(.isHeader)
                }
                Spacer()
                Button("Read a page", systemImage: "camera") { book.read() }.labelStyle(.iconOnly).font(.title3).frame(width: 52, height: 44)
                Button("Done") { dismiss() }.frame(minHeight: 44) // what's still in the field is added on the way out
            }
            HStack(alignment: .bottom, spacing: 12) {
                Field(text: $words, name: "The line", id: "new", hint: "Fix the tap, or 3pm dentist", style: .title3, key: .send, pasted: paste, entered: enter)
                    .frame(minHeight: 44)
                    .overlay(alignment: .bottom) { Rectangle().fill(Color.act).frame(height: 2) }
                Button(action: enter) {
                    Text("Add").bold().padding(.horizontal, 20).frame(minHeight: 46)
                        .background(Color.act, in: .capsule).foregroundStyle(Color.onAct)
                }
                .buttonStyle(Dim())
                .disabled(words.trimmingCharacters(in: .whitespaces).isEmpty)
            }
            .onChange(of: words) {
                guess = book.kind(words)
                book.hold(words, on: date)
            }
            chips {
                ForEach(Mark.kinds, id: \.self) { m in
                    Chip(on: (mark ?? guess) == m) { mark = m } label: {
                        HStack(spacing: 7) { MarkView(mark: m); Text(m.name) }
                    }
                }
            }
            chips {
                ForEach(0..<8) { n in
                    let d = Dates.add(n, to: book.today)
                    Chip(on: date == d && when == nil) { (date, under, when) = (d, nil, nil) } label: {
                        Text(n == 0 ? "Today" : n == 1 ? "Tomorrow" : Dates.date(d).formatted(.dateTime.weekday(.wide)))
                    }
                }
                Chip(on: far && when == nil) { choosing = true } label: {
                    if far { Text(Dates.date(date).formatted(.dateTime.month(.abbreviated).day())) } else { Label("Another day", systemImage: "calendar") }
                }
                Chip(on: when != nil) { repeating = true } label: {
                    Label(when.map { upper(book.said($0)) } ?? "Repeats", systemImage: "repeat")
                }
            }
            if date == book.date, !roots.isEmpty, when == nil {
                chips {
                    Text("Under").foregroundStyle(Color.soft).font(.subheadline)
                    Chip(on: under == nil) { under = nil } label: { Text("Nothing") }
                    ForEach(roots, id: \.ref) { l in
                        Chip(on: under == l.ref) { under = l.ref } label: {
                            Text(l.text.count > 24 ? l.text.prefix(23) + "…" : l.text)
                        }
                    }
                }
            }
        }
        .padding(.horizontal, 18).padding(.top, 14).padding(.bottom, 10)
        .fixedSize(horizontal: false, vertical: true)
        .background { GeometryReader { g in Color.clear.onAppear { high = g.size.height }.onChange(of: g.size.height) { high = $1 } } }
        .frame(maxHeight: .infinity, alignment: .top)
        .background(Color.paper)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .dynamicTypeSize(...DynamicTypeSize.accessibility1) // any larger and the keyboard leaves no room for it
        .presentationDetents([.height(high)])
        .presentationBackground(Color.paper)
        .sheet(isPresented: $choosing) { PickDay(date: date) { (date, under, when) = ($0, nil, nil) } }
        .sheet(isPresented: $repeating) { Often(date: date, when: $when) }
        .onChange(of: book.today) { was, now in if date == was { date = now } } // midnight
        .onDisappear {
            save()
            book.hold("", on: date)
        }
    }

    /// It's not one of the days that have a button.
    private var far: Bool { !(book.today...Dates.add(7, to: book.today)).contains(date) }

    private var roots: [Line] { book.day.lines.filter { $0.depth == 0 && $0.mark != .plain && $0.mark != .done } }

    /// Return and Add. With nothing written, they're done.
    private func enter() {
        if words.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty { dismiss() } else { save() }
    }

    private func save() {
        let text = words.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty else { return }
        if let when {
            guard book.repeat(text, mark, when: when) else { return }
            tell("Comes back \(book.said(when))")
            (words, mark, self.when) = ("", nil, nil)
            return
        }
        keeping {
            guard book.add(text, mark, on: date, under: under) else { return }
            (words, mark) = ("", nil)
            tell("Added to \(Dates.say(date))")
        }
    }

    /// A list from another app goes where the line would have gone.
    private func paste(_ text: String) {
        save()
        keeping {
            let n = book.paste(text, on: date, at: under, by: 0)
            if n > 0 { tell("\(n) added to \(Dates.say(date))") }
        }
    }

    private func upper(_ s: String) -> String { s.prefix(1).uppercased() + s.dropFirst() }

    /// The lines may move down, so the one that new lines go under is found again.
    private func keeping(_ act: () -> Void) {
        let parent = under.flatMap { u in book.day.lines.first { $0.ref == u } }
        act()
        under = parent.flatMap { p in book.day.lines.first { $0.text == p.text && $0.mark == p.mark && $0.depth == 0 }?.ref }
    }

    private func tell(_ what: String) {
        adds += 1
        let mine = adds
        withAnimation { added = what }
        AccessibilityNotification.Announcement(what).post()
        Task {
            try? await Task.sleep(for: .seconds(2.5))
            if mine == adds { withAnimation { added = nil } }
        }
    }

    private func chips(@ViewBuilder _ content: () -> some View) -> some View {
        ScrollView(.horizontal) { HStack(spacing: 8, content: content).padding(.horizontal, 18) }
            .scrollIndicators(.hidden)
            .padding(.horizontal, -18)
    }
}

struct Chip<Label: View>: View {
    let on: Bool
    let action: () -> Void
    @ViewBuilder let label: Label

    var body: some View {
        Button(action: action) {
            label
                .fontWeight(on ? .semibold : .regular)
                .foregroundStyle(on ? Color.act : Color.ink)
                .padding(.horizontal, 14)
                .frame(minHeight: 44)
                .overlay(Capsule().strokeBorder(on ? Color.act : Color.rule, lineWidth: 1.5))
                .contentShape(.capsule)
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}
