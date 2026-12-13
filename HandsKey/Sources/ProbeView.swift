import SwiftUI

// 最小版：鍵を作る・署名する（Face ID が出るか）を確かめるだけ
struct ProbeView: View {
    @State private var msg = "まだ何もしていない"
    @State private var fp = "-"

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            Text("HandsKey 試し").font(.title2).bold()
            Text("鍵の指紋：\(fp)").font(.body.monospaced())
            Button("鍵を確かめる・なければ作る") {
                if let k = KeyStore.find() {
                    fp = KeyStore.fingerprint(KeyStore.publicKeyB64(k) ?? "")
                    msg = "鍵はある"
                } else {
                    let (k, m) = KeyStore.create()
                    msg = m
                    if let k { fp = KeyStore.fingerprint(KeyStore.publicKeyB64(k) ?? "") }
                }
                log.info("HANDSKEY ui \(msg, privacy: .public) fp=\(fp, privacy: .public)")
            }.buttonStyle(.borderedProminent)
            Button("試しに署名する（Face ID）") {
                guard let k = KeyStore.find() else { msg = "鍵がない"; return }
                let (_, m) = KeyStore.sign(k, "test\n\(Date().timeIntervalSince1970)")
                msg = m
                log.info("HANDSKEY ui \(msg, privacy: .public)")
            }.buttonStyle(.bordered)
            Text(msg).foregroundStyle(.secondary)
            Spacer()
        }.padding()
    }
}
