package main

import (
    "log"
    "net/http"
    "os"

    "darknexus/vpn"
    "darknexus/proxy"
    "darknexus/panel"
)

func main() {
    log.Println("DarkNexus v1.0 starting...")

    cfg := panel.LoadConfig("/opt/darknexus/config/settings.yaml")

    vpnMgr := vpn.NewManager(cfg)
    go vpnMgr.Run()

    proxySrv := proxy.NewProxyServer(cfg)
    go proxySrv.Start()

    router := panel.SetupRouter(cfg, vpnMgr, proxySrv)
    log.Printf("Panel listening on :%d", cfg.PanelPort)
    if err := http.ListenAndServe(":8080", router); err != nil {
        log.Fatal(err)
    }
}
