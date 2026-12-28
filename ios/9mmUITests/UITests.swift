import XCTest

@MainActor
final class UITests: XCTestCase {
    private var app: XCUIApplication!

    override func setUp() async throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = ["-demo"]
        app.launch()
    }

    private func picture(_ name: String) {
        let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
    }

    /// The line being written, and the bar under it, are above the keyboard.
    private func checkInView(_ field: XCUIElement, over bar: String) {
        let keys = app.keyboards.firstMatch
        XCTAssert(keys.waitForExistence(timeout: 5))
        sleep(1)
        let done = app.buttons[bar].firstMatch
        XCTAssertLessThanOrEqual(field.frame.maxY, done.frame.minY + 1, "the line is behind the bar")
        XCTAssertLessThanOrEqual(done.frame.maxY, keys.frame.minY + 1, "the bar is behind the keyboard")
        XCTAssertGreaterThan(field.frame.minY, 100, "the line is under the header")
    }

    func testWriting() {
        XCTAssert(app.buttons["plan the kitchen +kitchen"].waitForExistence(timeout: 20))
        picture("1 today")
        let last = app.buttons["send Ana the draft +newsletter"]
        last.tap()
        picture("2 picked")
        last.tap()
        let field = app.textFields["line"]
        XCTAssert(field.waitForExistence(timeout: 5))
        checkInView(field, over: "Done")
        for w in ["one", "two", "three", "four", "five"] {
            app.buttons["Next"].firstMatch.tap()
            XCTAssert(field.waitForExistence(timeout: 5))
            field.typeText(w)
        }
        checkInView(field, over: "Done")
        app.buttons["Under"].firstMatch.tap()
        checkInView(field, over: "Done")
        picture("3 writing")
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(app.buttons["five"].waitForExistence(timeout: 5))
        XCTAssertGreaterThan(app.buttons["five"].frame.minX, app.buttons["four"].frame.minX, "five is under four")
        XCTAssertFalse(app.buttons["…"].exists)
        app.buttons["Undo"].tap()
        app.buttons["Undo"].tap()
        XCTAssertFalse(app.buttons["five"].exists)
    }

    func testAdding() {
        app.buttons["Add a line"].tap()
        let field = app.textFields["new"]
        XCTAssert(field.waitForExistence(timeout: 5))
        field.typeText("buy a washer")
        XCTAssertLessThanOrEqual(field.frame.maxY, app.keyboards.firstMatch.frame.minY)
        picture("4 add")
        app.scrollViews.buttons["plan the kitchen +kitchen"].firstMatch.tap()
        app.buttons["Add"].firstMatch.tap()
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(app.buttons["buy a washer"].waitForExistence(timeout: 5))
        XCTAssertGreaterThan(app.buttons["buy a washer"].frame.minX, app.buttons["return the library books"].frame.minX)
        picture("5 added")
    }

    func testWeekHasWhatTheMacWrote() {
        app.buttons["Week"].tap()
        XCTAssert(app.staticTexts.containing(NSPredicate(format: "label CONTAINS 'order the faucet'")).firstMatch.waitForExistence(timeout: 20)
            || app.buttons.containing(NSPredicate(format: "label CONTAINS 'order the faucet'")).firstMatch.exists)
        picture("6 week")
    }

    func testTree() {
        let kid = app.buttons["measure the counter"]
        XCTAssert(kid.waitForExistence(timeout: 20))
        app.buttons["Hide 4 under it"].firstMatch.tap()
        XCTAssert(kid.waitForNonExistence(timeout: 5))
        app.buttons["Show 4 under it"].firstMatch.tap()
        XCTAssert(kid.waitForExistence(timeout: 5))
        kid.swipeRight()
        kid.tap()
        picture("7 tree")
    }
}
