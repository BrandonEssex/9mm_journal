import SwiftUI

/// One line being written. It grows as the words need more rows, Return goes on to the next line with the keyboard still
/// up, and a list that's pasted is handed over whole.
struct Field: UIViewRepresentable {
    @Binding var text: String
    let name: String, id: String
    var hint = ""
    var style = UIFont.TextStyle.body
    var key = UIReturnKeyType.next
    /// Several rows from another app.
    var pasted: ((String) -> Void)?
    let entered: () -> Void

    final class Box: UITextView {
        let hint = UILabel()

        override func didMoveToWindow() {
            super.didMoveToWindow()
            guard window != nil else { return }
            becomeFirstResponder()
            // in a sheet that's still coming up the first try can be too early
            DispatchQueue.main.async { [weak self] in
                if let self, self.window != nil, !self.isFirstResponder { self.becomeFirstResponder() }
            }
        }

        override func layoutSubviews() {
            super.layoutSubviews()
            hint.frame = CGRect(x: 2, y: textContainerInset.top, width: bounds.width - 2, height: hint.intrinsicContentSize.height)
        }
    }

    @MainActor
    final class Hands: NSObject, UITextViewDelegate {
        var field: Field
        init(_ f: Field) { field = f }

        func textViewDidChange(_ box: UITextView) {
            (box as? Box)?.hint.isHidden = !box.text.isEmpty
            field.text = box.text
        }

        func textView(_ box: UITextView, shouldChangeTextIn range: NSRange, replacementText new: String) -> Bool {
            if new == "\n" {
                field.entered()
                return false
            }
            guard new.contains(where: \.isNewline) else { return true }
            let rows = new.split(whereSeparator: \.isNewline).filter { !$0.allSatisfy(\.isWhitespace) }
            if rows.count > 1, let pasted = field.pasted {
                DispatchQueue.main.async { pasted(new) }
            } else if let at = box.selectedTextRange {
                box.replace(at, withText: rows.map { $0.trimmingCharacters(in: .whitespaces) }.joined(separator: " "))
                textViewDidChange(box)
            }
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
        box.backgroundColor = .clear
        box.isScrollEnabled = false
        box.textContainerInset = UIEdgeInsets(top: 6, left: 0, bottom: 6, right: 0)
        box.textContainer.lineFragmentPadding = 0
        box.returnKeyType = key
        box.accessibilityLabel = name
        box.accessibilityIdentifier = id
        box.hint.text = hint
        box.hint.font = box.font
        box.hint.adjustsFontForContentSizeCategory = true
        box.hint.textColor = UIColor(Color.soft)
        box.hint.isAccessibilityElement = false
        box.addSubview(box.hint)
        box.delegate = context.coordinator
        return box
    }

    func updateUIView(_ box: Box, context: Context) {
        context.coordinator.field = self
        if box.text != text, box.markedTextRange == nil { box.text = text }
        box.hint.isHidden = !box.text.isEmpty
        box.invalidateIntrinsicContentSize()
    }

    /// As wide as there's room for, and as high as the words need.
    func sizeThatFits(_ size: ProposedViewSize, uiView box: Box, context: Context) -> CGSize? {
        guard let w = size.width, w > 0, w < .infinity else { return nil }
        return CGSize(width: w, height: box.sizeThatFits(CGSize(width: w, height: .greatestFiniteMagnitude)).height)
    }
}
