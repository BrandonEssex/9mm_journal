# 9mm for iPhone

A small bullet journal on the same plain text pages as the terminal app. Today, lines under lines,
quick add, the week, the scrap sheet, finding a line, Siri and Shortcuts, and the pages in iCloud Drive.

- `../phone` is what the app asks of the journal, in Go. The pages are read and changed by the same code as in the terminal.
- `bridge` makes that a library for iOS.
- `9mmWidget` is the widget for the Lock Screen, and `Both` is what it shares with the app.
- `9mm` is the app, in SwiftUI. It works on its own copy of the pages and joins them with the ones in iCloud Drive, line by
  line. When the same line was changed in both places, both lines stay.

On a Mac, `9mm --icloud` makes the terminal app use the same pages.

Nothing is collected. The pages are on the phone and in the person's own iCloud.

    ios/build.sh sim

builds it for the simulator, on a Mac with Xcode 16 or later and Go. For a phone, `Config.xcconfig` says which two lines are
yours to fill in.
