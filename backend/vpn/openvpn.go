package vpn

import (
    "fmt"
    "io/ioutil"
    "os/exec"
)

type OpenVPNManager struct {
    Port       int
    Proto      string
    ConfigDir  string
}

func NewOpenVPNManager(cfg interface{}) *OpenVPNManager {
    return &OpenVPNManager{
        Port:      1194,
        Proto:     "udp",
        ConfigDir: "/etc/openvpn",
    }
}

func (o *OpenVPNManager) Start() error {
    // Generate server config
    serverConfig := fmt.Sprintf(`port %d
proto %s
dev tun
ca ca.crt
cert server.crt
key server.key
dh dh.pem
server 10.8.0.0 255.255.255.0
push "redirect-gateway def1"
push "dhcp-option DNS 8.8.8.8"
keepalive 10 120
cipher AES-256-CBC
auth SHA256
user nobody
group nogroup
persist-key
persist-tun
status openvpn-status.log
verb 3
`, o.Port, o.Proto)

    err := ioutil.WriteFile(o.ConfigDir+"/server.conf", []byte(serverConfig), 0644)
    if err != nil {
        return err
    }
    // Start service
    cmd := exec.Command("systemctl", "start", "openvpn@server")
    return cmd.Run()
}

func (o *OpenVPNManager) AddClient(clientID string) (config string, err error) {
    // Generate client certificate using easy-rsa (simplified)
    // For brevity, return a template
    config = fmt.Sprintf(`client
dev tun
proto %s
remote your-server-domain %d
resolv-retry infinite
nobind
persist-key
persist-tun
ca ca.crt
cert client.crt
key client.key
cipher AES-256-CBC
auth SHA256
verb 3
`, o.Proto, o.Port)
    return config, nil
}
