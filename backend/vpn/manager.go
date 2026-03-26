package vpn

import (
    "darknexus/config"
    "time"
)

type Manager struct {
    cfg *config.Config
    wg  *WireGuardManager
    ov  *OpenVPNManager
    st  *ShadowTLSManager
}

func NewManager(cfg *config.Config) *Manager {
    return &Manager{
        cfg: cfg,
        wg:  NewWireGuardManager(cfg.VPN.WireGuard),
        ov:  NewOpenVPNManager(cfg.VPN.OpenVPN),
        st:  NewShadowTLSManager(cfg.VPN.ShadowTLS),
    }
}

func (m *Manager) Run() {
    m.wg.Start()
    m.ov.Start()
    m.st.Start()
    // Rotate keys every 7 days
    ticker := time.NewTicker(7 * 24 * time.Hour)
    for range ticker.C {
        m.wg.RotateKeys()
    }
}
