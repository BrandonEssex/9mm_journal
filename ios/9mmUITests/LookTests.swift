import XCTest

/// Pictures of every screen, for a review. Steps that don't work are said and skipped.
@MainActor
final class LookTests: XCTestCase {
    private var app: XCUIApplication!

    override func setUp() async throws {
        continueAfterFailure = true
        app = XCUIApplication()
    }

    private func open(_ how: String...) {
        app.terminate()
        app.launchArguments = how
        app.launch()
    }

    private func picture(_ name: String) {
        let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
    }

    private func tap(_ e: XCUIElement, _ what: String, _ wait: Double = 5) -> Bool {
        guard e.waitForExistence(timeout: wait) else { print("LOOK error: no \(what)"); return false }
        e.tap()
        return true
    }

    func testLook1() {
        open("-demo")
        let row = app.buttons["plan the kitchen +kitchen"]
        _ = row.waitForExistence(timeout: 30)
        picture("01 today")
        row.press(forDuration: 1.2)
        sleep(1)
        picture("02 held line menu")
        if tap(app.buttons["Move to"], "Move to") { sleep(1); picture("03 move to") }
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.06)).tap()
        sleep(1)
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.06)).tap()
        open("-demo")
        let books = app.buttons["return the library books"]
        _ = books.waitForExistence(timeout: 30)
        books.tap()
        sleep(1)
        if tap(app.buttons["Day"], "Day") { sleep(1); picture("04 day menu") }
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.06)).tap()
        sleep(1)
        if tap(app.buttons["Send"], "Send") { sleep(3); picture("05 send") }
        open("-demo")
        _ = books.waitForExistence(timeout: 30)
        app.buttons["measure the counter"].swipeLeft(velocity: .slow)
        sleep(1)
        picture("06 swiped left")
        app.buttons["return the library books"].tap()
        sleep(1)
        if tap(app.buttons["Task"].firstMatch, "the dot") { sleep(1); picture("07 ticked off") }
        if tap(app.buttons["Hide 4 under it"].firstMatch, "fold") { sleep(1); picture("08 folded") }
        if tap(app.buttons["More"], "More") { sleep(1); picture("09 more menu") }
        if tap(app.buttons["Go to a day"], "Go to a day") { sleep(1); picture("10 go to a day") }
    }

    func testLook2() {
        open("-demo")
        if tap(app.buttons["Add a line"], "plus", 30) {
            sleep(2)
            picture("11 add sheet")
            let f = app.textFields["new"]
            f.typeText("3pm pick up the paint and ask about a lighter grey for the hall +kitchen")
            sleep(1)
            picture("12 add, long event")
            if tap(app.buttons["Tomorrow"], "Tomorrow") { picture("13 add, tomorrow") }
            f.typeText("\n")
            sleep(1)
            picture("14 added, still open")
            _ = tap(app.buttons["Done"].firstMatch, "Done")
            sleep(1)
            picture("15 after the sheet")
        }
        if tap(app.buttons["The day after"], "day after") { sleep(1); picture("16 tomorrow") }
        if tap(app.buttons["Write a line"], "write") {
            app.textFields["line"].typeText("a line that is a good deal longer than the screen is wide, to see what it does while it is written")
            sleep(1)
            picture("17 long line, writing")
            app.buttons["Done"].firstMatch.tap()
            sleep(1)
            picture("18 long line, written")
        }
        if tap(app.buttons["Week"], "Week") { sleep(1); picture("19 week"); _ = tap(app.buttons["The week after"], "week after"); sleep(1); picture("20 next week") }
        if tap(app.buttons["More"], "More"), tap(app.buttons["Find a line"], "Find") { sleep(2); picture("21 find, empty"); app.textFields["find"].typeText("zebra"); sleep(1); picture("22 find, nothing") }
    }

    func testLook3() {
        open("-new")
        _ = app.buttons["Write your first line"].waitForExistence(timeout: 30)
        picture("23 first launch")
        if tap(app.buttons["Scrap"], "Scrap") { sleep(1); picture("24 scrap, empty") }
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.35)).tap()
        sleep(1)
        picture("25 scrap, writing")
        app.typeText("paint\n  hall: light grey\n  2 cans?")
        _ = tap(app.buttons["Done"].firstMatch, "Done")
        sleep(1)
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.35)).tap()
        sleep(1)
        picture("26 scrap, picked")
        if tap(app.buttons["To today"], "To today") { sleep(1); picture("27 scrap, sent") }
        if tap(app.buttons["Today"], "Today") { sleep(1); picture("28 today after") }
        if tap(app.buttons["Undo"], "Undo") { sleep(1); picture("29 undone") }
        if tap(app.buttons["More"], "More"), tap(app.buttons["How it works"], "How") { sleep(1); app.swipeUp(); sleep(1); picture("30 how it works, below") }
        open("-demo")
        _ = app.buttons["return the library books"].waitForExistence(timeout: 30)
        XCUIDevice.shared.orientation = .landscapeLeft
        sleep(2)
        picture("31 sideways")
        app.buttons["return the library books"].tap()
        app.buttons["return the library books"].tap()
        sleep(2)
        picture("32 sideways, writing")
        XCUIDevice.shared.orientation = .portrait
    }

    /// How many seconds and touches one line takes, from the page.
    func testLook4() {
        open("-demo")
        _ = app.buttons["return the library books"].waitForExistence(timeout: 30)
        let t = Date.now
        app.buttons["Add a line"].tap()
        _ = app.keyboards.firstMatch.waitForExistence(timeout: 10)
        print("LOOK keyboard up \(Date.now.timeIntervalSince(t)) s after plus, on a slow simulator")
    }
}
