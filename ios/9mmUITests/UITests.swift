import UIKit
import XCTest

@MainActor
final class UITests: XCTestCase {
    private var app: XCUIApplication!
    private static var warm = false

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
        if !Self.warm { // the first keyboard after the simulator starts takes a while, and drops what's typed until then
            XCTAssert(app.keyboards.firstMatch.waitForExistence(timeout: 30))
            sleep(5)
            Self.warm = true
        }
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
        let field = app.textViews["line"]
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
        let field = app.textViews["line"]
        XCTAssert(field.waitForExistence(timeout: 5))
        checkInView(field, over: "Done")
        write("call mom\n", in: field)
        write("3pm dentist", in: field)
        app.buttons["Done"].firstMatch.tap()
        if !line("3pm dentist").waitForExistence(timeout: 5) { picture("Zz first lines") }
        XCTAssert(line("3pm dentist").exists)
        XCTAssert(app.buttons["Event"].exists, "a time makes it an event")
        picture("B first lines")
        app.buttons["Task"].firstMatch.tap()
        XCTAssert(app.buttons["Finished"].waitForExistence(timeout: 5))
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

    /// The one in front, when the page behind a sheet has the same words.
    private func front(_ how: String, _ words: String) -> XCUIElement? {
        app.buttons.matching(NSPredicate(format: "label \(how) %@", words)).allElementsBoundByIndex.last { $0.isHittable }
    }

    func testAdding() {
        app.buttons["Add a line"].tap()
        let field = app.textViews["new"]
        XCTAssert(field.waitForExistence(timeout: 20))
        write("sweep the garage\n", in: field) // Return adds it, and the keyboard stays for the next one
        write("buy a washer", in: field)
        XCTAssertLessThanOrEqual(field.frame.maxY, app.keyboards.firstMatch.frame.minY)
        picture("4 add")
        front("==", "return the library books")!.tap()
        app.buttons["Add"].firstMatch.tap()
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(line("buy a washer").waitForExistence(timeout: 20))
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
        let field = app.textViews["line"]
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
        sleep(1)
        let hit = front("CONTAINS", "dentist")
        XCTAssertNotNil(hit)
        hit?.tap()
        XCTAssert(app.buttons["Send"].waitForExistence(timeout: 5), "the line is picked on its page")
    }

    func testTree() {
        let kid = app.buttons["measure the counter"]
        XCTAssert(kid.waitForExistence(timeout: 20))
        app.buttons["Hide 4 under it"].firstMatch.tap()
        XCTAssert(kid.waitForNonExistence(timeout: 5))
        app.buttons["Show 4 under it"].firstMatch.tap()
        XCTAssert(kid.waitForExistence(timeout: 5))
        kid.tap()
        app.buttons["Out"].firstMatch.tap()
        XCTAssertEqual(kid.frame.minX, app.buttons["plan the kitchen +kitchen"].frame.minX, accuracy: 2, "it's out")
        app.buttons["Under"].firstMatch.tap()
        XCTAssertGreaterThan(kid.frame.minX, app.buttons["plan the kitchen +kitchen"].frame.minX)
        picture("7 tree")
    }

    /// Every way out of a line keeps its words, and one line's words never go in another.
    func testNothingIsLost() {
        app.buttons["Add a line"].tap()
        let new = app.textViews["new"]
        XCTAssert(new.waitForExistence(timeout: 20))
        write("water the plants", in: new)
        app.buttons["Done"].firstMatch.tap() // without Add
        XCTAssert(line("water the plants").waitForExistence(timeout: 5))
        app.buttons["Add a line"].tap()
        XCTAssert(new.waitForExistence(timeout: 5))
        write("feed the cat", in: new)
        app.staticTexts["Add a line"].firstMatch.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
            .press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.95)))
        picture("I pulled down")
        XCTAssert(line("feed the cat").waitForExistence(timeout: 5))

        let books = app.buttons["return the library books"], dentist = app.buttons["2:00 dentist"]
        books.tap()
        app.buttons["Edit"].firstMatch.tap()
        XCTAssert(app.textViews["line"].waitForExistence(timeout: 5))
        app.buttons["measure the counter"].swipeRight() // while the other one is being written
        XCTAssert(app.buttons["Finished"].firstMatch.waitForExistence(timeout: 5))
        if app.buttons["Done"].firstMatch.exists { app.buttons["Done"].firstMatch.tap() }
        XCTAssert(books.waitForExistence(timeout: 5))
        XCTAssert(app.buttons["measure the counter"].exists)

        dentist.press(forDuration: 1.2)
        app.buttons["Delete"].firstMatch.tap()
        XCTAssert(dentist.waitForNonExistence(timeout: 5))
        picture("J deleted")
        app.buttons["take back"].tap()
        XCTAssert(dentist.waitForExistence(timeout: 5))
    }

    func testLongLine() {
        app.buttons["return the library books"].tap()
        picture("K picked")
        app.buttons["Edit"].firstMatch.tap()
        let field = app.textViews["line"]
        XCTAssert(field.waitForExistence(timeout: 5))
        let was = field.frame.height
        write(" and ask about the one that went missing before the summer", in: field)
        XCTAssertGreaterThan(field.frame.height, was + 15, "it grows")
        XCTAssertLessThanOrEqual(field.frame.maxX, app.frame.maxX)
        checkInView(field, over: "Done")
        picture("L a long line")
        app.buttons["Done"].firstMatch.tap()
        app.buttons["Add a line"].tap()
        let new = app.textViews["new"]
        XCTAssert(new.waitForExistence(timeout: 5))
        write("3pm pick up the paint and ask about a lighter grey for the hall", in: new)
        app.scrollViews.buttons["Tomorrow"].firstMatch.tap()
        picture("M a long line to add")
        XCTAssertLessThanOrEqual(new.frame.maxY, app.keyboards.firstMatch.frame.minY)
        app.buttons["Add"].firstMatch.tap()
        XCTAssert(app.staticTexts["Added to tomorrow"].waitForExistence(timeout: 3))
        picture("N added")
    }

    func testAnotherDay() {
        app.buttons["2:00 dentist"].tap()
        app.buttons["Move"].firstMatch.tap()
        XCTAssert(app.buttons["Another day"].waitForExistence(timeout: 5))
        picture("O move")
        app.buttons["Another day"].tap()
        let next = app.buttons["Next Month"]
        XCTAssert(next.waitForExistence(timeout: 5))
        next.tap()
        sleep(1)
        app.datePickers.buttons.matching(NSPredicate(format: "label CONTAINS '15'")).firstMatch.tap()
        XCTAssert(app.buttons["2:00 dentist"].waitForNonExistence(timeout: 5))
        XCTAssert(app.buttons["take back"].waitForExistence(timeout: 5))
        picture("P moved")
    }

    func testPaste() {
        UIPasteboard.general.string = "milk\neggs\n  brown ones\nbread"
        let books = app.buttons["return the library books"]
        XCTAssert(books.waitForExistence(timeout: 20))
        books.tap()
        app.buttons["Add"].firstMatch.tap()
        let field = app.textViews["line"]
        XCTAssert(field.waitForExistence(timeout: 5))
        sleep(1)
        field.press(forDuration: 1.3)
        let paste = app.menuItems["Paste"].firstMatch
        if !paste.waitForExistence(timeout: 5) { field.tap() }
        XCTAssert(paste.waitForExistence(timeout: 5))
        paste.tap()
        XCTAssert(line("bread").waitForExistence(timeout: 5))
        XCTAssertGreaterThan(line("milk").frame.minX, books.frame.minX)
        XCTAssertGreaterThan(line("brown ones").frame.minX, line("eggs").frame.minX)
        picture("Q pasted")
        app.buttons["take back"].tap()
        XCTAssert(line("bread").waitForNonExistence(timeout: 5))
    }

    /// Ticking, changing and moving without leaving the week.
    func testWorkingInTheWeek() {
        app.buttons["Week"].tap()
        let books = app.buttons["return the library books"]
        XCTAssert(books.waitForExistence(timeout: 20))
        app.buttons["Task"].firstMatch.tap()
        XCTAssert(app.buttons["Finished"].waitForExistence(timeout: 5))
        let dentist = app.buttons["2:00 dentist"]
        dentist.tap()
        picture("R week picked")
        app.buttons["Edit"].firstMatch.tap()
        let field = app.textViews["line"]
        XCTAssert(field.waitForExistence(timeout: 5))
        write(" and the bill", in: field)
        checkInView(field, over: "Done")
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(line("2:00 dentist and the bill").waitForExistence(timeout: 5))
        app.buttons["Undo"].firstMatch.tap()
        XCTAssert(dentist.waitForExistence(timeout: 5))
        dentist.tap()
        app.buttons["Open"].firstMatch.tap()
        XCTAssert(app.buttons["Under"].waitForExistence(timeout: 5), "on its own page")
    }

    func testProjectPage() {
        app.buttons["More"].tap()
        app.buttons["Find a line"].tap()
        XCTAssert(app.buttons["+kitchen"].waitForExistence(timeout: 20))
        app.buttons["+kitchen"].tap()
        let add = app.buttons["Add to +kitchen"]
        XCTAssert(add.waitForExistence(timeout: 5))
        add.tap()
        let field = app.textViews["gather"]
        XCTAssert(field.waitForExistence(timeout: 5))
        write("call the plumber\n", in: field)
        XCTAssert(line("call the plumber +kitchen").waitForExistence(timeout: 5))
        write("paint", in: field)
        let done = app.buttons.matching(NSPredicate(format: "label == 'Done'"))
        done.element(boundBy: done.count - 1).tap() // the one over the keyboard; the other one closes Find
        // today's page is behind Find, with the same line on it
        XCTAssert(wait { front("==[c]", "paint +kitchen") != nil })
        front("==[c]", "paint +kitchen")?.tap()
        picture("S project")
        XCTAssert(app.buttons["Open"].exists, "still in Find")
        app.buttons["Move"].firstMatch.tap()
        app.buttons["Tomorrow"].firstMatch.tap()
        XCTAssert(app.buttons["take back"].waitForExistence(timeout: 5))
        XCTAssert(wait { front("==[c]", "paint +kitchen") != nil }, "it's on another day, and still in the project")
    }

    func testFindsEverywhere() {
        XCTAssert(app.buttons["return the library books"].waitForExistence(timeout: 20))
        app.buttons["return the library books"].press(forDuration: 1.2)
        app.buttons["Delete"].firstMatch.tap()
        app.buttons["More"].tap()
        app.buttons["Find a line"].tap()
        let field = app.textFields["find"]
        XCTAssert(field.waitForExistence(timeout: 5))
        write("library", in: field)
        let back = app.buttons["Bring back"]
        XCTAssert(back.waitForExistence(timeout: 5))
        picture("T deleted, found")
        back.tap()
        XCTAssert(line("return the library books").waitForExistence(timeout: 5))
        app.buttons["Clear"].tap()
        write("stove", in: field)
        let stove = app.buttons.matching(NSPredicate(format: "label CONTAINS 'stove'")).firstMatch
        XCTAssert(stove.waitForExistence(timeout: 5))
        stove.tap()
        XCTAssert(app.buttons["To today"].waitForExistence(timeout: 5), "it's picked on the scrap sheet")
    }

    /// Right finishes, left sends it to tomorrow, and one press takes either back.
    func testSwipes() {
        let books = app.buttons["return the library books"], dentist = app.buttons["2:00 dentist"], keys = app.buttons["Sam: the spare keys"]
        XCTAssert(books.waitForExistence(timeout: 20))
        let finished = app.buttons.matching(identifier: "Finished"), was = finished.count
        books.swipeRight()
        XCTAssert(wait { finished.count == was + 1 }, "it's finished")
        picture("Sa finished")
        books.swipeRight()
        XCTAssert(wait { finished.count == was }, "and open again")
        // not far enough, and nothing happens
        let from = books.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.5))
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 55, dy: 0)), withVelocity: .slow, thenHoldForDuration: 0.4)
        sleep(1)
        XCTAssertEqual(finished.count, was)
        XCTAssertFalse(app.buttons["Edit"].exists, "a swipe isn't a tap")
        dentist.swipeRight() // there's nothing to finish about an event
        sleep(1)
        XCTAssertEqual(finished.count, was)
        keys.swipeRight()
        XCTAssert(wait { finished.count == was + 1 }, "what was waiting is done")
        app.buttons["Undo"].firstMatch.tap()
        XCTAssert(wait { finished.count == was })

        books.swipeLeft()
        XCTAssert(books.waitForNonExistence(timeout: 5))
        XCTAssert(app.staticTexts["Moved to tomorrow"].exists)
        picture("Sb moved to tomorrow")
        app.buttons["take back"].tap()
        XCTAssert(books.waitForExistence(timeout: 5))
        books.swipeLeft()
        XCTAssert(books.waitForNonExistence(timeout: 5))
        app.buttons["plan the kitchen +kitchen"].swipeLeft() // with what's under it
        XCTAssert(app.buttons["measure the counter"].waitForNonExistence(timeout: 5))
        app.buttons["The day after"].tap()
        XCTAssert(books.waitForExistence(timeout: 5))
        XCTAssert(app.buttons["measure the counter"].exists)
        // up and down still scrolls, and moves nothing
        app.swipeUp()
        app.swipeDown()
        XCTAssert(books.exists)
        app.buttons["Week"].tap()
        XCTAssert(books.waitForExistence(timeout: 5))
        books.swipeRight()
        XCTAssert(wait { app.buttons.matching(identifier: "Finished").count > 0 }, "in the week too")
    }

    private func wait(_ so: () -> Bool) -> Bool {
        for _ in 0..<50 {
            if so() { return true }
            usleep(100_000)
        }
        return false
    }

    /// By the arrows, by the empty paper, by the date and by the edge, and back again when it's let go too early.
    func testTurning() {
        let blank = app.buttons["Write a line"], today = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'Today,'")).firstMatch
        let tomorrow = app.staticTexts["Tomorrow"], yesterday = app.staticTexts["Yesterday"]
        XCTAssert(today.waitForExistence(timeout: 20))
        app.buttons["The day after"].tap()
        XCTAssert(tomorrow.waitForExistence(timeout: 5))
        picture("Ta tomorrow")
        blank.swipeRight()
        XCTAssert(today.waitForExistence(timeout: 5))
        blank.swipeRight()
        XCTAssert(yesterday.waitForExistence(timeout: 5))
        blank.swipeLeft()
        XCTAssert(today.waitForExistence(timeout: 5))
        let from = blank.coordinate(withNormalizedOffset: CGVector(dx: 0.8, dy: 0.3))
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: -60, dy: 0)), withVelocity: .slow, thenHoldForDuration: 0.5)
        sleep(1)
        XCTAssert(today.exists, "it falls back")
        XCTAssertFalse(app.textViews["line"].exists, "turning isn't a tap")
        today.swipeLeft()
        XCTAssert(tomorrow.waitForExistence(timeout: 5))
        tomorrow.swipeRight()
        XCTAssert(today.waitForExistence(timeout: 5))
        let edge = app.coordinate(withNormalizedOffset: CGVector(dx: 0.985, dy: 0.3)) // on a line, but at the edge
        edge.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.2, dy: 0.3)))
        XCTAssert(tomorrow.waitForExistence(timeout: 5))
        for _ in 0..<3 { app.buttons["The day before"].tap() } // faster than the paper
        XCTAssert(wait { !tomorrow.exists && !today.exists && !yesterday.exists }, "two days ago")
        app.buttons["Today"].tap()
        XCTAssert(today.waitForExistence(timeout: 5))
        XCTAssert(app.buttons["return the library books"].exists)
        app.buttons["Week"].tap()
        app.buttons["The week after"].tap()
        XCTAssert(app.staticTexts["Next week"].waitForExistence(timeout: 5))
        open("-demo", "-motion")
        sleep(3)
        picture("Tb moving")
        open("-demo", "-motion", "-dark")
        sleep(3)
        picture("Tc moving, dark")
    }

    func testMonth() {
        let books = app.buttons["return the library books"]
        XCTAssert(books.waitForExistence(timeout: 20))
        let name = Date.now.formatted(.dateTime.month(.wide)), day = Date.now.formatted(.dateTime.weekday(.wide).month(.wide).day())
        open("-demo", "-felt")
        XCTAssert(books.waitForExistence(timeout: 20))
        app.pinch(withScale: 0.35, velocity: -1.5)
        if !app.staticTexts[name].waitForExistence(timeout: 5) {
            picture("Mx app")
            app.scrollViews.firstMatch.pinch(withScale: 0.35, velocity: -1.5)
            sleep(2)
            picture("My page")
            app.buttons["2:00 dentist"].pinch(withScale: 0.35, velocity: -1)
            sleep(2)
            picture("Mz line")
        }
        XCTAssert(app.staticTexts[name].waitForExistence(timeout: 8), "the month")
        sleep(1)
        picture("Ma month")
        app.buttons["The month after"].tap()
        XCTAssert(app.staticTexts[name].waitForNonExistence(timeout: 5))
        app.buttons["The month before"].tap()
        XCTAssert(app.staticTexts[name].waitForExistence(timeout: 5))
        app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", day)).firstMatch.tap()
        XCTAssert(books.waitForExistence(timeout: 5))
        app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'Today,'")).firstMatch.tap()
        XCTAssert(app.staticTexts[name].waitForExistence(timeout: 5), "a tap on the date")
        app.buttons["Today"].tap()
        XCTAssert(books.waitForExistence(timeout: 5))
        open("-demo", "-dark")
        app.buttons["More"].tap()
        app.buttons["The month"].tap()
        XCTAssert(app.staticTexts[name].waitForExistence(timeout: 8))
        sleep(1)
        picture("Mb month, dark")
    }

    /// The page is drawn by the app, in a hand that comes with iOS.
    func testPaper() {
        open("-demo", "-paper")
        app.buttons["Add a line"].tap()
        app.buttons["Read a page"].tap()
        let add = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Add ' AND label ENDSWITH 'lines'")).firstMatch
        let got = add.waitForExistence(timeout: 90)
        picture("Pa read")
        XCTAssert(got, "it read something")
        XCTAssertEqual(add.label, "Add 7 lines")
        add.tap()
        XCTAssert(app.staticTexts["7 lines added to today"].waitForExistence(timeout: 5))
        let paint = line("buy lighter grey paint")
        for _ in 0..<4 where !paint.exists { app.swipeUp() }
        picture("Pb on the page")
        XCTAssert(paint.exists)
        app.buttons["Undo"].firstMatch.tap()
        XCTAssert(paint.waitForNonExistence(timeout: 5), "one undo for all of it")
        open("-demo")
        app.buttons["More"].tap()
        app.buttons["Read a page"].tap()
        XCTAssert(app.buttons["Choose a photo"].waitForExistence(timeout: 5))
        picture("Pc start")
    }

    func testThirdTimeAround() {
        open("-demo", "-old")
        let circle = app.buttons["Moved 3 times. Do it, shelve it or cross it out"], garage = app.buttons["clean the garage"]
        XCTAssert(circle.waitForExistence(timeout: 20))
        picture("U circle")
        circle.tap()
        XCTAssert(app.buttons["Do it"].waitForExistence(timeout: 5))
        picture("Ub three ways")
        app.buttons["Do it"].tap()
        XCTAssert(circle.waitForNonExistence(timeout: 5))
        XCTAssert(garage.exists)
        app.buttons["take back"].tap()
        XCTAssert(circle.waitForExistence(timeout: 5))
        circle.tap()
        app.buttons["Cross out"].tap()
        XCTAssert(garage.waitForNonExistence(timeout: 5))
        app.buttons["take back"].tap()
        XCTAssert(circle.waitForExistence(timeout: 5))
        circle.tap()
        app.buttons["Shelve"].tap()
        XCTAssert(garage.waitForNonExistence(timeout: 5))
        app.buttons["Scrap"].tap()
        let shelf = app.buttons.matching(NSPredicate(format: "label CONTAINS 'clean the garage'")).firstMatch
        XCTAssert(shelf.waitForExistence(timeout: 5))
        picture("Uc shelved")
        shelf.tap()
        app.buttons["To today"].tap()
        app.buttons["Today"].tap()
        XCTAssert(garage.waitForExistence(timeout: 5), "and back")
        XCTAssertFalse(circle.exists)
    }

    func testRepeats() {
        app.buttons["Add a line"].tap()
        let field = app.textViews["new"]
        XCTAssert(field.waitForExistence(timeout: 20))
        write("take out the trash", in: field)
        let days = app.scrollViews.containing(.button, identifier: "Tomorrow").firstMatch
        let repeats = app.buttons["Repeats"]
        for _ in 0..<6 where !repeats.isHittable { days.swipeLeft() }
        repeats.tap()
        XCTAssert(app.buttons["Every day"].waitForExistence(timeout: 5))
        app.buttons["Monday"].tap()
        app.buttons["Thursday"].tap()
        picture("V how often")
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(app.buttons["Every Monday and Thursday"].waitForExistence(timeout: 5))
        picture("W repeats")
        app.buttons["Add"].firstMatch.tap()
        app.buttons["Done"].firstMatch.tap()
        app.buttons["More"].tap()
        app.buttons["What repeats"].tap()
        XCTAssert(app.staticTexts["every Monday and Thursday"].waitForExistence(timeout: 5))
        picture("X what repeats")
        app.buttons["Stop take out the trash"].tap()
        XCTAssert(app.staticTexts["every Monday and Thursday"].waitForNonExistence(timeout: 5))
    }

    /// Every icon goes on the Home Screen, and the first one comes back at the end.
    func testIcons() {
        let home = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        func wear(_ name: String) {
            let b = app.buttons[name]
            XCTAssert(b.waitForExistence(timeout: 5), name)
            b.tap()
            let ok = home.alerts.buttons.firstMatch // iOS says that the icon changed
            XCTAssert(ok.waitForExistence(timeout: 15), "iOS didn't change it to \(name)")
            ok.tap()
            XCTAssert(app.staticTexts["That didn't work. Try it again."].waitForNonExistence(timeout: 1))
            let on = XCTNSPredicateExpectation(predicate: NSPredicate(format: "isSelected == true"), object: b)
            XCTAssertEqual(XCTWaiter.wait(for: [on], timeout: 5), .completed, "\(name) isn't the one that's marked")
        }
        app.buttons["More"].tap()
        app.buttons["App icon"].tap()
        XCTAssert(app.buttons["Loaded"].waitForExistence(timeout: 10))
        XCTAssert(app.buttons["Loaded"].isSelected)
        sleep(1)
        picture("Za icons")
        for name in ["Headstamp", "Primer", "Struck", "List of rounds", "Nine holes", "Nine", "List", "Millimeters", "Page", "Nine dots", "Pen"] {
            wear(name)
        }
        picture("Zb the pen is on")
        XCUIDevice.shared.press(.home)
        sleep(2)
        picture("Zc on the Home Screen")
        app.activate()
        wear("Loaded")
        XCUIDevice.shared.press(.home)
        sleep(2)
        picture("Zd Loaded again")
    }

    /// The Lock Screen's widget can't be put there by a test, so this looks at how it's drawn, and at where a tap goes.
    func testLockScreen() {
        open("-glance")
        XCTAssert(app.staticTexts.firstMatch.waitForExistence(timeout: 20) || app.otherElements.firstMatch.exists)
        picture("Y lock screen")
        open("-demo")
        XCTAssert(app.buttons["2:00 dentist"].waitForExistence(timeout: 20))
        app.open(URL(string: "ninemm://write")!)
        write("from the lock screen", in: app.textViews["new"])
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(line("from the lock screen").waitForExistence(timeout: 5))
    }
}
