import Foundation
import SwiftUI

// PC から来る頼み
struct Ask: Identifiable, Equatable {
    let id: String
    let kind: String
    let head: String   // VIEW・OPERATE・ALLOW
    let target: String // iPhone・PC・WEB
    let what: String
    let why: String
    let task: String
    let ifText: String
    let until: Date
    let noSig: Bool
}

struct Dev: Identifiable, Equatable {
    var id: String { key }
    let key: String
    let name: String
    let mode: String
    let left: Int
}

struct TryRow: Identifiable, Equatable {
    let id: Int
    let text: String
    let lines: [String]
}

struct TryInfo: Equatable {
    let id: String
    let file: String
    let counts: String
    let rows: [TryRow]
    let notes: [String]
}

struct DoneInfo: Equatable {
    let id: String
    let title: String
    let when: String
    let summary: [String]
    let report: String
}

struct CheckInfo: Equatable {
    let notes: [String]
    let when: String
    let closed: Bool
}

struct Status: Equatable {
    var devs: [Dev] = []
    var allowSecs = 0
    var allowUntil: Date?   // allowSecs を受け取った時刻から数える（画面で残りを数え続ける）
    var live = false
    var title = ""
    var last = ""
    var lastAt: Date?       // 最後の動きの時刻（「何分前」はこちらで数える）
    var claudeAt: Date?
    var version = ""
    var at = Date.distantPast
    // PC の窓と同じにする分（2026-12-19）
    var auto = false
    var tryInfo: TryInfo?
    var done: DoneInfo?
    var check: CheckInfo?
    var budget = -1          // 中継（ntfy.sh）の今日の残り（-1 は分からない。1 日 250 通。12-19）
    var budgetReset: Date?   // 残りが戻る時刻
}

// 中継（ntfy）とのやりとり。q を読み続け、a に送る
@MainActor
final class Relay: ObservableObject {
    @Published var code: String? = CodeStore.load()
    @Published var asks: [Ask] = []
    @Published var status = Status()
    @Published var conn = "つないでいない"
    @Published var note = ""        // 最後の結果（PC の返事・失敗）
    @Published var pairedFP = UserDefaults.standard.string(forKey: "pairedFP")
    @Published var busy = false
    @Published var cmdNotes: [String: String] = [:] // 命令ごとの PC の返事（DONE の UNDO などは、そのカードの中に出す。PC の窓と同じ）
    private var pending: [String: String] = [:]     // 送った命令の番号 → 命令の名前

    private var task: Task<Void, Never>?
    private var lastID = ""
    private var done = Set<String>()

    // 通知を押したら開く URL（LiveContainer の中の入れ物の番号つき）。PC に教えて、通知の Click に使ってもらう
    static let launchURL: String = {
        let base = "livecontainer://livecontainer-launch?bundle-name=io.github.iwataka793.handskey.app"
        let parts = NSHomeDirectory().split(separator: "/").map(String.init)
        if let i = parts.lastIndex(of: "Application"), i + 1 < parts.count, parts[i + 1].count == 36, i > 0, parts[i - 1] == "Data" {
            return base + "&container-folder-name=" + parts[i + 1]
        }
        return base
    }()

    // ntfy のアプリで受ける通知の話題（頼みが来たら PC がここへ短い文を送る）
    var notifyTopic: String? { code.map { Proto.topic($0, "n") } }

    func start() {
        guard let code else { return }
        if task != nil { watch(); return }
        Log.w("start home=\(NSHomeDirectory().split(separator: "/").suffix(4).joined(separator: "/")) launch=\(Relay.launchURL.contains("container-folder-name"))")
        task = Task { await self.loop(code) }
        // 開いたときに 1 回だけ様子を聞く（開く URL も教える）。12-19 夕は 60 秒ごとに送っていたが、中継の 1 日 250 通を使い切ったのでやめた
        watch()
    }

    func stop() {
        task?.cancel()
        task = nil
    }

    func watch() { cmd("watch", arg: Relay.launchURL, signed: false) }

    private func loop(_ code: String) async {
        var wait: UInt64 = 2
        while !Task.isCancelled {
            let since = lastID.isEmpty ? "10m" : lastID
            guard let url = URL(string: "\(Proto.ntfy)/\(Proto.topic(code, "q"))/json?since=\(since)") else { return }
            do {
                var req = URLRequest(url: url)
                req.timeoutInterval = 90 // ntfy は 45 秒ごとに keepalive
                let (bytes, resp) = try await URLSession.shared.bytes(for: req)
                guard (resp as? HTTPURLResponse)?.statusCode == 200 else { throw URLError(.badServerResponse) }
                conn = "つながっている"
                wait = 2
                for try await line in bytes.lines {
                    guard let d = line.data(using: .utf8),
                          let ev = try? JSONSerialization.jsonObject(with: d) as? [String: Any],
                          ev["event"] as? String == "message", let body = ev["message"] as? String else { continue }
                    if let id = ev["id"] as? String { lastID = id }
                    if let m = Proto.open(code, body) { handle(m) } else { Log.w("読めない 1 通") }
                }
            } catch {
                if Task.isCancelled { return }
                conn = "つながらない（\(error.localizedDescription)）"
                Log.w("stream error \(error.localizedDescription)")
            }
            try? await Task.sleep(nanoseconds: wait * 1_000_000_000)
            wait = min(wait * 2, 30)
        }
    }

    private func handle(_ m: [String: Any]) {
        let t = m["t"] as? String ?? ""
        switch t {
        case "ask":
            guard let id = m["id"] as? String, !done.contains(id) else { return }
            let until = Date(timeIntervalSince1970: ((m["until"] as? NSNumber)?.doubleValue ?? 0) / 1000)
            guard until > Date() else { return }
            let a = Ask(id: id, kind: m["kind"] as? String ?? "", head: m["head"] as? String ?? "", target: m["target"] as? String ?? "",
                        what: m["what"] as? String ?? "", why: m["why"] as? String ?? "", task: m["task"] as? String ?? "",
                        ifText: m["if"] as? String ?? "", until: until, noSig: m["noSig"] as? Bool ?? false)
            asks.removeAll { $0.id == id }
            asks.append(a)
            Log.w("ask \(a.kind) \(id)")
        case "done":
            guard let id = m["id"] as? String else { return }
            done.insert(id)
            asks.removeAll { $0.id == id }
            Log.w("done \(id) \(m["answer"] as? String ?? "") by \(m["by"] as? String ?? "")")
        case "status":
            var s = Status()
            for d in m["devs"] as? [[String: Any]] ?? [] {
                s.devs.append(Dev(key: d["key"] as? String ?? "", name: d["name"] as? String ?? "", mode: d["mode"] as? String ?? "off",
                                  left: (d["left"] as? NSNumber)?.intValue ?? 0))
            }
            s.allowSecs = (m["allowSecs"] as? NSNumber)?.intValue ?? 0
            if s.allowSecs > 0 { s.allowUntil = Date().addingTimeInterval(Double(s.allowSecs)) }
            s.auto = m["auto"] as? Bool ?? false
            if let la = (m["lastAt"] as? NSNumber)?.doubleValue, la > 0 { s.lastAt = Date(timeIntervalSince1970: la / 1000) }
            if let t = m["try"] as? [String: Any], let id = t["id"] as? String {
                let rows = (t["rows"] as? [[String: Any]] ?? []).enumerated().map { i, r in
                    TryRow(id: i, text: r["text"] as? String ?? "", lines: r["lines"] as? [String] ?? [])
                }
                s.tryInfo = TryInfo(id: id, file: t["file"] as? String ?? "", counts: t["counts"] as? String ?? "", rows: rows, notes: t["notes"] as? [String] ?? [])
            }
            if let d = m["done"] as? [String: Any], let id = d["id"] as? String {
                s.done = DoneInfo(id: id, title: d["title"] as? String ?? id, when: d["when"] as? String ?? "",
                                  summary: d["summary"] as? [String] ?? [], report: d["report"] as? String ?? "")
            }
            s.budget = (m["budget"] as? NSNumber)?.intValue ?? -1
            if let br = (m["budgetReset"] as? NSNumber)?.doubleValue, br > 0 { s.budgetReset = Date(timeIntervalSince1970: br / 1000) }
            // 命令の結果（PC は結果を様子と 1 通にまとめて返す）
            if let msg = m["msg"] as? String, !msg.isEmpty {
                note = ((m["ok"] as? Bool) == false ? "⚠︎ " : "") + msg
                if let re = m["re"] as? String, let c = pending.removeValue(forKey: re) { cmdNotes[c] = note }
            } else if let re = m["re"] as? String, let c = pending.removeValue(forKey: re), c != "watch" {
                cmdNotes[c] = nil
            }
            if let c = m["check"] as? [String: Any] {
                s.check = CheckInfo(notes: c["notes"] as? [String] ?? [], when: c["when"] as? String ?? "", closed: c["closed"] as? Bool ?? false)
            }
            if let l = m["live"] as? [String: Any] {
                s.live = l["live"] as? Bool ?? false
                s.title = l["title"] as? String ?? ""
                s.last = l["last"] as? String ?? ""
            }
            if let c = (m["claudeAt"] as? NSNumber)?.doubleValue, c > 0 { s.claudeAt = Date(timeIntervalSince1970: c / 1000) }
            s.version = m["version"] as? String ?? ""
            s.at = Date(timeIntervalSince1970: ((m["at"] as? NSNumber)?.doubleValue ?? 0) / 1000)
            if s.at >= status.at { status = s }
            // PC で待っていない頼みは消す
            let ids = m["asks"] as? [String] ?? []
            asks.removeAll { !ids.contains($0.id) }
        case "result":
            note = (m["ok"] as? Bool ?? false ? "" : "⚠︎ ") + (m["msg"] as? String ?? "")
            if let re = m["re"] as? String, let c = pending.removeValue(forKey: re) { cmdNotes[c] = note }
            Log.w("result \(m["msg"] as? String ?? "")")
        case "paired":
            pairedFP = m["fp"] as? String
            UserDefaults.standard.set(pairedFP, forKey: "pairedFP")
            note = "PC に登録されました（指紋 \(pairedFP ?? "")）"
            Log.w("paired")
        default: break
        }
    }

    private func send(_ obj: [String: Any]) {
        guard let code, let body = Proto.seal(code, obj),
              let url = URL(string: "\(Proto.ntfy)/\(Proto.topic(code, "a"))") else { return }
        var req = URLRequest(url: url)
        req.httpMethod = "POST"
        req.httpBody = Data(body.utf8)
        Task {
            do {
                let (_, resp) = try await URLSession.shared.data(for: req)
                let st = (resp as? HTTPURLResponse)?.statusCode ?? 0
                Log.w("sent \(obj["t"] as? String ?? "") \(obj["cmd"] as? String ?? "") http=\(st)")
                if st == 429 {
                    let when = status.budgetReset.map { " 戻るのは \($0.formatted(date: .omitted, time: .shortened)) ごろ" } ?? ""
                    note = "⚠︎ 中継（ntfy.sh）の 1 日の上限（250 通）に当たりました。\(when)。それまでは PC の窓で操作してください"
                } else if st / 100 != 2 { note = "⚠︎ 送れなかった（\(st)）" }
            } catch {
                note = "⚠︎ 送れなかった（\(error.localizedDescription)）"
                Log.w("send error \(error.localizedDescription)")
            }
        }
    }

    // ---- 画面から ----

    func setCode(_ c: String) {
        let n = Proto.norm(c)
        guard n.count == 16 else { note = "⚠︎ コードは 16 文字です"; return }
        CodeStore.save(n)
        code = n
        pairedFP = nil
        UserDefaults.standard.removeObject(forKey: "pairedFP")
        stop()
        start()
    }

    func forget() {
        stop()
        CodeStore.clear()
        code = nil
        asks = []
        status = Status()
        conn = "つないでいない"
    }

    // 鍵を（無ければ作って）PC に登録を頼む。Face ID
    func pair() -> String? {
        var k = KeyStore.find()
        if k == nil { k = KeyStore.create().0 }
        guard let k, let pub = KeyStore.publicKeyB64(k) else { note = "⚠︎ 鍵を作れない"; return nil }
        let at = Proto.nowMs()
        let (sig, msg) = KeyStore.signText(Proto.pairText(pub: pub, at: at), reason: "PC にこのスマホを登録する")
        guard let sig else { note = "⚠︎ " + msg; return nil }
        send(["t": "pair", "pub": pub, "name": "iPhone", "at": at, "sig": sig])
        let fp = KeyStore.fingerprint(pub)
        note = "PC の画面に指紋 \(fp) が出たら、PC で［登録する］"
        return fp
    }

    func answer(_ a: Ask, allow: Bool) {
        let at = Proto.nowMs()
        let ans = allow ? "allow" : "deny"
        var o: [String: Any] = ["t": "answer", "id": a.id, "kind": a.kind, "answer": ans, "at": at]
        if allow {
            let (sig, msg) = KeyStore.signText(Proto.answerText(id: a.id, kind: a.kind, answer: ans, at: at), reason: "\(a.head)：\(a.what)")
            guard let sig else { note = "⚠︎ " + msg; return }
            o["sig"] = sig
        }
        send(o)
        done.insert(a.id)
        asks.removeAll { $0.id == a.id }
        note = allow ? "許可を送りました" : "断りました"
    }

    // 命令。signed なら Face ID
    func cmd(_ c: String, arg: String = "", signed: Bool, reason: String = "") {
        let at = Proto.nowMs(), n = Proto.nonce()
        var o: [String: Any] = ["t": "cmd", "cmd": c, "arg": arg, "n": n, "at": at]
        if c != "watch" && c != "status" { pending[n] = c; cmdNotes[c] = "…" }
        if signed {
            let (sig, msg) = KeyStore.signText(Proto.cmdText(cmd: c, arg: arg, n: n, at: at), reason: reason)
            guard let sig else { note = "⚠︎ " + msg; if pending.removeValue(forKey: n) != nil { cmdNotes[c] = note }; return }
            o["sig"] = sig
        }
        send(o)
    }

    func refresh() { watch() }
}
