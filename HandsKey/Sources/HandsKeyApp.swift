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
            if p == .active { relay.start(); relay.refresh() } else if p == .background { relay.stop() }
        }
    }
}
