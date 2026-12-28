import SwiftUI

/// Finds a line on any day, or gathers what's in a +project.
struct Find: View {
    let book: Book
    @State var words: String
    @State private var answer = Answer(undo: false)
    @Environment(\.dismiss) private var dismiss
    @FocusState private var typing: Bool

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 12) {
                HStack(spacing: 8) {
                    Image(systemName: "magnifyingglass").foregroundStyle(Color.soft)
                    TextField("Find a line", text: $words)
                        .focused($typing)
                        .submitLabel(.search)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                        .accessibilityIdentifier("find")
                    if !words.isEmpty {
                        Button("Clear", systemImage: "xmark.circle.fill") { words = "" }
                            .labelStyle(.iconOnly).foregroundStyle(Color.soft).frame(width: 34, height: 44)
                    }
                }
                .padding(.horizontal, 12)
                .frame(minHeight: 46)
                .background(Color.pick, in: .capsule)
                Button("Done") { dismiss() }.frame(minHeight: 44)
            }
            .padding(.horizontal, 16).padding(.vertical, 12)
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 0) {
                    ForEach(answer.projects ?? [], id: \.self) { p in
                        row { words = "+" + p } label: { Text("+" + p).bold().foregroundStyle(Color.act) }
                    }
                    ForEach(answer.days ?? [], id: \.date) { d in
                        Text(Dates.date(d.date), format: .dateTime.weekday(.wide).month(.abbreviated).day())
                            .font(.subheadline.bold())
                            .foregroundStyle(Color.soft)
                            .padding(.horizontal, 20).padding(.top, 18).padding(.bottom, 4)
                            .accessibilityAddTraits(.isHeader)
                        ForEach(d.lines, id: \.ref) { l in
                            row { book.show(l); dismiss() } label: {
                                HStack(spacing: 14) {
                                    MarkView(mark: l.mark).frame(width: 18)
                                    Text(colored(l.text))
                                        .strikethrough(l.mark == .done)
                                        .foregroundStyle(l.mark == .done ? Color.soft : Color.ink)
                                }
                            }
                        }
                    }
                    if let say { Text(say).foregroundStyle(Color.soft).padding(20) }
                }
            }
            .scrollDismissesKeyboard(.immediately)
        }
        .background(Color.paper)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .presentationBackground(Color.paper)
        .task(id: words) {
            if answer.days != nil { try? await Task.sleep(for: .milliseconds(120)) } // not for every letter
            if !Task.isCancelled { answer = book.find(words) }
        }
        .onAppear { typing = words.isEmpty }
    }

    private var say: String? {
        if words.trimmingCharacters(in: .whitespaces).isEmpty {
            return answer.projects?.isEmpty ?? true ? "Put +kitchen, or any other word with a plus, on a line, and its lines are gathered here." : nil
        }
        return answer.days?.isEmpty ?? true ? "Nothing says that." : nil
    }

    private func row(_ act: @escaping () -> Void, label: () -> some View) -> some View {
        Button(action: act) {
            label()
                .multilineTextAlignment(.leading)
                .frame(maxWidth: .infinity, minHeight: 48, alignment: .leading)
                .padding(.horizontal, 20)
                .contentShape(.rect)
        }
        .buttonStyle(.plain)
        .overlay(alignment: .bottom) { Rectangle().fill(Color.rule).frame(height: 0.5) }
    }
}
