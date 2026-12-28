import SwiftUI
import WidgetKit

/// What's left, the next thing, and a + on the Lock Screen.
struct GlanceView: View {
    let moment: Moment
    @Environment(\.widgetFamily) private var family

    var body: some View {
        switch family {
        case .accessoryCircular:
            ZStack {
                AccessoryWidgetBackground()
                VStack(spacing: 0) {
                    Text("\(moment.left)").font(.title2.bold()).monospacedDigit()
                    Image(systemName: "plus").font(.caption.bold())
                }
            }
            .accessibilityElement()
            .accessibilityLabel("\(moment.count). Write a line")
        case .accessoryInline:
            Text(moment.count)
        default:
            GlanceRow(moment: moment)
        }
    }
}

struct GlanceRow: View {
    let moment: Moment

    var body: some View {
        HStack(spacing: 8) {
            VStack(alignment: .leading, spacing: 1) {
                Text(moment.count).font(.headline)
                Text(moment.line.isEmpty ? "Write a line" : moment.line)
                    .font(.subheadline)
                    .lineLimit(2)
                    .privacySensitive(!moment.line.isEmpty)
            }
            Spacer(minLength: 0)
            Image(systemName: "plus")
                .font(.headline)
                .frame(width: 32, height: 32)
                .background(.quaternary, in: .circle)
        }
        .accessibilityElement(children: .combine)
        .accessibilityHint("Opens 9mm on an empty line")
    }
}
