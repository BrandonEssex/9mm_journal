import SwiftUI

/// Finds a line on any day, on the scrap sheet and among the deleted ones, or gathers what's in a +project. A project's
/// lines can be ticked, moved and changed right here.
struct Find: View {
    @Bindable var book: Book
    @State var words: String
    @State private var answer = Answer(undo: false)
    @State private var new = ""
    @State private var writing = false
    @Environment(\.dismiss) private var dismiss
    @FocusState private var typing: Bool

    /// The +project these words are, and nothing else.
    private var project: String? {
        let w = words.trimmingCharacters(in: .whitespaces)
        return w.wholeMatch(of: /\+\p{L}[\p{L}\p{N}_-]*/) == nil ? nil : w
    }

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
                    if let project { add(to: project) }
                    ForEach(answer.projects ?? [], id: \.self) { p in
                        row { words = "+" + p; typing = false } label: { Text("+" + p).bold().foregroundStyle(Color.act) }
                    }
                    ForEach(answer.days ?? [], id: \.date) { d in
                        title(d.date.isEmpty ? "Scrap" : Dates.date(d.date).formatted(.dateTime.weekday(.wide).month(.abbreviated).day()))
                        ForEach(d.lines) { l in
                            Row(book: book, line: l, small: true, over: true, tapped: project == nil || d.date.isEmpty ? { book.show(l) } : nil)
                                .padding(.leading, 8)
                                .background(l.ref == book.picked ? Color.pick : .clear)
                                .overlay(alignment: .bottom) { Rectangle().fill(Color.rule).frame(height: 0.5) }
                        }
                    }
                    if let gone = answer.gone, !gone.isEmpty {
                        title("Deleted")
                        ForEach(gone, id: \.text) { l in
                            HStack(spacing: 8) {
                                Text(l.text).foregroundStyle(Color.soft)
                                Spacer(minLength: 8)
                                Button("Bring back") { book.bringBack(l) }.bold().buttonStyle(.borderless).frame(minHeight: 44)
                            }
                            .padding(.horizontal, 20)
                            .frame(minHeight: 48)
                            .overlay(alignment: .bottom) { Rectangle().fill(Color.rule).frame(height: 0.5) }
                        }
                    }
                    if let say { Text(say).foregroundStyle(Color.soft).padding(20) }
                }
            }
            .scrollDismissesKeyboard(.immediately)
        }
        .safeAreaInset(edge: .bottom, spacing: 0) {
            VStack(spacing: 10) {
                Toast(book: book)
                if book.editing != nil || writing {
                    Bar { Button { put() } label: { BarLabel("Done", "checkmark", strong: true) }.buttonStyle(Dim()) }
                        .frame(maxWidth: 120).frame(maxWidth: .infinity, alignment: .trailing)
                } else if let l = book.pickedLine {
                    Bar { Picked(book: book, line: l, whole: false) }
                }
            }
            .modifier(Foot(book: book))
        }
        .background(Color.paper)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .presentationBackground(Color.paper)
        .modifier(Sending(book: book, here: true))
        .task(id: words) {
            if answer.days != nil { try? await Task.sleep(for: .milliseconds(120)) } // not for every letter
            if !Task.isCancelled { answer = book.find(words) }
        }
        .onChange(of: book.changes) { answer = book.find(words) }
        .onAppear { typing = words.isEmpty }
        .onDisappear { if writing { save() } }
    }

    /// A new line for today that's in the project from the start.
    @ViewBuilder
    private func add(to project: String) -> some View {
        HStack(spacing: 0) {
            Image(systemName: "plus").font(.system(size: 13, weight: .semibold)).frame(width: 52)
            if writing {
                Field(text: $new, name: "The line", id: "gather") { save() }
                    .padding(.trailing, 16)
            } else {
                Button {
                    book.stop()
                    writing = true
                } label: {
                    Text("Add to \(project)").frame(maxWidth: .infinity, minHeight: 48, alignment: .leading).contentShape(.rect)
                }
                .buttonStyle(.plain)
                .foregroundStyle(Color.soft)
            }
        }
        .frame(minHeight: 48)
        .background(writing ? Color.pick : .clear)
        .overlay(alignment: .bottom) { Rectangle().fill(Color.rule).frame(height: 0.5) }
    }

    private func save() {
        let text = new.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty, let project else { return writing = false }
        if book.add(text.contains(project) ? text : text + " " + project, nil, on: book.today, under: nil) { new = "" }
    }

    /// Puts down whatever was being written.
    private func put() {
        if writing { save() }
        writing = false
        book.stop()
    }

    private var say: String? {
        if words.trimmingCharacters(in: .whitespaces).isEmpty {
            return answer.projects?.isEmpty ?? true ? "Put +kitchen, or any other word with a plus, on a line, and its lines are gathered here." : nil
        }
        return (answer.days?.isEmpty ?? true) && (answer.gone?.isEmpty ?? true) ? "Nothing says that." : nil
    }

    private func title(_ words: String) -> some View {
        Text(words)
            .font(.subheadline.bold())
            .foregroundStyle(Color.soft)
            .padding(.horizontal, 20).padding(.top, 18).padding(.bottom, 4)
            .accessibilityAddTraits(.isHeader)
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
