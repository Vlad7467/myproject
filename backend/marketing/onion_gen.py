#!/usr/bin/env python3
import hashlib
import base64
import os
import time
from stem.control import Controller
from stem import Signal

class OnionGenerator:
    def __init__(self, tor_control_port=9051, tor_password=""):
        self.control_port = tor_control_port
        self.password = tor_password

    def generate_v3_onion(self, service_dir="/var/lib/tor/new_service"):
        with Controller.from_port(port=self.control_port) as controller:
            controller.authenticate(password=self.password)
            # Remove existing if any
            if os.path.exists(service_dir):
                import shutil
                shutil.rmtree(service_dir)
            res = controller.create_hidden_service(
                service_dir,
                ports={80: 8080, 443: 8443}
            )
            onion = res.service_id
            # store private key for later
            with open(f"{service_dir}/private_key", "r") as f:
                key = f.read()
            return f"{onion}.onion", key

    def generate_seo_links(self, keywords, base_domain=".onion"):
        links = []
        for kw in keywords:
            h = hashlib.sha256(kw.encode()).hexdigest()[:16]
            links.append(f"{h}{base_domain}")
        return links

    def submit_to_catalogs(self, onion_url, catalog_urls):
        # Use requests to submit to Ahimia, TorTaxi etc.
        import requests
        for cat in catalog_urls:
            try:
                data = {"url": onion_url, "description": "Anonymous service"}
                r = requests.post(cat, data=data, proxies={"http": "socks5h://127.0.0.1:9050"})
                print(f"Submitted to {cat}: {r.status_code}")
            except Exception as e:
                print(f"Failed {cat}: {e}")
