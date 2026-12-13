import Foundation
import CryptoKit
import Security

// PC（tools/switch-window の remote_core.go）と同じ決まり。変えるときは両方を同じに。
enum Proto {
    static let ntfy = "https://ntfy.sh"

    static func norm(_ code: String) -> String {
        code.uppercased().replacingOccurrences(of: "-", with: "").replacingOccurrences(of: " ", with: "").replacingOccurrences(of: "　", with: "")
    }

    static func topic(_ code: String, _ which: String) -> String {
        let h = SHA256.hash(data: Data("claude-hands-topic-v1\n\(which)\n\(norm(code))".utf8))
        return "chr-" + String(h.map { String(format: "%02x", $0) }.joined().prefix(24))
    }

    static func key(_ code: String) -> SymmetricKey {
        SymmetricKey(data: Data(SHA256.hash(data: Data("claude-hands-remote-v1\n\(norm(code))".utf8))))
    }

    static func seal(_ code: String, _ obj: [String: Any]) -> String? {
        guard let pt = try? JSONSerialization.data(withJSONObject: obj),
              let box = try? AES.GCM.seal(pt, using: key(code)), let c = box.combined else { return nil }
        return c.base64EncodedString()
    }

    static func open(_ code: String, _ s: String) -> [String: Any]? {
        guard let d = Data(base64Encoded: s.trimmingCharacters(in: .whitespacesAndNewlines)),
              let box = try? AES.GCM.SealedBox(combined: d),
              let pt = try? AES.GCM.open(box, using: key(code)),
              let o = try? JSONSerialization.jsonObject(with: pt) as? [String: Any] else { return nil }
        return o
    }

    // 署名する文（remote_core.go の signText と同じ）
    static func answerText(id: String, kind: String, answer: String, at: Int64) -> String {
        ["claude-hands-phone-v1", "answer", id, kind, answer, String(at)].joined(separator: "\n")
    }
    static func cmdText(cmd: String, arg: String, n: String, at: Int64) -> String {
        ["claude-hands-phone-v1", "cmd", cmd, arg, n, String(at)].joined(separator: "\n")
    }
    static func pairText(pub: String, at: Int64) -> String {
        ["claude-hands-phone-v1", "pair", pub, String(at)].joined(separator: "\n")
    }

    static func nowMs() -> Int64 { Int64(Date().timeIntervalSince1970 * 1000) }

    static func nonce() -> String {
        var b = [UInt8](repeating: 0, count: 9)
        _ = SecRandomCopyBytes(kSecRandomDefault, b.count, &b)
        return Data(b).base64EncodedString().replacingOccurrences(of: "+", with: "-").replacingOccurrences(of: "/", with: "_").replacingOccurrences(of: "=", with: "")
    }
}

// つなぐコード：キーチェーンに置く（この端末だけ・ロックを一度解いたあと読める）
enum CodeStore {
    static let account = "io.github.iwataka793.handskey.code"

    static func load() -> String? {
        let q: [String: Any] = [kSecClass as String: kSecClassGenericPassword, kSecAttrAccount as String: account, kSecReturnData as String: true]
        var item: CFTypeRef?
        guard SecItemCopyMatching(q as CFDictionary, &item) == errSecSuccess, let d = item as? Data else { return nil }
        return String(data: d, encoding: .utf8)
    }

    static func save(_ code: String) {
        let q: [String: Any] = [kSecClass as String: kSecClassGenericPassword, kSecAttrAccount as String: account]
        SecItemDelete(q as CFDictionary)
        var a = q
        a[kSecValueData as String] = Data(code.utf8)
        a[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        SecItemAdd(a as CFDictionary, nil)
    }

    static func clear() {
        SecItemDelete([kSecClass as String: kSecClassGenericPassword, kSecAttrAccount as String: account] as CFDictionary)
    }
}

// 記録：Documents/handskey.log（PC から読んで確かめる。合言葉・署名は書かない）
enum Log {
    static let url: URL = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0].appendingPathComponent("handskey.log")
    static let q = DispatchQueue(label: "handskey.log")

    static func w(_ s: String) {
        let line = "\(ISO8601DateFormatter().string(from: Date())) \(s)\n"
        NSLog("HANDSKEY %@", s)
        q.async {
            if let h = try? FileHandle(forWritingTo: url) {
                h.seekToEndOfFile()
                h.write(Data(line.utf8))
                try? h.close()
            } else {
                try? Data(line.utf8).write(to: url)
            }
            if let attrs = try? FileManager.default.attributesOfItem(atPath: url.path), let size = attrs[.size] as? Int, size > 512_000 {
                if let d = try? Data(contentsOf: url) { try? d.suffix(256_000).write(to: url) }
            }
        }
    }
}
