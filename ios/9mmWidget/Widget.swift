import SwiftUI
import WidgetKit

@main
struct Widgets: WidgetBundle {
    var body: some Widget { Left() }
}

/// What's left today, on the Lock Screen. A tap opens the app on an empty line.
struct Left: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "left", provider: Turns()) { e in
            GlanceView(moment: e.moment)
                .widgetURL(URL(string: "ninemm://write"))
                .containerBackground(.clear, for: .widget)
        }
        .configurationDisplayName("What's left")
        .description("How much is left today, and a tap to write a line.")
        .supportedFamilies([.accessoryRectangular, .accessoryCircular, .accessoryInline])
    }
}

struct Turn: TimelineEntry {
    let moment: Moment
    var date: Date { moment.from }
}

struct Turns: TimelineProvider {
    private var sample: Turn { Turn(moment: Moment(from: .now, left: 3, line: "2:00 dentist")) }

    func placeholder(in context: Context) -> Turn { sample }

    func getSnapshot(in context: Context, completion: @escaping (Turn) -> Void) {
        completion(context.isPreview ? sample : turns().first ?? empty)
    }

    func getTimeline(in context: Context, completion: @escaping (Timeline<Turn>) -> Void) {
        let all = turns()
        // the app asks for a new one whenever a page changes
        completion(Timeline(entries: all.isEmpty ? [empty] : all, policy: .never))
    }

    private var empty: Turn { Turn(moment: Moment(from: .now, left: 0, line: "")) }

    private func turns() -> [Turn] { Moment.all(Glances.load(), from: .now).prefix(60).map(Turn.init) }
}
