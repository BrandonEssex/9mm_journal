import SwiftUI

/// How often a line comes back.
struct Often: View {
    let date: String
    @Binding var when: String?
    @State private var days: Set<Int> = []
    @Environment(\.dismiss) private var dismiss

    /// The way every.txt writes them, Monday first.
    private static let names = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"]

    var body: some View {
        let day = Dates.date(date), month = Calendar(identifier: .gregorian).component(.month, from: day)
        let n = Calendar(identifier: .gregorian).component(.day, from: day)
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text("Comes back").font(.headline).accessibilityAddTraits(.isHeader)
                Spacer()
                Button("Done") { dismiss() }.frame(minHeight: 44)
            }
            HStack(spacing: 6) {
                ForEach(0..<7) { d in
                    let on = days.contains(d), name = Dates.date("2024-01-0\(d + 1)").formatted(.dateTime.weekday(.wide)) // a Monday first
                    Button {
                        days.formSymmetricDifference([d])
                        when = days.isEmpty ? nil : days == Set(0..<7) ? "day" : days == Set(0..<5) ? "weekday"
                            : days.sorted().map { Self.names[$0] }.joined(separator: ",")
                    } label: {
                        Text(name.prefix(1))
                            .fontWeight(on ? .bold : .regular)
                            .frame(maxWidth: .infinity, minHeight: 46)
                            .background(on ? Color.act : .clear, in: .capsule)
                            .overlay(Capsule().strokeBorder(on ? Color.act : Color.rule, lineWidth: 1.5))
                            .foregroundStyle(on ? Color.onAct : Color.ink)
                            .contentShape(.rect)
                    }
                    .accessibilityLabel(name)
                    .accessibilityAddTraits(on ? .isSelected : [])
                }
            }
            .buttonStyle(.plain)
            .dynamicTypeSize(...DynamicTypeSize.xxLarge)
            .padding(.vertical, 10)
            row("Every day", "day")
            row("Every weekday", "weekday")
            row(n == 31 ? "Every month, on the last day" : "Every month, on day \(n)", "\(n)")
            row("Every year, on \(day.formatted(.dateTime.month(.wide).day()))", "\(month)/\(n)")
        }
        .padding(.horizontal, 18).padding(.top, 14)
        .frame(maxHeight: .infinity, alignment: .top)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .presentationDetents([.height(370), .large])
        .presentationBackground(Color.paper)
        .onAppear {
            switch when {
            case "day": days = Set(0..<7)
            case "weekday": days = Set(0..<5)
            default: days = Set((when ?? "").split(separator: ",").compactMap { Self.names.firstIndex(of: String($0)) })
            }
        }
    }

    private func row(_ name: String, _ w: String) -> some View {
        Button {
            when = w
            dismiss()
        } label: {
            HStack {
                Text(name)
                Spacer()
                if when == w { Image(systemName: "checkmark").foregroundStyle(Color.act) }
            }
            .frame(minHeight: 50)
            .contentShape(.rect)
        }
        .buttonStyle(.plain)
        .overlay(alignment: .top) { Rectangle().fill(Color.rule).frame(height: 0.5) }
    }
}

/// Everything that comes back, in one list.
struct Repeats: View {
    let book: Book
    @State private var chores: [Chore] = []
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text("What repeats").font(.title2.bold()).accessibilityAddTraits(.isHeader)
                Spacer()
                Button("Done") { dismiss() }.frame(minHeight: 44)
            }
            .padding(.horizontal, 20).padding(.top, 16).padding(.bottom, 6)
            if chores.isEmpty {
                Text("Nothing does yet. Press +, write the line, and pick Repeats after the days.")
                    .foregroundStyle(Color.soft).padding(.horizontal, 20).padding(.top, 8)
                Spacer()
            } else {
                List {
                    ForEach(chores, id: \.self) { c in
                        HStack(spacing: 14) {
                            MarkView(mark: c.mark).frame(width: 18)
                            VStack(alignment: .leading, spacing: 2) {
                                Text(colored(c.text))
                                Text(c.said).font(.subheadline).foregroundStyle(Color.soft)
                            }
                            Spacer()
                            Button("Stop", systemImage: "xmark") { stop(c) }
                                .labelStyle(.iconOnly).foregroundStyle(Color.soft).frame(width: 44, height: 44)
                                .buttonStyle(.plain)
                                .accessibilityLabel("Stop \(c.text)")
                        }
                        .listRowBackground(Color.paper)
                        .listRowSeparatorTint(Color.rule)
                    }
                    .onDelete { at in at.map { chores[$0] }.forEach(stop) }
                }
                .listStyle(.plain)
                .scrollContentBackground(.hidden)
            }
        }
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .presentationDetents([.medium, .large])
        .presentationBackground(Color.paper)
        .onAppear { chores = book.chores }
    }

    private func stop(_ c: Chore) {
        book.stopRepeating(c)
        withAnimation { chores = book.chores }
    }
}
