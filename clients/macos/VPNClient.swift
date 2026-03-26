import Cocoa
import Foundation

class VPNClient: NSObject {
    let panelURL = "http://panel.onion"
    var token: String = ""

    func login(wallet: String) {
        let url = URL(string: "\(panelURL)/api/login")!
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        let body = "wallet=\(wallet)".data(using: .utf8)
        request.httpBody = body
        let task = URLSession.shared.dataTask(with: request) { data, response, error in
            guard let data = data else { return }
            let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any]
            self.token = json?["token"] as? String ?? ""
            DispatchQueue.main.async {
                NotificationCenter.default.post(name: .loginSuccess, object: nil)
            }
        }
        task.resume()
    }

    func getVPNConfig() {
        let url = URL(string: "\(panelURL)/api/vpn/user")!
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        let task = URLSession.shared.dataTask(with: request) { data, response, error in
            guard let data = data else { return }
            let config = String(data: data, encoding: .utf8) ?? ""
            // Save config and trigger WireGuard
            let filePath = "/etc/wireguard/darknexus.conf"
            try? config.write(toFile: filePath, atomically: true, encoding: .utf8)
            shell("wg-quick up darknexus")
        }
        task.resume()
    }

    func shell(_ command: String) {
        let task = Process()
        task.launchPath = "/bin/bash"
        task.arguments = ["-c", command]
        task.launch()
    }
}

extension Notification.Name {
    static let loginSuccess = Notification.Name("loginSuccess")
}
