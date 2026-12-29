import SwiftUI

/// The pictures the app can wear on the Home Screen. Each is an icon set in Assets.xcassets, and a small copy of it for the
/// page below, because an app can't draw its own icon sets.
enum Icon: String, CaseIterable, Identifiable {
    case loaded, headstamp, primer, struck, rounds, holes, nine, list, millimeters, page, dots, pen

    var id: Self { self }
    /// What iOS calls it. The one the app comes with has no name.
    var asset: String? { self == .loaded ? nil : "Icon-\(rawValue)" }
    var picture: String { "Small-\(rawValue)" }

    var name: String {
        switch self {
        case .rounds: "List of rounds"
        case .holes: "Nine holes"
        case .dots: "Nine dots"
        default: rawValue.capitalized
        }
    }

    @MainActor static var worn: Icon { allCases.first { $0.asset == UIApplication.shared.alternateIconName } ?? .loaded }
}

struct PickIcon: View {
    @State private var worn = Icon.worn
    @State private var failed = false
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                HStack {
                    Text("App icon").font(.title2.bold()).accessibilityAddTraits(.isHeader)
                    Spacer()
                    Button("Done") { dismiss() }.frame(minHeight: 44)
                }
                LazyVGrid(columns: [GridItem(.adaptive(minimum: 72), spacing: 14)], spacing: 14) {
                    ForEach(Icon.allCases) { tile($0) }
                }
                if failed { Text("That didn't work. Try it again.").foregroundStyle(Color.bad) }
            }
            .padding(20)
        }
        .background(Color.paper)
        .foregroundStyle(Color.ink)
        .tint(Color.act)
        .presentationDetents([.medium, .large])
        .presentationBackground(Color.paper)
    }

    private func tile(_ icon: Icon) -> some View {
        Button { wear(icon) } label: {
            Image(icon.picture)
                .resizable()
                .aspectRatio(1, contentMode: .fit)
                .clipShape(.rect(cornerRadius: 17, style: .continuous))
                .overlay { RoundedRectangle(cornerRadius: 17, style: .continuous).strokeBorder(Color.rule, lineWidth: 1) }
                .padding(5)
                .overlay {
                    if icon == worn { RoundedRectangle(cornerRadius: 22, style: .continuous).strokeBorder(Color.act, lineWidth: 3) }
                }
                .contentShape(.rect)
        }
        .buttonStyle(Dim())
        .accessibilityLabel(icon.name)
        .accessibilityAddTraits(icon == worn ? .isSelected : [])
    }

    private func wear(_ icon: Icon) {
        guard icon != worn else { return }
        Task {
            do {
                try await UIApplication.shared.setAlternateIconName(icon.asset)
                failed = false
            } catch {
                failed = true
            }
            worn = .worn
        }
    }
}
