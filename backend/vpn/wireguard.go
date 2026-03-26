package vpn

import (
    "encoding/base64"
    "fmt"
    "io/ioutil"
    "os"
    "os/exec"
    "strings"
    "sync"
)

type WireGuardManager struct {
    Interface  string
    Subnet     string
    Port       int
    ConfigDir  string
    Peers      map[string]PeerConfig
    mu         sync.RWMutex
}

type PeerConfig struct {
    PublicKey  string
    PrivateKey string
    IP         string
    Endpoint   string
}

func NewWireGuardManager(cfg interface{}) *WireGuardManager {
    // cfg would be parsed from YAML, simplified here
    return &WireGuardManager{
        Interface: "wg0",
        Subnet:    "10.0.0.0/24",
        Port:      51820,
        ConfigDir: "/etc/wireguard",
        Peers:     make(map[string]PeerConfig),
    }
}

func (w *WireGuardManager) Start() error {
    // Generate server keys if not exist
    serverPriv, serverPub, err := w.generateKeys()
    if err != nil {
        return err
    }
    // Write server config
    config := fmt.Sprintf(`[Interface]
Address = %s/24
PrivateKey = %s
ListenPort = %d

`, w.Subnet, serverPriv, w.Port)

    err = ioutil.WriteFile(w.ConfigDir+"/"+w.Interface+".conf", []byte(config), 0600)
    if err != nil {
        return err
    }
    // Enable interface
    cmd := exec.Command("wg-quick", "up", w.Interface)
    return cmd.Run()
}

func (w *WireGuardManager) generateKeys() (priv, pub string, err error) {
    // Generate private key
    cmd := exec.Command("wg", "genkey")
    privBytes, err := cmd.Output()
    if err != nil {
        return
    }
    priv = strings.TrimSpace(string(privBytes))
    // Generate public key
    cmd = exec.Command("wg", "pubkey")
    cmd.Stdin = strings.NewReader(priv)
    pubBytes, err := cmd.Output()
    if err != nil {
        return
    }
    pub = strings.TrimSpace(string(pubBytes))
    return
}

func (w *WireGuardManager) AddClient(clientID string) (config string, err error) {
    w.mu.Lock()
    defer w.mu.Unlock()

    // Generate client keys
    priv, pub, err := w.generateKeys()
    if err != nil {
        return
    }
    // Assign IP
    ip := w.nextIP()
    // Add peer to server
    peerConfig := fmt.Sprintf(`[Peer]
PublicKey = %s
AllowedIPs = %s/32
`, pub, ip)

    // Append to server config
    f, err := os.OpenFile(w.ConfigDir+"/"+w.Interface+".conf", os.O_APPEND|os.O_WRONLY, 0600)
    if err != nil {
        return
    }
    defer f.Close()
    _, err = f.WriteString(peerConfig)
    if err != nil {
        return
    }
    // Reload wg
    exec.Command("wg", "addconf", w.Interface, w.ConfigDir+"/"+w.Interface+".conf").Run()

    // Generate client config
    serverPub, _ := w.getServerPublicKey()
    config = fmt.Sprintf(`[Interface]
Address = %s/24
PrivateKey = %s
DNS = 1.1.1.1

[Peer]
PublicKey = %s
AllowedIPs = 0.0.0.0/0
Endpoint = %s:%d
PersistentKeepalive = 25
`, ip, priv, serverPub, "your-server-domain", w.Port)

    w.Peers[clientID] = PeerConfig{PublicKey: pub, PrivateKey: priv, IP: ip}
    return config, nil
}

func (w *WireGuardManager) nextIP() string {
    // simplistic IP assignment
    count := len(w.Peers) + 2 // 10.0.0.1 is server
    return fmt.Sprintf("10.0.0.%d", count)
}

func (w *WireGuardManager) getServerPublicKey() (string, error) {
    // read server public key from config
    data, err := ioutil.ReadFile(w.ConfigDir + "/" + w.Interface + ".conf")
    if err != nil {
        return "", err
    }
    lines := strings.Split(string(data), "\n")
    for _, line := range lines {
        if strings.HasPrefix(line, "PrivateKey") {
            priv := strings.TrimSpace(strings.Split(line, "=")[1])
            // compute pub from priv (requires wg command)
            cmd := exec.Command("wg", "pubkey")
            cmd.Stdin = strings.NewReader(priv)
            pubBytes, err := cmd.Output()
            if err != nil {
                return "", err
            }
            return strings.TrimSpace(string(pubBytes)), nil
        }
    }
    return "", fmt.Errorf("no private key found")
}

func (w *WireGuardManager) RotateKeys() {
    // rotate keys for all clients
    for id, peer := range w.Peers {
        newPriv, newPub, _ := w.generateKeys()
        // update server config
        // ... (similar to AddClient but replace)
        peer.PrivateKey = newPriv
        peer.PublicKey = newPub
        w.Peers[id] = peer
    }
}
