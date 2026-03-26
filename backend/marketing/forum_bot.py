#!/usr/bin/env python3
import time
import random
import requests
from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.firefox.options import Options
from selenium.webdriver.firefox.service import Service

class ForumBot:
    def __init__(self, tor_socks="127.0.0.1:9050", headless=True):
        options = Options()
        if headless:
            options.add_argument("--headless")
        # Use Tor proxy for firefox
        profile = webdriver.FirefoxProfile()
        profile.set_preference("network.proxy.type", 1)
        profile.set_preference("network.proxy.socks", tor_socks.split(":")[0])
        profile.set_preference("network.proxy.socks_port", int(tor_socks.split(":")[1]))
        profile.set_preference("network.proxy.socks_remote_dns", True)
        options.profile = profile
        self.driver = webdriver.Firefox(options=options)

    def post_thread(self, forum_url, title, content, captcha_key=None):
        self.driver.get(forum_url)
        time.sleep(random.uniform(3,6))
        try:
            title_field = self.driver.find_element(By.NAME, "subject")
            title_field.send_keys(title)
        except:
            title_field = self.driver.find_element(By.NAME, "title")
            title_field.send_keys(title)

        msg_field = self.driver.find_element(By.NAME, "message")
        msg_field.send_keys(content)

        if captcha_key:
            # Simple example: solve via 2captcha (requires API)
            pass

        submit = self.driver.find_element(By.XPATH, "//button[@type='submit']")
        submit.click()
        time.sleep(5)
        return True

    def close(self):
        self.driver.quit()
