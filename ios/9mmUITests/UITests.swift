import XCTest

@MainActor
final class UITests: XCTestCase {
    private var app: XCUIApplication!

    override func setUp() async throws {
        continueAfterFailure = false
        app = XCUIApplication()
        open("-demo")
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

    /// Waits until what's typed would go in this field, and types it.
    private func write(_ words: String, in field: XCUIElement) {
        let on = XCTNSPredicateExpectation(predicate: NSPredicate(format: "hasKeyboardFocus == true"), object: field)
        let got = XCTWaiter.wait(for: [on], timeout: 15)
        if got != .completed { picture("Z no keyboard for \(words.prefix(12))") }
        XCTAssertEqual(got, .completed, "the keyboard isn't on the line for \(words)")
        field.typeText(words)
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
            write(w, in: field)
        }
        checkInView(field, over: "Done")
        app.buttons["Under"].firstMatch.tap()
        checkInView(field, over: "Done")
        picture("3 writing")
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(line("five").waitForExistence(timeout: 5))
        XCTAssertGreaterThan(line("five").frame.minX, line("four").frame.minX, "five is under four")
        XCTAssertFalse(app.buttons["…"].exists)
        app.buttons["Undo"].tap()
        app.buttons["Undo"].tap()
        XCTAssertFalse(line("five").exists)
    }

    /// Someone who has never seen it: open, write, tick off, and find out more.
    func testFirstNote() {
        open("-new")
        let start = app.buttons["Write your first line"]
        XCTAssert(start.waitForExistence(timeout: 20))
        picture("A first page")
        start.tap()
        let field = app.textFields["line"]
        XCTAssert(field.waitForExistence(timeout: 5))
        checkInView(field, over: "Done")
        write("call mom\n", in: field)
        write("3pm dentist", in: field)
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(line("3pm dentist").waitForExistence(timeout: 5))
        XCTAssert(app.buttons["Event"].exists, "a time makes it an event")
        picture("B first lines")
        app.buttons["Task"].firstMatch.tap()
        XCTAssert(app.buttons["Not done"].waitForExistence(timeout: 5))
        app.buttons["Write a line"].tap()
        XCTAssert(field.waitForExistence(timeout: 5))
        app.buttons["Under"].firstMatch.tap()
        write("bring the forms", in: field)
        app.buttons["Done"].firstMatch.tap()
        XCTAssertGreaterThan(line("bring the forms").frame.minX, line("3pm dentist").frame.minX)
        app.buttons["More"].tap()
        app.buttons["How it works"].tap()
        XCTAssert(app.staticTexts["Where your pages are"].waitForExistence(timeout: 5))
        picture("C how it works")
        app.buttons["Done"].firstMatch.tap()
        app.buttons["The day after"].tap()
        XCTAssert(app.staticTexts["Tomorrow"].waitForExistence(timeout: 5))
        picture("D tomorrow")
        app.buttons["Week"].tap()
        app.buttons["The week before"].tap()
        XCTAssert(app.staticTexts["Last week"].waitForExistence(timeout: 5))
    }

    /// A line by its words, whichever case the keyboard gave them.
    private func line(_ words: String) -> XCUIElement {
        app.buttons.matching(NSPredicate(format: "label ==[c] %@", words)).firstMatch
    }

    func testAdding() {
        app.buttons["Add a line"].tap()
        let field = app.textFields["new"]
        XCTAssert(field.waitForExistence(timeout: 5))
        write("sweep the garage\n", in: field) // Return adds it, and the keyboard stays for the next one
        write("buy a washer", in: field)
        XCTAssertLessThanOrEqual(field.frame.maxY, app.keyboards.firstMatch.frame.minY)
        picture("4 add")
        app.scrollViews.buttons["return the library books"].firstMatch.tap()
        app.buttons["Add"].firstMatch.tap()
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(line("buy a washer").waitForExistence(timeout: 5))
        XCTAssert(line("sweep the garage").exists)
        XCTAssertGreaterThan(line("buy a washer").frame.minX, app.buttons["return the library books"].frame.minX)
        picture("5 added")
    }

    func testWeekHasWhatTheMacWrote() {
        app.buttons["Week"].tap()
        XCTAssert(app.staticTexts.containing(NSPredicate(format: "label CONTAINS 'order the faucet'")).firstMatch.waitForExistence(timeout: 20)
            || app.buttons.containing(NSPredicate(format: "label CONTAINS 'order the faucet'")).firstMatch.exists)
        picture("6 week")
    }

    /// Dark, and with the large text that some people read with.
    func testDarkAndLarge() {
        open("-demo", "-dark", "-UIPreferredContentSizeCategoryName", "UICTContentSizeCategoryAccessibilityL")
        let books = app.buttons["return the library books"]
        XCTAssert(books.waitForExistence(timeout: 20))
        picture("F large and dark")
        app.buttons["Scrap"].tap()
        picture("I large scrap")
        app.buttons["Today"].tap()
        books.tap()
        books.tap()
        let field = app.textFields["line"]
        XCTAssert(field.waitForExistence(timeout: 5))
        checkInView(field, over: "Done")
        picture("G large, writing")
        app.buttons["Done"].firstMatch.tap()
        open("-new", "-UIPreferredContentSizeCategoryName", "UICTContentSizeCategoryAccessibilityL")
        XCTAssert(app.buttons["Write your first line"].waitForExistence(timeout: 20))
        picture("H large first page")
    }

    func testScrap() {
        app.buttons["Scrap"].tap()
        let stove = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'who can lift'")).firstMatch
        XCTAssert(stove.waitForExistence(timeout: 20))
        picture("8 scrap")
        let was = stove.frame
        stove.press(forDuration: 0.05, thenDragTo: app.otherElements["sheet"].exists ? app.otherElements["sheet"] : app.images.firstMatch)
        XCTAssertNotEqual(stove.frame.minY, was.minY, "it moves")
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.2, dy: 0.62)).tap() // puts down what was picked
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.2, dy: 0.62)).tap()
        let field = app.descendants(matching: .any)["scrap"].firstMatch
        XCTAssert(field.waitForExistence(timeout: 5))
        write("one story\n+newsletter", in: field)
        checkInView(field, over: "Done")
        picture("9 writing on it")
        app.buttons["Done"].firstMatch.tap()
        let new = app.buttons.matching(NSPredicate(format: "label CONTAINS[c] 'one story'")).firstMatch
        XCTAssert(new.waitForExistence(timeout: 5))
        new.tap()
        app.buttons["To today"].tap()
        app.buttons["Today"].tap()
        XCTAssert(line("one story").waitForExistence(timeout: 5))
    }

    func testFind() {
        app.buttons["More"].tap()
        app.buttons["Find a line"].tap()
        XCTAssert(app.buttons["+kitchen"].waitForExistence(timeout: 20))
        app.buttons["+kitchen"].tap()
        let faucet = app.buttons.containing(NSPredicate(format: "label CONTAINS 'plan the kitchen'"))
        XCTAssert(faucet.firstMatch.waitForExistence(timeout: 5))
        picture("E find")
        let field = app.textFields["find"]
        field.tap()
        app.buttons["Clear"].tap()
        write("dentist", in: field)
        let hit = app.scrollViews.buttons.containing(NSPredicate(format: "label CONTAINS 'dentist'")).firstMatch
        XCTAssert(hit.waitForExistence(timeout: 5))
        hit.tap()
        XCTAssert(app.buttons["Send"].waitForExistence(timeout: 5), "the line is picked on its page")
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
