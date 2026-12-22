import SwiftUI
import UIKit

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

// 2 つのタブ（12-22 カオル「普段使わないものはオプションのタブに」）：
// HANDS＝頼み・スイッチ・ALLOW・Claude モード（スリープ）・全部オフ／OPTION＝AUTO・終わった作業（UNDO）・通知の登録・中継とつなぎ
struct MainView: View {
    @EnvironmentObject var r: Relay

    var body: some View {
        if r.code == nil {
            Page(title: "HANDS") { SetupView() }
        } else {
            TabView {
                Page(title: "HANDS") {
                    NoteLine()
                    ForEach(r.asks) { a in AskCard(ask: a) }
                    if r.pairedFP == nil { PairCard() }
                    if let t = r.status.tryInfo { TryCard(t: t) }
                    StatusCard()
                    if let c = r.status.check, !c.closed, !c.notes.isEmpty { CheckCard(c: c) }
                    ActionsCard()
                    if r.status.budget >= 0 && r.status.budget < 60 { BudgetLine() }
                }
                .tabItem { Label("HANDS", systemImage: "hand.raised.fill") }
                Page(title: "OPTION") {
                    NoteLine()
                    AutoCard()
                    if let d = r.status.done { DoneCard(d: d) }
                    NotifyCard()
                    Card { FooterView() }
                }
                .tabItem { Label("OPTION", systemImage: "slider.horizontal.3") }
            }
            .tint(.why)
        }
    }
}

struct NoteLine: View {
    @EnvironmentObject var r: Relay
    var body: some View {
        if !r.note.isEmpty {
            Text(r.note).font(.footnote).foregroundStyle(r.note.hasPrefix("⚠︎") ? Color.allow : Color.sub)
        }
    }
}

struct BudgetLine: View {
    @EnvironmentObject var r: Relay
    var body: some View {
        Text("中継の今日の残り \(r.status.budget) 通（1 日 250 通。少なくなると通知・様子を止めて操作の分を残す）")
            .font(.caption).foregroundStyle(r.status.budget < 60 ? Color.allow : Color.sub)
    }
}

struct Page<C: View>: View {
    @EnvironmentObject var r: Relay
    let title: String
    @ViewBuilder var content: C

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 12) { content }
                    .padding(16)
            }
            .background(Color.bg.ignoresSafeArea())
            .refreshable { r.refresh() }
            .navigationTitle(title)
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
            if !r.status.last.isEmpty {
                TimelineView(.periodic(from: .now, by: 30)) { _ in
                    Text("最後：" + lastText).font(.caption).foregroundStyle(Color.sub)
                }
            }
            ForEach(r.status.devs) { d in DevRow(dev: d) }
        }
        AllowCard()
    }

    // PC の LIVE の窓と同じ「何秒前・何分前・時刻」
    var lastText: String {
        let base = r.status.last.components(separatedBy: " · ").first ?? r.status.last
        guard let at = r.status.lastAt else { return r.status.last }
        let ago = Date().timeIntervalSince(at)
        if ago < 60 { return base + " · いま" }
        if ago < 3600 { return base + " · \(Int(ago / 60)) 分前" }
        return base + " · " + at.formatted(date: .omitted, time: .shortened)
    }
}

// ALLOW（パスワード・セキュリティ・お金を 10 分）。PC のスイッチの窓の［10 MIN］と同じ。
// 残っている間に［10 MIN］をもう一度押すと 10 分に戻る（スマホで出した ALLOW なら Face ID なし）。
// "handskey.human" は、Claude の iPhone の道具（tools/iphone-mcp/humanonly.go）がこのボタンを押さないための名前。変えない
struct AllowCard: View {
    @EnvironmentObject var r: Relay
    var body: some View {
        Card(border: left > 0 ? Color.allow.opacity(0.6) : .line) {
            TimelineView(.periodic(from: .now, by: 1)) { _ in
                let l = left
                HStack {
                    VStack(alignment: .leading, spacing: 2) {
                        Text("ALLOW").bold().foregroundStyle(Color.allow)
                        Text(l > 0 ? "あと \(l / 60):\(String(format: "%02d", l % 60))" : "パスワード・セキュリティ・お金を 10 分").font(l > 0 ? .callout.monospacedDigit().bold() : .caption).foregroundStyle(l > 0 ? Color.allow : Color.sub)
                    }
                    Spacer()
                    if l > 0 {
                        Button("取り消す") { r.allowCancel() }.buttonStyle(.bordered).tint(.view)
                    }
                    Button("10 MIN") { r.allowNow() }
                        .buttonStyle(.borderedProminent).tint(.allow)
                        .accessibilityIdentifier("handskey.human")
                }
                if l > 0 {
                    Text(r.canExtend ? "［10 MIN］を押すと 10 分に戻る（Face ID なし）" : "［10 MIN］を押すと 10 分に戻る（Face ID）").font(.caption).foregroundStyle(Color.sub)
                }
                if let n = r.cmdNotes["allow-now"], l == 0 || n.hasPrefix("⚠︎") { Text(n).font(.caption).foregroundStyle(Color.allow) }
                if l > 0, let u = r.status.allowUntil {
                    ProgressView(value: max(0, u.timeIntervalSinceNow), total: 600).tint(.allow)
                }
            }
        }
    }
    var left: Int { max(0, Int(r.status.allowUntil?.timeIntervalSinceNow ?? 0)) }
}

// AUTO（見張り）。PC のスイッチの窓の AUTO と同じ（入れるときは Face ID）
struct AutoCard: View {
    @EnvironmentObject var r: Relay
    var body: some View {
        Card {
            HStack {
                VStack(alignment: .leading, spacing: 2) {
                    Text("AUTO").bold().foregroundStyle(r.status.auto ? Color.op : Color.sub)
                    Text("見張り：iPhone のアプリが落ちた記録を PC に写す（スイッチが入っている間だけ）").font(.caption).foregroundStyle(Color.sub)
                }
                Spacer()
                Button(r.status.auto ? "ON" : "OFF") {
                    if r.status.auto { r.cmd("auto", arg: "off", signed: false) } else { r.cmd("auto", arg: "on", signed: true, reason: "AUTO（見張り）を入れる") }
                }
                .buttonStyle(.bordered).tint(r.status.auto ? .op : .sub)
            }
            if let n = r.cmdNotes["auto"] { Text(n).font(.caption).foregroundStyle(n.hasPrefix("⚠︎") ? Color.allow : Color.sub) }
        }
    }
}

// TRY（箱で試したもの）。PC の TRY の窓と同じ：中身を見て、本物に入れる・捨てる
struct TryCard: View {
    @EnvironmentObject var r: Relay
    let t: TryInfo
    @State private var confirm: String?
    var body: some View {
        Card(border: Color.allow.opacity(0.6)) {
            HStack {
                Text("TRY").font(.title3.bold()).foregroundStyle(Color.allow)
                Text("Claude が箱で試したもの").font(.caption).foregroundStyle(Color.sub)
            }
            if !t.file.isEmpty { Text(t.file).font(.body.bold()) }
            Text(t.counts).font(.caption).foregroundStyle(Color.sub)
            ForEach(t.rows) { row in
                if row.lines.isEmpty {
                    Text(row.text).font(.caption.monospaced())
                } else {
                    DisclosureGroup {
                        VStack(alignment: .leading, spacing: 2) {
                            ForEach(Array(row.lines.enumerated()), id: \.offset) { _, l in
                                Text(l).font(.caption2.monospaced()).foregroundStyle(Color.view)
                            }
                        }
                    } label: { Text(row.text).font(.caption.monospaced()) }
                }
            }
            ForEach(t.notes, id: \.self) { n in Text("・" + n).font(.caption).foregroundStyle(Color.sub) }
            if let n = r.cmdNotes["try"] { Text(n).font(.caption).foregroundStyle(n.hasPrefix("⚠︎") ? Color.allow : Color.op) }
            HStack(spacing: 10) {
                Button { confirm = "discard" } label: { Text("DISCARD 捨てる").frame(maxWidth: .infinity, minHeight: 44) }
                    .buttonStyle(.bordered).tint(.view)
                Button { confirm = "apply" } label: { Text("APPLY 本物に入れる").bold().frame(maxWidth: .infinity, minHeight: 44) }
                    .buttonStyle(.borderedProminent).tint(.allow)
            }
        }
        .confirmationDialog(confirm == "apply" ? "本物の PC に入れますか？（Face ID）" : "捨てますか？（箱を空にする・Face ID）",
                            isPresented: Binding(get: { confirm != nil }, set: { if !$0 { confirm = nil } }), titleVisibility: .visible) {
            Button(confirm == "apply" ? "本物に入れる" : "捨てる", role: confirm == "apply" ? nil : .destructive) {
                if let a = confirm { r.cmd("try", arg: "\(a):\(t.id)", signed: true, reason: a == "apply" ? "TRY を本物に入れる" : "TRY を捨てる") }
                confirm = nil
            }
        }
    }
}

// DONE（終わった作業の報告）と UNDO（まとめて戻す）。PC の DONE の窓と同じ
struct DoneCard: View {
    @EnvironmentObject var r: Relay
    let d: DoneInfo
    @State private var open = false
    @State private var confirm = false
    var body: some View {
        Card {
            HStack {
                Text("DONE").font(.headline).foregroundStyle(Color.op)
                Spacer()
                Text(d.when).font(.caption).foregroundStyle(Color.sub)
            }
            Text(d.title).font(.subheadline.bold())
            ForEach(d.summary, id: \.self) { l in Text(l).font(.caption).foregroundStyle(Color.sub) }
            if !d.report.isEmpty {
                DisclosureGroup(isExpanded: $open) {
                    Text(d.report).font(.caption.monospaced()).frame(maxWidth: .infinity, alignment: .leading)
                } label: { Text("DETAIL 報告を見る").font(.caption) }
            }
            Button { confirm = true } label: { Text("UNDO まとめて戻す").frame(maxWidth: .infinity, minHeight: 40) }
                .buttonStyle(.bordered).tint(.off)
            if let n = r.cmdNotes["undo"] { Text(n).font(.caption).foregroundStyle(n.hasPrefix("⚠︎") ? Color.allow : Color.op) }
        }
        .confirmationDialog("「\(d.title)」でした変更をまとめて戻しますか？（Face ID）", isPresented: $confirm, titleVisibility: .visible) {
            Button("戻す", role: .destructive) { r.cmd("undo", arg: d.id, signed: true, reason: "作業をまとめて戻す") }
        }
    }
}

// CHECK（点検の知らせ）。PC の CHECK の窓と同じ（閉じると今日はもう出ない）
struct CheckCard: View {
    @EnvironmentObject var r: Relay
    let c: CheckInfo
    var body: some View {
        Card(border: Color.allow.opacity(0.4)) {
            HStack {
                Text("CHECK").font(.headline).foregroundStyle(Color.allow)
                Spacer()
                Text(c.when).font(.caption).foregroundStyle(Color.sub)
            }
            ForEach(c.notes, id: \.self) { n in Text("・" + n).font(.caption) }
            HStack {
                Spacer()
                Button("閉じる") { r.cmd("check-close", signed: false) }.buttonStyle(.bordered).tint(.view)
            }
        }
    }
}

// 通知：頼みが来たら ntfy のアプリに通知が出る（押すと HandsKey が開く）。PC の窓が前に出てくるのと同じ役
struct NotifyCard: View {
    @EnvironmentObject var r: Relay
    @AppStorage("notifyDone") private var doneFor = ""
    var body: some View {
        if let topic = r.notifyTopic, doneFor != topic {
            Card(border: .why) {
                Text("頼みの通知を受ける").font(.headline)
                Text("ntfy のアプリに、下の話題を足してください（＋ → ntfy.sh のまま話題の名前を貼る → Subscribe）。頼みが来ると通知が出て、押すとここが開きます。").font(.footnote).foregroundStyle(Color.sub)
                Text(topic).font(.callout.monospaced()).textSelection(.enabled)
                HStack(spacing: 10) {
                    // iPhone の ntfy は ntfy:// で開けない（12-19 に確かめた）ので、コピーだけ
                    Button("話題をコピー") { UIPasteboard.general.string = topic }.buttonStyle(.borderedProminent).tint(.why)
                    Button("足した") { doneFor = topic }.buttonStyle(.bordered).tint(.view)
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
            // Claude モードの間は、同じ場所のボタンが SLEEP に変わる（12-22 カオル）
            if r.status.claudeOn {
                Button { r.cmd("sleep", signed: true, reason: "PC をスリープにする") } label: {
                    VStack(spacing: 2) {
                        Text("SLEEP").bold()
                        Text("いま Claude モード。PC をスリープにする（Face ID）").font(.caption2)
                    }.frame(maxWidth: .infinity, minHeight: 48)
                }.buttonStyle(.bordered).tint(.why)
                Text("スリープ中は Claude から PC を使えません。起こすのは PC のマウスかキーボードです").font(.caption).foregroundStyle(Color.sub)
            } else {
                Button { r.cmd("claude-mode", signed: true, reason: "PC を Claude モードにする") } label: {
                    VStack(spacing: 2) {
                        Text("CLAUDE MODE").bold()
                        Text("PC のアプリを閉じ、ロックして画面を消す（Face ID）").font(.caption2)
                    }.frame(maxWidth: .infinity, minHeight: 48)
                }.buttonStyle(.bordered).tint(.view)
            }
            if let n = r.cmdNotes["sleep"] { Text(n).font(.caption).foregroundStyle(n.hasPrefix("⚠︎") ? Color.allow : Color.op) }
            if let c = r.status.claudeAt { Text("最後の Claude モード：\(c.formatted(date: .abbreviated, time: .shortened))").font(.caption).foregroundStyle(Color.sub) }
            Button { r.allOff() } label: {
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
            if r.status.budget >= 0 { BudgetLine() }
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
