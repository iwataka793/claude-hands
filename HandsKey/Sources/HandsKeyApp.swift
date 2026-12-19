import SwiftUI

@main
struct HandsKeyApp: App {
    @StateObject private var relay = Relay()
    @Environment(\.scenePhase) private var phase

    var body: some Scene {
        WindowGroup {
            MainView().environmentObject(relay).preferredColorScheme(.dark)
        }
        .onChange(of: phase) { _, p in
            // 開いたら様子を 1 回だけ聞く（中継の通数を使いすぎない）
            if p == .active { relay.start() } else if p == .background { relay.stop() }
        }
    }
}
