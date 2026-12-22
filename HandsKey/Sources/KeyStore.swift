import Foundation
import Security
import CryptoKit
import LocalAuthentication

// 鍵：Secure Enclave の P-256。秘密の鍵はチップの外に出ない。署名のたびに Face ID（biometryCurrentSet）。

enum KeyStore {
    static let tag = "io.github.iwataka793.handskey.sign".data(using: .utf8)!

    // context：前に Face ID を通した入れ物を渡すと、もう一度聞かれずに署名できる（ALLOW を続けるときだけ使う）
    static func find(reason: String? = nil, context: LAContext? = nil) -> SecKey? {
        var q: [String: Any] = [kSecClass as String: kSecClassKey,
                                kSecAttrApplicationTag as String: tag,
                                kSecAttrKeyType as String: kSecAttrKeyTypeECSECPrimeRandom,
                                kSecReturnRef as String: true]
        if let reason {
            let ctx = context ?? LAContext()
            ctx.localizedReason = reason // Face ID の窓に出る文
            q[kSecUseAuthenticationContext as String] = ctx
        }
        var item: CFTypeRef?
        let st = SecItemCopyMatching(q as CFDictionary, &item)
        Log.w("find status=\(st)")
        guard st == errSecSuccess, let it = item else { return nil }
        return (it as! SecKey)
    }

    static func create() -> (SecKey?, String) {
        var err: Unmanaged<CFError>?
        guard let ac = SecAccessControlCreateWithFlags(nil, kSecAttrAccessibleWhenUnlockedThisDeviceOnly,
                                                       [.privateKeyUsage, .biometryCurrentSet], &err) else {
            return (nil, "アクセスの決まりを作れない：\(err!.takeRetainedValue())")
        }
        let attrs: [String: Any] = [kSecAttrKeyType as String: kSecAttrKeyTypeECSECPrimeRandom,
                                    kSecAttrKeySizeInBits as String: 256,
                                    kSecAttrTokenID as String: kSecAttrTokenIDSecureEnclave,
                                    kSecPrivateKeyAttrs as String: [kSecAttrIsPermanent as String: true,
                                                                    kSecAttrApplicationTag as String: tag,
                                                                    kSecAttrAccessControl as String: ac]]
        guard let k = SecKeyCreateRandomKey(attrs as CFDictionary, &err) else {
            let e = "\(err!.takeRetainedValue())"
            Log.w("create failed \(e)")
            return (nil, "鍵を作れない：\(e)")
        }
        Log.w("created")
        return (k, "作った")
    }

    static func publicKeyB64(_ k: SecKey) -> String? {
        guard let pub = SecKeyCopyPublicKey(k), let d = SecKeyCopyExternalRepresentation(pub, nil) as Data? else { return nil }
        return d.base64EncodedString()
    }

    static func fingerprint(_ b64: String) -> String {
        let d = Data(base64Encoded: b64) ?? Data()
        return SHA256.hash(data: d).prefix(4).map { String(format: "%02X", $0) }.joined(separator: "-")
    }

    // reason：Face ID の窓に出る文
    static func sign(_ k: SecKey, _ text: String) -> (String?, String) {
        var err: Unmanaged<CFError>?
        let t0 = Date()
        guard let sig = SecKeyCreateSignature(k, .ecdsaSignatureMessageX962SHA256, Data(text.utf8) as CFData, &err) as Data? else {
            let e = "\(err!.takeRetainedValue())"
            Log.w("sign failed \(e)")
            return (nil, "署名できない：\(e)")
        }
        let ms = Int(Date().timeIntervalSince(t0) * 1000)
        Log.w("signed bytes=\(sig.count) ms=\(ms)")
        return (sig.base64EncodedString(), "署名した（\(ms) ミリ秒）")
    }
}

extension KeyStore {
    // 文に署名する（Face ID）。reason は Face ID の窓に出る
    static func signText(_ text: String, reason: String, context: LAContext? = nil) -> (String?, String) {
        guard let k = find(reason: reason, context: context) else { return (nil, "鍵が無い（つなぎ直してください）") }
        return sign(k, text)
    }
}
