#if DEBUG
import SwiftUI

/// The Lock Screen's widget at its real size, for the pictures that the tests take.
struct GlanceSamples: View {
    private let samples = [
        Moment(from: .now, left: 3, line: "2:00 dentist"),
        Moment(from: .now, left: 12, line: "ask about a lighter grey for the hall, and two cans"),
        Moment(from: .now, left: 0, line: ""),
    ]

    var body: some View {
        VStack(spacing: 30) {
            ForEach(samples, id: \.self) { m in GlanceRow(moment: m).frame(width: 160, height: 72).border(.white.opacity(0.2)) }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color(red: 0.11, green: 0.15, blue: 0.2))
        .environment(\.colorScheme, .dark)
        .foregroundStyle(.white)
    }
}
#endif
