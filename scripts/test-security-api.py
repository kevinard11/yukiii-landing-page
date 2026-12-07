"""Uji kontrak keamanan melalui HTTP dan database Docker sementara."""
import http.cookiejar
import hashlib
import json
import secrets
import struct
import zlib
import subprocess
import sys
import time
import urllib.error
import urllib.request
from urllib.parse import urlencode

BASE, CONTAINER, MINIO, DEV, PREVIEW = sys.argv[1:]


class Client:
    def __init__(self, bearer=None):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar))
        self.bearer = bearer
        self.csrf = None

    def call(self, method, path, expected, payload=None, *, csrf=True, origin=None, multipart=None):
        headers = {"Origin": origin or BASE} if origin != "" else {}
        if self.bearer:
            headers["Authorization"] = "Bearer " + self.bearer
        if csrf and self.csrf:
            headers["X-CSRF-Token"] = self.csrf
        if payload is not None:
            headers["Content-Type"] = "application/json"
        data = None if payload is None else json.dumps(payload).encode()
        if multipart is not None:
            boundary = "kevinside-security-test"
            headers["Content-Type"] = "multipart/form-data; boundary=" + boundary
            data = (
                f"--{boundary}\r\n"
                'Content-Disposition: form-data; name="file"; filename="sample.png"\r\n'
                "Content-Type: image/png\r\n\r\n"
            ).encode() + multipart + f"\r\n--{boundary}--\r\n".encode()
        request = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
        try:
            response = self.opener.open(request, timeout=15)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            raw = response.read()
            assert response.code == expected, (method, path, expected, response.code, raw[:250])
            return json.loads(raw) if raw else None

    def login(self, username, password):
        self.call("POST", "/login", 200, {"username": username, "password": password})
        state = self.call("GET", "/session", 200)
        self.csrf = state["csrf_token"]
        return state["user"]


public = Client()
for attempt in range(40):
    try:
        public.call("GET", "/session", 401)
        break
    except urllib.error.URLError:
        if attempt == 39:
            raise
        time.sleep(.25)

password = secrets.token_hex(12) + "A!"
new_password = secrets.token_hex(12) + "B!"
third_password = secrets.token_hex(12) + "C!"
admin = Client("ainayaaurelya")
public.call("POST", "/login", 403, {}, origin="https://untrusted.invalid")


def signup(name):
    return public.call("POST", "/signup", 201, {
        "username": name, "email": name + "@example.test", "password": password, "profile": {},
    })["user_id"]


alice_id = signup("security_alice")
bob_id = signup("security_bob")
carol_id = signup("security_carol")
alice, alice_other, bob, carol = Client(), Client(), Client(), Client()
alice.login("security_alice", password)
alice_other.login("security_alice", password)
bob.login("security_bob", password)
carol.login("security_carol", password)
sessions = alice.call("GET", "/sessions", 200)["sessions"]
assert len(sessions) == 2 and sum(s["current"] for s in sessions) == 1
bob_session = bob.call("GET", "/sessions", 200)["sessions"][0]["session_id"]
alice.call("DELETE", "/sessions/" + bob_session, 204)
bob.call("GET", "/session", 200)

alice.call("POST", "/todos", 403, {"title": "CSRF wajib"}, csrf=False)
actual_csrf = alice.csrf
alice.csrf = bob.csrf
alice.call("POST", "/todos", 403, {"title": "Token dari sesi lain"})
alice.csrf = actual_csrf
alice.call("POST", "/todos", 403, {"title": "Origin harus sesuai"}, origin="https://untrusted.invalid")
todo_id = alice.call("POST", "/todos", 201, {"title": "Milik Alice"})["todo_id"]
carol_todo = carol.call("POST", "/todos", 201, {"title": "Milik Carol"})["todo_id"]
bob.call("GET", f"/todos/{todo_id}", 404)
alice.call("GET", f"/todos/{todo_id}", 200)
bob.call("GET", "/audit-logs", 403)
bob.call("GET", "/api/health/minio", 403)
bob.call("PATCH", f"/api/rbac/users/{bob_id}/role", 403, {"role_id": 1})
admin.call("GET", "/audit-logs", 200)
admin.call("GET", "/api/health", 200)
admin.call("GET", f"/todos/{todo_id}", 200)
admin.call("DELETE", f"/api/admin/users/{carol_id}/sessions", 204)
carol.call("GET", "/session", 401)


# Gambar PNG dibuat dari satu piksel agar fixture tidak membawa metadata atau data pribadi.
def png_chunk(kind, data):
    return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))


png = (
    b"\x89PNG\r\n\x1a\n"
    + png_chunk(b"IHDR", struct.pack(">IIBBBBB", 1, 1, 8, 2, 0, 0, 0))
    + png_chunk(b"IDAT", zlib.compress(b"\x00\x00\x00\x00"))
    + png_chunk(b"IEND", b"")
)
# Kalender memakai izin sendiri, sementara tenggat tetap dibatasi oleh izin To-Do.
agenda_path = "/api/calendar?" + urlencode({
    "from": "2026-12-07T00:00:00+07:00", "until": "2026-12-08T00:00:00+07:00",
})
calendar_events = "/api/calendar/events"
meeting = {
    "title": "Rapat Alice", "starts_at": "2026-12-07T02:00:00Z",
    "ends_at": "2026-12-07T03:00:00Z", "color": "teal", "tags": ["Tim", "tim"],
}
alice.call("POST", calendar_events, 403, meeting, csrf=False)
alice.call("POST", calendar_events, 400, {**meeting, "ends_at": meeting["starts_at"]})
event = alice.call("POST", calendar_events, 201, meeting)
assert event["tags"] == ["Tim"]
event_path = f"{calendar_events}/{event['event_id']}"
files_path = event_path + "/attachments"
alice.call("PUT", event_path, 200, {**meeting, "title": "Rapat yang diperbarui"})
bob.call("PUT", event_path, 404, meeting)
bob.call("GET", files_path, 404)
bob.call("DELETE", event_path, 404)
admin.call("GET", files_path, 200)
alice.call("POST", files_path, 400, multipart=png[:24])
if MINIO:
    stored = alice.call("POST", files_path, 201, multipart=png)
    assert "object_key" not in stored
    file_path = f"{files_path}/{stored['attachment_id']}"
    bob.call("GET", file_path, 404)
    access = alice.call("GET", file_path, 200)
    with urllib.request.urlopen(access["url"], timeout=5) as response:
        assert response.read() == png
    alice.call("DELETE", file_path, 204)
    alice.call("GET", file_path, 404)
else:
    alice.call("POST", files_path, 503, multipart=png)

task = alice.call("POST", "/todos", 201, {
    "title": "Tenggat kalender", "due_at": "2026-12-07T03:00:00Z",
})["todo_id"]
agenda = alice.call("GET", agenda_path, 200)
assert [row["title"] for row in agenda["events"]] == ["Rapat yang diperbarui"]
assert task in [row["todo_id"] for row in agenda["tasks"]]
agenda = bob.call("GET", agenda_path, 200)
assert not agenda["events"] and task not in [row["todo_id"] for row in agenda["tasks"]]
assert any(row["event_id"] == event["event_id"] for row in admin.call("GET", agenda_path, 200)["events"])
alice.call("DELETE", event_path, 204)
assert not alice.call("GET", agenda_path, 200)["events"]
alice.call("GET", files_path, 404)
alice.call("DELETE", f"/todos/{task}", 204)
print("Kalender: tanggal, CSRF, izin lintas pemilik, tenggat, lampiran, dan soft delete lulus.")

page = alice.call("POST", "/pages", 201, {
    "title": "Security test", "content": {"version": 1, "blocks": []},
})["page_id"]
images = f"/pages/{page}/images"
alice.call("POST", images, 403, csrf=False, multipart=png)
alice.call("POST", images, 400, multipart=png[:24])
bob.call("POST", images, 404, multipart=png)
if MINIO:
    uploaded = alice.call("POST", images, 201, multipart=png)
    image_path = images + "/" + str(uploaded["image_id"])
    bob.call("GET", image_path, 404)
    access = alice.call("GET", image_path, 200)
    with urllib.request.urlopen(access["access_url"], timeout=5) as response:
        assert response.read() == png
    unsigned_url = access["access_url"].split("?", 1)[0]
    try:
        urllib.request.urlopen(unsigned_url, timeout=5).close()
    except urllib.error.HTTPError as error:
        assert error.code == 403
    else:
        raise AssertionError("Objek MinIO bisa dibaca tanpa tanda tangan")
    deleted_album = alice.call("POST", "/albums", 201, {"title": "Foto uji"})
    album_images = f"/albums/{deleted_album['album_id']}/photos"
    photo = alice.call("POST", album_images, 201, multipart=png)
    bob.call("GET", f"{album_images}/{photo['photo_id']}", 404)
    alice.call("GET", f"{album_images}/{photo['photo_id']}", 200)
    alice.call("DELETE", f"{album_images}/{photo['photo_id']}", 204)
    alice.call("DELETE", image_path, 204)
    remaining = alice.call("POST", images, 201, multipart=png)["image_id"]
    # Hentikan container fixture untuk memastikan layanan database dan login tetap jalan.
    subprocess.run(["docker", "stop", MINIO], stdout=subprocess.DEVNULL, check=True)
    alice.call("GET", "/pages", 200)
    alice.call("GET", images + "/" + str(remaining), 503)
else:
    alice.call("POST", images, 503, multipart=png)


def create_role(name, feature, action, scope, targets=None):
    return admin.call("POST", "/api/rbac/roles", 200, {
        "role_name": name, "role_description": name,
        "permissions": [{
            "feature": feature, "action": action, "scope": scope, "target_role_ids": targets or [],
        }],
    })["role_id"]


def assign(user_id, role_id):
    admin.call("PATCH", f"/api/rbac/users/{user_id}/role", 204, {"role_id": role_id})


alice_role = create_role("security_owner_a", "todos", "read", "own")
carol_role = create_role("security_owner_c", "todos", "read", "own")
viewer = create_role("security_viewer", "todos", "read", "role", [alice_role])
multi_viewer = create_role("security_multi_viewer", "todos", "read", "role", [alice_role, carol_role])
assign(alice_id, alice_role)
assign(carol_id, carol_role)
assign(bob_id, viewer)
bob.call("GET", f"/todos/{todo_id}", 200)
bob.call("GET", f"/todos/{carol_todo}", 404)
assert {item["todo_id"] for item in bob.call("GET", "/todos", 200)["items"]} == {todo_id}
bob.call("PATCH", f"/todos/{todo_id}", 403, {"title": "Tidak boleh diedit"})
assign(bob_id, multi_viewer)
bob.call("GET", f"/todos/{todo_id}", 200)
bob.call("GET", f"/todos/{carol_todo}", 200)
assert {item["todo_id"] for item in bob.call("GET", "/todos", 200)["items"]} == {todo_id, carol_todo}

# Uji endpoint fitur yang terdaftar dengan role tanpa izin. Handler harus menolak
# sebelum membaca body atau menyentuh data, termasuk URL API yang dibuka langsung.
empty_role = admin.call("POST", "/api/rbac/roles", 200, {
    "role_name": "security_no_access", "role_description": "No access", "permissions": [],
})["role_id"]
assign(bob_id, empty_role)
denied_routes = [
    ("GET", "/api/dashboard/summary"), ("GET", "/audit-logs"),
    ("GET", "/api/rbac/permissions"), ("GET", "/api/rbac/roles"),
    ("POST", "/api/rbac/roles"), ("PATCH", f"/api/rbac/roles/{empty_role}"),
    ("DELETE", f"/api/rbac/roles/{empty_role}"), ("GET", "/api/rbac/users"),
    ("PATCH", f"/api/rbac/users/{bob_id}/role"),
    ("DELETE", f"/api/admin/users/{alice_id}/sessions"),
    ("GET", "/admin/login-security/config"), ("PATCH", "/admin/login-security/config"),
    ("GET", "/admin/login-security/locked-users"),
    ("POST", f"/admin/login-security/users/{alice_id}/unlock"),
    ("GET", "/search"), ("GET", "/snippet-languages"), ("POST", "/snippet-languages"),
    ("GET", images + "/1"), ("POST", images), ("DELETE", images + "/1"),
    ("GET", "/albums/1/photos/1"), ("POST", "/albums/1/photos"), ("DELETE", "/albums/1/photos/1"),
    ("PUT", f"/pages/{page}/favorite"), ("DELETE", f"/pages/{page}/favorite"),
    ("PUT", "/snippets/1/favorite"), ("DELETE", "/snippets/1/favorite"),
]
for endpoint in ["todos", "pages", "albums", "snippets"]:
    denied_routes.extend([
        ("GET", f"/{endpoint}"), ("POST", f"/{endpoint}"),
        ("GET", f"/{endpoint}/1"), ("PATCH", f"/{endpoint}/1"), ("DELETE", f"/{endpoint}/1"),
    ])
for endpoint in ["todos", "pages", "snippets"]:
    denied_routes.extend([("GET", f"/trash/{endpoint}"), ("POST", f"/trash/{endpoint}/1/restore")])
for service in ["", "/minio", "/wazuh", "/frontend", "/nginx"]:
    denied_routes.append(("GET", "/api/health" + service))
for method, route in denied_routes:
    bob.call(method, route, 403)

manager = admin.call("POST", "/api/rbac/roles", 200, {
    "role_name": "security_manager", "role_description": "Delegate permissions",
    "permissions": [
        {"feature": "roles", "action": action, "scope": "all"}
        for action in ["create", "edit", "assign"]
    ] + [{"feature": "todos", "action": "read", "scope": "own"}],
})["role_id"]
assign(bob_id, manager)
bob.call("PATCH", f"/api/rbac/users/{bob_id}/role", 403, {"role_id": alice_role})
bob.call("PATCH", f"/api/rbac/users/{alice_id}/role", 403, {"role_id": multi_viewer})
bob.call("POST", "/api/rbac/roles", 403, {
    "role_name": "security_excess_grant", "role_description": "Excess grant",
    "permissions": [{"feature": "todos", "action": "read", "scope": "all"}],
})
bob.call("POST", "/api/rbac/roles", 200, {
    "role_name": "security_allowed_grant", "role_description": "Allowed grant",
    "permissions": [{"feature": "todos", "action": "read", "scope": "own"}],
})
events = admin.call("GET", "/audit-logs?action=revoke_session", 200)["items"]
assert events and all(event["action"] == "revoke_session" for event in events)
assert bob_session not in json.dumps(events)
assert actual_csrf not in json.dumps(events)

other_session = next(s["session_id"] for s in sessions if not s["current"])
alice.call("DELETE", "/sessions/" + other_session, 204)
alice_other.call("GET", "/session", 401)
alice_other.login("security_alice", password)
alice.call("PATCH", "/password/change", 200, {"current_password": password, "new_password": new_password})
alice.call("GET", "/session", 401)
alice_other.call("GET", "/session", 401)

alice.login("security_alice", new_password)
bearer = next(cookie.value for cookie in alice.jar if cookie.name == "kevinside_session")
bearer_client = Client(bearer)
bearer_client.call("GET", "/sessions", 200)
bearer_client.call("POST", "/logout", 204, origin=None)
alice.call("GET", "/session", 401)

# Reset dikirim melalui API dengan token yang disiapkan di DB sementara, tanpa layanan SMTP.
alice.login("security_alice", new_password)
alice_other.login("security_alice", new_password)
reset_token = secrets.token_urlsafe(32)
token_hash = hashlib.sha256(reset_token.encode()).hexdigest()
subprocess.run([
    "docker", "exec", CONTAINER, "psql", "-Xq", "-v", "ON_ERROR_STOP=1", "-U", "kevinside", "-d", "kevinside",
    "-c", "INSERT INTO public.password_reset_tokens (user_id, token_hash, expires_at) "
    f"VALUES ({alice_id}, '{token_hash}', CURRENT_TIMESTAMP + INTERVAL '5 minutes')",
], check=True)
public.call("PATCH", "/reset-password", 200, {"token": reset_token, "new_password": third_password})
alice.call("GET", "/session", 401)
alice_other.call("GET", "/session", 401)
alice.login("security_alice", third_password)
alice_other.login("security_alice", third_password)
alice.call("DELETE", "/sessions", 204)
alice.call("GET", "/session", 401)
alice_other.call("GET", "/session", 401)
# Verifikasi proxy yang dipakai server Vite dev dan build preview K3s.
for frontend in (DEV, PREVIEW):
    BASE = frontend
    proxy = Client()
    for attempt in range(40):
        try:
            proxy.call("GET", "/session", 401)
            break
        except urllib.error.URLError:
            if attempt == 39:
                raise
            time.sleep(.25)
    proxy.login("security_alice", third_password)
    proxy.call("GET", "/sessions", 200)
    proxy.call("POST", "/logout", 204)
    proxy.call("GET", "/session", 401)
print("Proxy Vite dev dan preview lulus: login, daftar sesi, CSRF, logout.")
print("API lulus: sesi, CSRF, role per request, cakupan own/all/role, audit, dan penggantian/reset password.")
