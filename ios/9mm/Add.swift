import SwiftUI

/// Quick add. The words come first, and everything else is one tap that can be left alone.
struct Add: View {
    let book: Book
    @Environment(\.dismiss) private var dismiss
    @FocusState private var typing: Bool
    @State private var words = ""
    /// Picked by hand. Until then the words decide: 3pm dentist is an event.
    @State private var mark: Mark?
    @State private var guess = Mark.task
    @State private var date = ""
    @State private var under: Ref?

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("Add a line").font(.headline).accessibilityAddTraits(.isHeader)
                Spacer()
                Button("Done") { dismiss() }.frame(minHeight: 44)
            }
            HStack(spacing: 12) {
                TextField("Fix the tap, or 3pm dentist", text: $words)
                    .font(.title3)
                    .focused($typing)
                    .submitLabel(.send)
                    .onSubmit(save)
                    .accessibilityLabel("The line")
                    .accessibilityIdentifier("new")
                    .frame(minHeight: 44)
                    .overlay(alignment: .bottom) { Rectangle().fill(Color.act).frame(height: 2) }
                Button(action: save) {
                    Text("Add").bold().padding(.horizontal, 20).frame(minHeight: 46)
                        .background(Color.act, in: .capsule).foregroundStyle(Color.onAct)
                }
                .buttonStyle(Dim())
                .disabled(words.trimmingCharacters(in: .whitespaces).isEmpty)
            }
            .onChange(of: words) { guess = book.kind(words) }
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
                    Chip(on: date == d) { (date, under) = (d, nil) } label: {
                        Text(n == 0 ? "Today" : n == 1 ? "Tomorrow" : Dates.date(d).formatted(.dateTime.weekday(.wide)))
                    }
                }
            }
            if date == book.date, !roots.isEmpty {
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
        .frame(maxHeight: .infinity, alignment: .top)
        .background(Color.paper)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .presentationDetents([.height(date == book.date && !roots.isEmpty ? 282 : 226)])
        .presentationBackground(Color.paper)
        .onAppear {
            date = book.tab == .today ? book.date : book.today
            typing = true
        }
    }

    private var roots: [Line] { book.day.lines.filter { $0.depth == 0 && $0.mark != .plain && $0.mark != .done } }

    private func save() {
        let text = words.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty else { return dismiss() }
        let parent = under.flatMap { u in book.day.lines.first { $0.ref == u } }
        if book.add(text, mark, on: date, under: under) {
            (words, mark) = ("", nil)
            // the lines may have moved down, so the one it goes under is found again
            under = parent.flatMap { p in book.day.lines.first { $0.text == p.text && $0.mark == p.mark && $0.depth == 0 }?.ref }
        }
        typing = true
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
