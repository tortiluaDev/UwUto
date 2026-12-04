#!/usr/bin/env python3
"""Upload the bundled fictional demo avatars through UwUto's public API.

Uses Python's standard library. The running backend writes images to MinIO.
Existing custom avatars are kept unless --replace is explicitly requested.
"""
import argparse
import http.client
import json
from http.cookies import SimpleCookie
from pathlib import Path
from urllib.parse import urlsplit
from uuid import uuid4

ROOT = Path(__file__).resolve().parents[1]
DEMO_PASSWORD = "UwutoDemo123!"


class API:
    def __init__(self, base):
        self.base = urlsplit(base)
        if self.base.scheme not in ("http", "https") or self.base.username:
            raise ValueError("Нужен HTTP(S) адрес UwUto без реквизитов в URL")
        if self.base.scheme == "http" and self.base.hostname not in (
            "localhost", "127.0.0.1", "::1"
        ):
            raise ValueError("HTTP разрешён только для локального сервера")
        self.cookie = ""

    def request(self, method, path, body=None, content_type="application/json"):
        connection_type = (
            http.client.HTTPSConnection
            if self.base.scheme == "https"
            else http.client.HTTPConnection
        )
        connection = connection_type(self.base.hostname, self.base.port, timeout=30)
        headers = {"Content-Type": content_type}
        if self.cookie:
            headers["Cookie"] = self.cookie
        if isinstance(body, dict):
            body = json.dumps(body, ensure_ascii=False).encode()
        connection.request(method, self.base.path.rstrip("/") + path, body, headers)
        response = connection.getresponse()
        data = response.read()
        cookies = SimpleCookie()
        for name, value in response.getheaders():
            if name.lower() == "set-cookie":
                cookies.load(value)
        if "uwuto_session" in cookies:
            self.cookie = "uwuto_session=" + cookies["uwuto_session"].value
        connection.close()
        payload = json.loads(data) if data else None
        if response.status >= 400:
            raise RuntimeError(f"{method} {path}: {response.status}: {payload.get('error', '')}")
        return payload


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--url", default="http://127.0.0.1:8080")
    parser.add_argument("--replace", action="store_true", help="Заменить существующие демо-аватары")
    args = parser.parse_args()
    manifest = json.loads((ROOT / "demo/avatars/manifest.json").read_text())
    for person in manifest:
        if not person["email"].endswith("@demo.uwuto.local"):
            raise ValueError("Импорт разрешён только для демо-аккаунтов")
        api = API(args.url)
        api.request("POST", "/api/auth/login", {"email": person["email"], "password": DEMO_PASSWORD})
        try:
            profile = api.request("GET", "/api/me")
            if profile.get("avatar_key") and not args.replace:
                print(f"{person['alias']}: существующий аватар сохранён")
                continue
            image = (ROOT / "demo/avatars" / person["file"]).read_bytes()
            boundary = "UwUtoDemoAvatar" + uuid4().hex
            multipart = (
                f'--{boundary}\r\nContent-Disposition: form-data; name="file"; '
                f'filename="{person["file"]}"\r\nContent-Type: image/png\r\n\r\n'
            ).encode() + image + f"\r\n--{boundary}--\r\n".encode()
            upload = api.request("POST", "/api/uploads", multipart, "multipart/form-data; boundary=" + boundary)
            api.request("PATCH", "/api/me", {"avatar_key": upload["key"]})
            print(f"{person['alias']}: иллюстрированный аватар загружен в MinIO")
        finally:
            api.request("POST", "/api/auth/logout", {})


if __name__ == "__main__":
    main()
