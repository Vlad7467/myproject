[Interface]
Address = {{.IP}}/24
PrivateKey = {{.PrivateKey}}
ListenPort = {{.Port}}

[Peer]
PublicKey = {{.PublicKey}}
AllowedIPs = 0.0.0.0/0
Endpoint = {{.Endpoint}}
PersistentKeepalive = 25
