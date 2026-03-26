#!/usr/bin/env python3
import asyncio
import shadowtls
from shadowsocks import server, local
import yaml

class ShadowTLSManager:
    def __init__(self, config):
        self.port = config.get('port', 8443)
        self.tls_host = config.get('tls_host', 'www.microsoft.com')
        self.password = config.get('password', 'random_key')
        self.server = None

    async def start(self):
        ss_config = {
            "server": "0.0.0.0",
            "server_port": self.port,
            "method": "chacha20-ietf-poly1305",
            "password": self.password,
            "fast_open": False,
            "tls_host": self.tls_host
        }
        # ShadowTLS wrapper
        self.server = shadowtls.ShadowTLS(ss_config)
        await self.server.serve()

    def start_sync(self):
        asyncio.run(self.start())
