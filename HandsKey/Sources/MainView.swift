import SwiftUI

// 色は PC のスイッチの窓と同じ
extension Color {
    static let bg = Color(red: 0.055, green: 0.055, blue: 0.07)
    static let card = Color(red: 0.07, green: 0.07, blue: 0.09)
    static let line = Color(red: 0.14, green: 0.14, blue: 0.17)
    static let sub = Color(red: 0.6, green: 0.6, blue: 0.65)
    static let off = Color(red: 0.95, green: 0.33, blue: 0.35)
    static let view = Color(red: 0.78, green: 0.78, blue: 0.82)
    static let op = Color(red: 0.24, green: 0.84, blue: 0.55)
    static let allow = Color(red: 1.0, green: 0.54, blue: 0.24)
    static let why = Color(red: 0.65, green: 0.55, blue: 0.98)

    static func mode(_ m: String) -> Color {
        switch m.lowercased() {
        case "view": return .view
        case "operate": return .op
        case "allow": return .allow
        default: return .off
        }
    }
}

struct MainView: View {
    @EnvironmentObject var r: Relay

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    if r.code == nil {
                        SetupView()
                    } else {
                        if !r.note.isEmpty {
                            Text(r.note).font(.footnote).foregroundStyle(r.note.hasPrefix("⚠︎") ? Color.allow : Color.sub)
                        }
                        ForEach(r.asks) { a in AskCard(ask: a) }
                        if r.pairedFP == nil { PairCard() }
                        StatusCard()
                        ActionsCard()
                        FooterView()
                    }
                }
                .padding(16)
            }
            .background(Color.bg.ignoresSafeArea())
            .refreshable { r.refresh() }
            .navigationTitle("HANDS")
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Circle().fill(r.conn == "つながっている" ? Color.op : Color.off).frame(width: 9, height: 9)
                }
            }
        }
    }
}

struct Card<C: View>: View {
    var border: Color = .line
    @ViewBuilder var content: C
    var body: some View {
        VStack(alignment: .leading, spacing: 10) { content }
            .padding(14)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Color.card, in: RoundedRectangle(cornerRadius: 16))
            .overlay(RoundedRectangle(cornerRadius: 16).stroke(border, lineWidth: 1))
    }
}

struct SetupView: View {
    @EnvironmentObject var r: Relay
    @State private var input = ""
    var body: some View {
        Card {
            Text("PC とつなぐ").font(.headline)
            Text("PC のスイッチの窓の PHONE で［つなぐ］を押すと、16 文字のコードが出ます。それをここに打ってください。").font(.footnote).foregroundStyle(Color.sub)
            TextField("XXXX-XXXX-XXXX-XXXX", text: $input)
                .textInputAutocapitalization(.characters).autocorrectionDisabled()
                .font(.title3.monospaced()).padding(10)
                .background(Color.bg, in: RoundedRectangle(cornerRadius: 10))
            Button("コードを入れる") { r.setCode(input) }.buttonStyle(.borderedProminent).tint(.why)
            if !r.note.isEmpty { Text(r.note).font(.footnote).foregroundStyle(Color.allow) }
        }
    }
}

struct PairCard: View {
    @EnvironmentObject var r: Relay
    @State private var fp: String?
    var body: some View {
        Card(border: .why) {
            Text("このスマホを PC に登録する").font(.headline)
            Text("押すと Face ID のあと、PC に登録の頼みを送ります。PC の画面に同じ指紋が出たら、PC で［登録する］（UAC）。").font(.footnote).foregroundStyle(Color.sub)
            if let fp { Text("指紋 \(fp)").font(.title3.monospaced().bold()) }
            Button("登録の頼みを送る（Face ID）") { fp = r.pair() }.buttonStyle(.borderedProminent).tint(.why)
        }
    }
}

struct AskCard: View {
    @EnvironmentObject var r: Relay
    let ask: Ask
    var body: some View {
        let c = Color.mode(ask.head)
        Card(border: c.opacity(0.6)) {
            HStack {
                Text(ask.head).font(.title3.bold()).foregroundStyle(c)
                Text("Claude からの頼み · \(ask.target == "WEB" ? "ブラウザ" : ask.target)\(ask.noSig ? " · 署名なし" : "")").font(.caption).foregroundStyle(Color.sub)
                Spacer()
                TimelineView(.periodic(from: .now, by: 1)) { _ in
                    Text("\(max(0, Int(ask.until.timeIntervalSinceNow)))").font(.callout.monospacedDigit().bold()).foregroundStyle(c)
                }
            }
            Text("WHAT しようとしていること").font(.caption2.bold()).foregroundStyle(Color.sub)
            Text(ask.what).font(.body.bold())
            Text("WHY Claude の説明").font(.caption2.bold()).foregroundStyle(Color.why)
            Text(ask.why.isEmpty ? "説明がありません" : ask.why).font(.callout)
            if !ask.task.isEmpty { Text("作業：\(ask.task)").font(.caption).foregroundStyle(Color.sub) }
            Text("IF ALLOWED 許可すると").font(.caption2.bold()).foregroundStyle(Color.sub)
            Text(ask.ifText).font(.callout).foregroundStyle(Color.view)
            HStack(spacing: 10) {
                Button { r.answer(ask, allow: false) } label: { Text("断る").frame(maxWidth: .infinity, minHeight: 44) }
                    .buttonStyle(.bordered).tint(.view)
                Button { r.answer(ask, allow: true) } label: { Text("許可する（Face ID）").bold().frame(maxWidth: .infinity, minHeight: 44) }
                    .buttonStyle(.borderedProminent).tint(c)
            }
        }
    }
}

struct StatusCard: View {
    @EnvironmentObject var r: Relay
    var body: some View {
        Card(border: r.status.live ? Color.op.opacity(0.4) : .line) {
            HStack {
                Text(r.status.live ? "LIVE" : "IDLE").font(.headline).foregroundStyle(r.status.live ? Color.op : Color.sub)
                Spacer()
                if r.status.at > .distantPast {
                    Text(r.status.at, style: .time).font(.caption).foregroundStyle(Color.sub)
                }
            }
            Text(r.status.live ? r.status.title : "Claude は止まっています").font(.subheadline.bold())
            if !r.status.last.isEmpty { Text("最後：" + r.status.last).font(.caption).foregroundStyle(Color.sub) }
            ForEach(r.status.devs) { d in DevRow(dev: d) }
            if r.status.allowSecs > 0 {
                HStack {
                    Text("ALLOW あと \(r.status.allowSecs / 60):\(String(format: "%02d", r.status.allowSecs % 60))").foregroundStyle(Color.allow).bold()
                    Spacer()
                    Button("取り消す") { r.cmd("allow-cancel", signed: false) }.buttonStyle(.bordered).tint(.view)
                }
            }
        }
    }
}

struct DevRow: View {
    @EnvironmentObject var r: Relay
    let dev: Dev
    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack {
                Text(dev.name).bold()
                Spacer()
                Text(dev.mode == "off" ? "オフ" : "あと \(dev.left) 分でオフ").font(.caption).foregroundStyle(dev.mode == "off" ? Color.sub : Color.mode(dev.mode))
            }
            HStack(spacing: 6) {
                ForEach(["off", "view", "operate"], id: \.self) { m in
                    Button {
                        if m != dev.mode {
                            r.cmd("mode", arg: "\(dev.key):\(m)", signed: m != "off", reason: "\(dev.name) を \(m.uppercased()) にする")
                        }
                    } label: {
                        Text(m.uppercased()).font(.caption.bold()).frame(maxWidth: .infinity, minHeight: 32)
                    }
                    .buttonStyle(.bordered)
                    .tint(dev.mode == m ? Color.mode(m) : Color.sub)
                }
            }
        }
        .padding(.top, 4)
    }
}

struct ActionsCard: View {
    @EnvironmentObject var r: Relay
    var body: some View {
        Card {
            Button { r.cmd("claude-mode", signed: true, reason: "PC を Claude モードにする") } label: {
                VStack(spacing: 2) {
                    Text("CLAUDE MODE").bold()
                    Text("PC のアプリを閉じ、ロックして画面を消す（Face ID）").font(.caption2)
                }.frame(maxWidth: .infinity, minHeight: 48)
            }.buttonStyle(.bordered).tint(.view)
            if let c = r.status.claudeAt { Text("最後の Claude モード：\(c.formatted(date: .abbreviated, time: .shortened))").font(.caption).foregroundStyle(Color.sub) }
            Button { r.cmd("all-off", signed: false) } label: {
                Text("ALL OFF（全部オフ）").bold().frame(maxWidth: .infinity, minHeight: 44)
            }.buttonStyle(.bordered).tint(.off)
        }
    }
}

struct FooterView: View {
    @EnvironmentObject var r: Relay
    @State private var confirm = false
    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("中継：\(r.conn)").font(.caption).foregroundStyle(Color.sub)
            if let fp = r.pairedFP { Text("登録済み · 指紋 \(fp)").font(.caption).foregroundStyle(Color.sub) }
            if !r.status.version.isEmpty { Text("PC の窓 \(r.status.version)").font(.caption).foregroundStyle(Color.sub) }
            HStack {
                Button("様子を聞く") { r.refresh() }.font(.caption)
                Spacer()
                Button("コードを入れ直す") { confirm = true }.font(.caption).tint(.off)
            }
        }
        .confirmationDialog("つなぐコードを消して、入れ直しますか？（鍵は残ります）", isPresented: $confirm, titleVisibility: .visible) {
            Button("消す", role: .destructive) { r.forget() }
        }
    }
}
