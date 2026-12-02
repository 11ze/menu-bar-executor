import SwiftUI

struct SettingsLibraryView: View {
    var body: some View {
        VStack(spacing: 0) {
            HStack(alignment: .firstTextBaseline) {
                Text("设置")
                    .font(.system(size: 20, weight: .semibold))
                Spacer()
                Text(UpdateManager.shared.getCurrentVersion())
                    .font(.system(size: 9.5, design: .monospaced))
                    .foregroundColor(InterfaceStyle.muted)
            }
            .padding(.horizontal, 26)
            .padding(.top, 18)
            .padding(.bottom, 10)

            GeneralSettingsView()
        }
        .background(InterfaceStyle.subtle)
    }
}
