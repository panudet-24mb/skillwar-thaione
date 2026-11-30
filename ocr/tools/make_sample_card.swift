// Draws a fake ID card front (made-up data) to a PNG, for smoke-testing the OCR service.
// Usage: swift tools/make_sample_card.swift <out.png> <13-digit number spaced> <thai name> <english first> <english last>
import AppKit

let a = CommandLine.arguments
let out = a[1], number = a[2], thai = a[3], enFirst = a[4], enLast = a[5]
let size = NSSize(width: 1400, height: 882)
let img = NSImage(size: size)
img.lockFocus()
NSColor(calibratedRed: 0.85, green: 0.92, blue: 0.98, alpha: 1).setFill()
NSRect(origin: .zero, size: size).fill()
func draw(_ s: String, _ x: CGFloat, _ y: CGFloat, _ pt: CGFloat) {
    let font = NSFont(name: "Thonburi", size: pt) ?? NSFont.systemFont(ofSize: pt)
    (s as NSString).draw(at: NSPoint(x: x, y: size.height - y - pt * 1.3),
                         withAttributes: [.font: font, .foregroundColor: NSColor.black])
}
draw("บัตรประจำตัวประชาชน Thai National ID Card", 60, 40, 46)
draw("เลขประจำตัวประชาชน Identification Number  " + number, 60, 140, 40)
draw("ชื่อตัวและชื่อสกุล " + thai, 60, 250, 46)
draw("Name " + enFirst, 60, 340, 42)
draw("Last name " + enLast, 60, 420, 42)
draw("เกิดวันที่ 1 ม.ค. 2530", 60, 510, 38)
img.unlockFocus()
let rep = NSBitmapImageRep(data: img.tiffRepresentation!)!
try! rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: out))
print("wrote \(out)")
