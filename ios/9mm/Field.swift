import SwiftUI

/// One line being written. SwiftUI's own field lets go of the keyboard on Return; this one keeps it, so a list can be
/// written without the keyboard going down and up between lines.
struct Field: UIViewRepresentable {
    @Binding var text: String
    let name: String, id: String
    var hint = ""
    var style = UIFont.TextStyle.body
    var key = UIReturnKeyType.next
    let entered: () -> Void

    final class Box: UITextField {
        override func didMoveToWindow() {
            super.didMoveToWindow()
            guard window != nil else { return }
            becomeFirstResponder()
            // in a sheet that's still coming up the first try can be too early
            DispatchQueue.main.async { [weak self] in
                if let self, self.window != nil, !self.isFirstResponder { self.becomeFirstResponder() }
            }
        }
    }

    @MainActor
    final class Hands: NSObject, UITextFieldDelegate {
        var field: Field
        init(_ f: Field) { field = f }

        @objc func changed(_ box: UITextField) { field.text = box.text ?? "" }

        func textFieldShouldReturn(_ box: UITextField) -> Bool {
            field.entered()
            return false
        }
    }

    func makeCoordinator() -> Hands { Hands(self) }

    func makeUIView(context: Context) -> Box {
        let box = Box()
        box.font = .preferredFont(forTextStyle: style)
        box.adjustsFontForContentSizeCategory = true
        box.textColor = UIColor(Color.ink)
        box.tintColor = UIColor(Color.act)
        box.returnKeyType = key
        box.attributedPlaceholder = NSAttributedString(string: hint, attributes: [.foregroundColor: UIColor(Color.soft)])
        box.accessibilityLabel = name
        box.accessibilityIdentifier = id
        box.delegate = context.coordinator
        box.addTarget(context.coordinator, action: #selector(Hands.changed), for: .editingChanged)
        box.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
        box.setContentHuggingPriority(.defaultLow, for: .horizontal)
        return box
    }

    func updateUIView(_ box: Box, context: Context) {
        context.coordinator.field = self
        if box.text != text, box.markedTextRange == nil { box.text = text }
    }
}
