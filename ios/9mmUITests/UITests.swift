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
        XCTAssert(line("3pm dentist").waitForExistence(timeout: 5))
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

    func testAdding() {
        app.buttons["Add a line"].tap()
        let field = app.textViews["new"]
        XCTAssert(field.waitForExistence(timeout: 20))
        write("sweep the garage\n", in: field) // Return adds it, and the keyboard stays for the next one
        write("buy a washer", in: field)
        XCTAssertLessThanOrEqual(field.frame.maxY, app.keyboards.firstMatch.frame.minY)
        picture("4 add")
        app.scrollViews.buttons["return the library books"].firstMatch.tap()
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
        app.buttons["measure the counter"].swipeLeft() // while it's being written
        app.buttons["Out"].firstMatch.tap()
        app.buttons["Done"].firstMatch.tap()
        XCTAssert(books.waitForExistence(timeout: 5))
        XCTAssert(app.buttons["measure the counter"].exists)

        app.swipeDown()
        dentist.swipeLeft(velocity: .fast)
        XCTAssert(dentist.exists, "a long swipe doesn't delete")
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
        let paint = app.scrollViews.buttons.matching(NSPredicate(format: "label ==[c] 'paint +kitchen'")).firstMatch
        XCTAssert(paint.waitForExistence(timeout: 5))
        paint.tap()
        picture("S project")
        XCTAssert(app.buttons["Open"].exists, "still in Find")
        app.buttons["Move"].firstMatch.tap()
        app.buttons["Tomorrow"].firstMatch.tap()
        XCTAssert(app.buttons["take back"].waitForExistence(timeout: 5))
        XCTAssert(paint.exists, "it's on another day, and still in the project")
    }

    func testFindsEverywhere() {
        app.buttons["return the library books"].swipeLeft()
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

    func testKeepOrLetGo() {
        open("-demo", "-old")
        let days = app.buttons["3 days. Keep it, or let it go"]
        XCTAssert(days.waitForExistence(timeout: 20))
        days.tap()
        picture("U three days")
        app.buttons["Keep"].tap()
        XCTAssert(days.waitForNonExistence(timeout: 5))
        XCTAssert(app.buttons["clean the garage"].exists)
        app.buttons["Undo"].firstMatch.tap()
        days.tap()
        app.buttons["Let go"].tap()
        XCTAssert(app.buttons["clean the garage"].waitForNonExistence(timeout: 5))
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
