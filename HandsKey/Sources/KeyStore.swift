import Foundation
import Security
import CryptoKit
import os

// 鍵：Secure Enclave の P-256。秘密の鍵はチップの外に出ない。署名のたびに Face ID（biometryCurrentSet）。
let log = Logger(subsystem: "io.github.iwataka793.handskey", category: "HANDSKEY")

enum KeyStore {
    static let tag = "io.github.iwataka793.handskey.sign".data(using: .utf8)!

    static func find() -> SecKey? {
        let q: [String: Any] = [kSecClass as String: kSecClassKey,
                                kSecAttrApplicationTag as String: tag,
                                kSecAttrKeyType as String: kSecAttrKeyTypeECSECPrimeRandom,
                                kSecReturnRef as String: true]
        var item: CFTypeRef?
        let st = SecItemCopyMatching(q as CFDictionary, &item)
        log.info("HANDSKEY find status=\(st, privacy: .public)")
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
            log.error("HANDSKEY create failed \(e, privacy: .public)")
            return (nil, "鍵を作れない：\(e)")
        }
        log.info("HANDSKEY created")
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

    static func sign(_ k: SecKey, _ text: String) -> (String?, String) {
        var err: Unmanaged<CFError>?
        let t0 = Date()
        guard let sig = SecKeyCreateSignature(k, .ecdsaSignatureMessageX962SHA256, Data(text.utf8) as CFData, &err) as Data? else {
            let e = "\(err!.takeRetainedValue())"
            log.error("HANDSKEY sign failed \(e, privacy: .public)")
            return (nil, "署名できない：\(e)")
        }
        let ms = Int(Date().timeIntervalSince(t0) * 1000)
        log.info("HANDSKEY signed bytes=\(sig.count) ms=\(ms)")
        return (sig.base64EncodedString(), "署名した（\(ms) ミリ秒）")
    }
}
