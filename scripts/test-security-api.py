"""Uji kontrak keamanan melalui HTTP dan database Docker sementara."""
import base64
import hmac
import http.cookiejar
import hashlib
import json
import os
from pathlib import Path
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
    def __init__(self, bearer=None, *, base=BASE):
        self.base = base
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar))
        self.bearer = bearer
        self.csrf = None

    def call(self, method, path, expected, payload=None, *, csrf=True, origin=None, multipart=None):
        headers = {"Origin": origin or self.base} if origin != "" else {}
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
        request = urllib.request.Request(self.base + path, data=data, headers=headers, method=method)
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


def play_as_guest(client):
    guest_path = "/api/minesweeper/casual/games"
    game = client.call("POST", guest_path, 201, {})
    board = client.call("POST", f"{guest_path}/{game['id']}/moves", 200,
                        {"action": "reveal", "row": 4, "column": 4})
    assert board["cells"][40]["number"] == 0
    client.call("GET", "/session", 401)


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
    account = public.call("POST", "/signup", 201, {
        "username": name, "email": name + "@example.test", "password": password, "profile": {},
    })
    assert account["role"]["role_name"] == "user"
    return account["user_id"]


alice_id = signup("security_alice")
bob_id = signup("security_bob")
carol_id = signup("security_carol")
alice, alice_other, bob, carol = Client(), Client(), Client(), Client()
alice.login("security_alice", password)

if os.environ.get("TEST_MINESWEEPER") == "1":
    health = "/api/health/minesweeper"
    assert admin.call("GET", health, 200)["status"] == "ok"
    alice.call("GET", health, 403)
    account_endpoint = "/api/minesweeper/account/games"
    public.call("POST", "/api/minesweeper/casual/games", 403, {}, origin="https://untrusted.invalid")
    play_as_guest(public)
    public.call("POST", account_endpoint, 401, {})
    alice.call("POST", account_endpoint, 403, {}, csrf=False)
    alice.call("POST", account_endpoint, 403, {}, origin="https://untrusted.invalid")
    saved = alice.call("POST", account_endpoint, 201, {"difficulty": "beginner"})
    assert alice.call("GET", "/api/minesweeper/account/current", 200)["id"] == saved["id"]
    action = {"action": "reveal", "row": 4, "column": 4}
    bob.login("security_bob", password)
    bob.call("POST", f"{account_endpoint}/{saved['id']}/moves", 404, action)
    board = alice.call("POST", f"{account_endpoint}/{saved['id']}/moves", 200, action)
    assert board["cells"][40]["number"] == 0
    overview = alice.call("GET", "/api/minesweeper/account/dashboard", 200)
    assert "statistics" in overview and "ranking" in overview
    # Database KevInside milik fixture ini sementara. Cabut izin role tanpa
    # mengubah sesi untuk memastikan backend memeriksa izin pada tiap request.
    role_permission = """
        SELECT r.role_id, p.permission_id FROM public."role" r
        CROSS JOIN public.rbac_permissions p
        WHERE r.role_name = 'user' AND p.feature = 'minesweeper' AND p.action = 'read'
    """
    def set_game_permission(sql):
        subprocess.run(
            ["docker", "exec", CONTAINER, "psql", "-q", "-v", "ON_ERROR_STOP=1",
             "-U", "kevinside", "-d", "kevinside", "-c", sql],
            check=True,
        )
    admin_player_id = signup("security_minesweeper_admin")
    set_game_permission(f"""
        UPDATE public."user"
        SET role_id = (SELECT role_id FROM public."role" WHERE role_name = 'admin' AND NOT is_deleted)
        WHERE user_id = {int(admin_player_id)}
    """)
    admin_player = Client()
    admin_player.login("security_minesweeper_admin", password)
    admin_game = admin_player.call("POST", account_endpoint, 201, {"difficulty": "beginner"})
    assert admin_player.call("GET", "/api/minesweeper/account/current", 200)["id"] == admin_game["id"]
    admin_player.call("POST", "/logout", 204)
    set_game_permission(f"DELETE FROM public.rbac_role_permissions WHERE (role_id, permission_id) IN ({role_permission})")
    try:
        alice.call("GET", "/api/minesweeper/account/dashboard", 403)
        alice.call("POST", account_endpoint, 403, {})
    finally:
        set_game_permission(f"""
            INSERT INTO public.rbac_role_permissions (role_id, permission_id, scope)
            SELECT source.role_id, source.permission_id, 'own' FROM ({role_permission}) source
        """)
    print("Minesweeper: mode tamu, sesi, CSRF/origin, RBAC, resume, dan kepemilikan lulus.")
    # Skenario setelah blok ini mengharapkan Bob belum memiliki sesi dan Alice
    # baru mempunyai satu sesi. Cabut sesi tambahan Bob sebelum melanjutkan.
    bob.call("POST", "/logout", 204)
    bob = Client()
alice_other.login("security_alice", password)
bob.login("security_bob", password)
carol.login("security_carol", password)
sessions = alice.call("GET", "/sessions", 200)["sessions"]
assert len(sessions) == 2 and sum(s["current"] for s in sessions) == 1
# Draft pribadi, kontrol revisi dan penghapusan logis.
template_path = "/api/documents/templates/0/file"
public.call("GET", template_path, 401)
blocked = alice.call("POST", "/api/documents/templates", 403, multipart=b"test")
assert blocked["error"] == "Unggah template dinonaktifkan."
with alice.opener.open(BASE + template_path, timeout=15) as response:
    assert response.headers.get_content_type() == "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
    assert response.headers.get_content_disposition() == "attachment"
    assert response.headers["X-Content-Type-Options"] == "nosniff"
    assert "no-store" in response.headers["Cache-Control"]
    assert response.read() == (Path(__file__).resolve().parents[1] / "backend/internal/documents/undangan.docx").read_bytes()

docs = "/api/documents/drafts"
public.call("GET", docs, 401)
doc = dict(title="Surat contoh", state={"fields": {"event": "Surat contoh"}})
alice.call("POST", docs, 403, doc, csrf=False)
created = alice.call("POST", docs, 201, doc)


def matches(client, term, feature):
    return [item for item in client.call("GET", "/search?q=" + term, 200)["workspace"]
            if item["feature"] == feature]


assert matches(alice, "contoh", "documents")[0]["id"] == created["id"]
assert not matches(bob, "contoh", "documents")
assert any(i["title"] == doc["title"] for i in alice.call("GET", "/api/dashboard/summary", 200)["workspace"])
assert not any(i["title"] == doc["title"] for i in bob.call("GET", "/api/dashboard/summary", 200)["workspace"])
draft_path = docs + "/" + str(created["id"])
bob.call("GET", draft_path, 404)
bob.call("PUT", draft_path, 409, created)
assert bob.call("GET", docs, 200) == []
newest = alice.call("POST", docs, 201, dict(doc, title="Surat terbaru"))
saved = alice.call("PUT", draft_path, 200, created)
summary = alice.call("GET", "/api/dashboard/summary", 200)["workspace"]
assert [row["id"] for row in summary if row["feature"] == "documents"] == [newest["id"], created["id"]]
alice.call("DELETE", docs + "/" + str(newest["id"]) + "?revision=" + str(newest["revision"]), 204)
alice_other.call("PUT", draft_path, 409, created)
alice.call("DELETE", draft_path + "?revision=" + str(saved["revision"]), 204)
alice.call("GET", draft_path, 404)
assert not matches(alice, "contoh", "documents")
print("Draft Dokumen: sesi, CSRF, versi dan kepemilikan lulus.")

# Agenda bersifat pribadi. Tab lama tidak boleh menimpa perubahan atau menghapus data.
trips = "/api/trips"
public.call("GET", trips, 401)
activity = dict(title="Kereta", category="transport", date="2027-04-02", clock="09:15", cost=175000)
trip = dict(title="Akhir pekan", destination="Solo", start="2027-04-02", end="2027-04-03", budget=500000, items=[activity])
alice.call("POST", trips, 403, dict(plan=trip), csrf=False)
alice.call("POST", trips, 400, dict(plan=dict(trip, items=[dict(activity, cost=-1)])))
journey = alice.call("POST", trips, 201, dict(plan=trip))
assert matches(alice, "kereta", "activities")[0]["position"] == 1
assert matches(alice, "Solo", "trips")[0]["id"] == journey["id"]
assert not matches(bob, "kereta", "activities")
created_at = journey["createdAt"]
assert created_at
detail = trips + "/" + str(journey["id"])
schedule = trips + "/agenda?from=2027-04-02&until=2027-04-04"
assert not bob.call("GET", schedule, 200)
assert not admin.call("GET", schedule, 200)
entries = alice.call("GET", schedule, 200)
assert len(entries) == 1 and entries[0]["title"] == "Kereta" and "cost" not in entries[0]
alice.call("PUT", detail, 400, dict(journey, plan=dict(trip, expenses=[dict(title="Tol", cost=1, activity=2)])))
journey["plan"]["expenses"] = [dict(title="Tol", cost=5000, activity=1)]
journey["plan"]["hideCalendar"] = True
assert alice.call("GET", trips, 200)[0]["plan"]["items"] is None
assert not bob.call("GET", trips, 200)
bob.call("GET", detail, 404)
admin.call("GET", detail, 404)
bob.call("PUT", detail, 409, journey)
bob.call("DELETE", detail + "?revision=1", 409)
journey["plan"]["items"][0]["paid"] = True
journey["createdAt"] = None
assert alice.call("PUT", detail, 200, journey)["createdAt"] == created_at
assert alice.call("GET", detail, 200)["createdAt"] == created_at
assert not alice.call("GET", schedule, 200)
alice.call("PUT", detail, 409, journey)
assert alice.call("GET", detail, 200)["plan"]["items"][0]["paid"]
alice.call("DELETE", detail + "?revision=1", 409)
alice.call("DELETE", detail + "?revision=2", 204)
alice.call("GET", detail, 404)
assert not alice.call("GET", trips, 200)
print("Itinerary, privasi akun dan revisi lulus.")

# Resolusi dan surat tersegel harus tetap privat, termasuk saat dua tab menyimpan.
annual = "/api/resolutions/2099"
public.call("GET", annual, 401)
goal = dict(title="Baca", area=1, unit="buku", target=12, done=1)
plan = dict(goals=[goal], revision=0, letter="Pesan masa depan")
alice.call("PUT", annual, 403, plan, csrf=False)
alice.call("PUT", annual, 400, dict(plan, goals=[dict(goal, start=12)]))
saved = alice.call("PUT", annual, 200, plan)
assert matches(alice, "Baca", "resolutions")[0]["id"] == 2099
assert not matches(alice, "Pesan", "resolutions")
assert saved["sealed"] and "letter" not in saved
alice_other.call("PUT", annual, 409, plan)
alice.call("PUT", annual, 409, dict(plan, revision=1))
alice.call("PUT", annual, 200, dict(revision=1, goals=[dict(goal, done=2)]))
saved = alice.call("GET", annual, 200)
assert saved["goals"][0]["done"] == 2 and saved["sealed"] and "letter" not in saved
assert bob.call("GET", annual, 200)["goals"] == []
weight = dict(goal, unit="kg", start=80, target=70, done=75.5)
bob.call("PUT", annual, 200, dict(revision=0, goals=[weight]))
assert bob.call("GET", annual, 200)["goals"] == [weight]
assert alice.call("GET", "/api/resolutions/2098", 200)["goals"] == []
# Ujian hanya memakai identitas sesi. Penugasan dan jawaban tidak lintas akun.
exam_api = "/api/exams/"
public.call("POST", exam_api+"home", 401, {})
alice.call("POST", exam_api+"home", 403, {}, csrf=False)
alice.call("POST", exam_api+"question", 403, {})
if os.getenv("TEST_UJIAN") == "1":
    alice.call("GET",exam_api+"participants",403)
    assert any(u["id"] == alice_id for u in admin.call("GET",exam_api+"participants",200))
    with alice.opener.open(BASE+exam_api+"ui/index.html", timeout=5) as response:
        assert b"/api/exams/ui/assets/" in response.read()
admin.call("POST", exam_api+"question", 200, {
    "id":"demo", "kind":"choice", "prompt":"2 + 3", "active":True, "items":["4","5"], "key":[1]})
exam_id = admin.call("POST", exam_api+"exam", 200, {
    "title":"Latihan", "ids":["demo"], "minutes":5, "tries":1, "passing":70, "count":1})
assignment = {"user":alice_id,"exam":exam_id,"on":True}
alice.call("POST", exam_api+"assign", 403, assignment)
admin.call("POST", exam_api+"assign", 200, assignment)
assert bob.call("POST", exam_api+"home", 200, {})["exams"] == []
bob.call("POST", exam_api+"start", 404, {"id":exam_id})
student = alice.call("POST", exam_api+"home", 200, {})
assert "bank" not in student and "ids" not in student["exams"][0]
attempt = alice.call("POST", exam_api+"start", 200, {"id":exam_id})
assert "key" not in attempt["questions"][0]
answer = {"id":attempt["id"], "answers":{"demo":[1]}, "marks":[]}
bob.call("POST", exam_api+"run", 404, answer)
bob.call("POST", exam_api+"submit", 404, answer)
alice.call("POST", exam_api+"save", 200, answer)
assert alice.call("POST", exam_api+"start", 200, {"id":exam_id})["answers"] == answer["answers"]
result = alice.call("POST", exam_api+"submit", 200, answer)
assert result["score"] == 100 and "key" not in result["questions"][0]
alice.call("POST", exam_api+"grade", 403, answer)
alice.call("POST", exam_api+"start", 400, {"id":exam_id})
assert admin.call("POST", exam_api+"run", 200, answer)["questions"][0]["key"] == [1]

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
profile_path = f"/user/{alice_id}"
alice.call("PATCH", profile_path, 403, {"profile": {"job": "Uji"}}, csrf=False)
bob.call("PATCH", profile_path, 403, {"profile": {"job": "Uji"}})
alice.call("PATCH", profile_path, 400, {"role": "admin"})
alice.call("PATCH", profile_path, 400, {"profile": {"phone": "0" * 41}})
profile = alice.call("PATCH", profile_path, 200, {
    "profile": {"hobbies": "  Membaca  ", "phone": "+628123", "job": "Engineer"},
})["profile"]
assert profile == {"hobbies": "Membaca", "phone": "+628123", "job": "Engineer"}
assert alice.call("PATCH", profile_path, 200, {"profile": {"phone": ""}})["profile"] == {
    "hobbies": "Membaca", "phone": "", "job": "Engineer",
}
assert alice.call("GET", profile_path, 200)["profile"]["phone"] == ""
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
admin.call("POST",exam_api+"image",400,base64.b64encode(png[:24]).decode())
digest = admin.call("POST", exam_api+"image", 200, base64.b64encode(png).decode())
diagram = exam_api+"images/"+digest
bob.call("GET", diagram, 404)
alice.call("GET", diagram, 404)
public.call("GET", diagram, 401)
bank = [{"id":"essay", "kind":"essay", "prompt":"Jelaskan", "active":True, "images":[digest]},
        {"id":"match", "kind":"match", "prompt":"Pasangkan", "active":True,
         "items":["a","b"], "groups":["A","B"], "key":[0,1]}]
assert admin.call("POST", exam_api+"import", 200, bank) == 2
assert admin.call("POST", exam_api+"import", 200, bank) == 0
second = admin.call("POST", exam_api+"exam", 200, {
    "title":"Ujian", "ids":["essay","match"], "minutes":5, "tries":2, "passing":70, "count":2, "review":True})
assignment["exam"] = second
admin.call("POST", exam_api+"assign", 200, assignment)
run_id = alice.call("POST", exam_api+"start", 200, {"id":second})["id"]
with alice.opener.open(BASE+diagram, timeout=5) as response:
    assert response.headers.get_content_type() == "image/png"
    assert response.headers.get("X-Content-Type-Options") == "nosniff"
    assert response.headers.get("Cache-Control") == "private, no-store"
    assert response.read() == png
bob.call("GET", diagram, 404)
admin.call("POST", exam_api+"assign", 200, dict(assignment,on=False))
alice.call("POST", exam_api+"start", 404, {"id":second})
pending = alice.call("POST", exam_api+"submit", 200, {
    "id":run_id, "answers":{"essay":"Jawaban","match":[0,1]}, "marks":[]})
assert pending["pending"] and pending["score"] is None
assert admin.call("POST", exam_api+"grade", 200, {"id":run_id, "grades":{"essay":0}})["score"] == 50
assert alice.call("POST", exam_api+"run", 200, {"id":run_id})["scores"] == [0,1]
# Waktu habis mengunci jawaban tersimpan walaupun klien mencoba menggantinya.
admin.call("POST", exam_api+"assign", 200, assignment)
last = alice.call("POST", exam_api+"start", 200, {"id":second})
saved_answers = {"essay":"Tersimpan", "match":[0,1]}
alice.call("POST", exam_api+"save", 200, {"id":last["id"],"answers":saved_answers,"marks":["essay"]})
subprocess.run(["docker", "exec", CONTAINER, "psql", "-q", "-v", "ON_ERROR_STOP=1",
                "-U", "kevinside", "-d", "ujian_soal" if os.getenv("TEST_UJIAN") == "1" else "kevinside", "-c",
                f"UPDATE exam_runs SET deadline=1 WHERE id={int(last['id'])}"], check=True)
late = alice.call("POST", exam_api+"submit", 200, {"id":last["id"],"answers":{},"marks":[]})
assert late["finished"] == 1 and late["answers"] == saved_answers
print("Ujian Soal lulus untuk penugasan, isolasi, diagram, penilaian dan batas percobaan.")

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
assert matches(alice, "Rapat", "calendar")[0]["id"] == event["event_id"]
assert not matches(bob, "Rapat", "calendar")
assert event["tags"] == ["Tim"]
links = "/api/resolutions/links/"
calendar_link = links + "calendar?ids=" + str(event["event_id"])
public.call("GET", calendar_link, 401)
assert alice.call("GET", calendar_link, 200)[0]["title"] == meeting["title"]
assert bob.call("GET", calendar_link, 200) == []
assert admin.call("GET", calendar_link, 200) == []
alice.call("GET", links+"calendar?ids=-1", 400)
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
widget_root = "/api/dashboard/calendar?"
widget_path = widget_root + urlencode({
    "from": "2026-12-06T00:00:00+07:00", "until": "2026-12-09T00:00:00+07:00",
})
alice.call("GET", widget_root + agenda_path.split("?")[1], 400)
for client in (alice, admin):
    widget = client.call("GET", widget_path, 200)
    assert event["event_id"] in [row["event_id"] for row in widget["events"]]
    assert task in [row["todo_id"] for row in widget["tasks"]]
widget = bob.call("GET", widget_path, 200)
assert not widget["events"] and task not in [row["todo_id"] for row in widget["tasks"]]

# Hanya restore yang berizin dapat mengaktifkan acara beserta lampiran yang masih tersimpan.
if MINIO:
    retained = alice.call("POST", files_path, 201, multipart=png)
alice.call("DELETE", event_path, 204)
assert not alice.call("GET", agenda_path, 200)["events"]
assert not alice.call("GET", widget_path, 200)["events"]
alice.call("GET", files_path, 404)
bob.call("GET", "/trash/calendar", 403)
assert event["event_id"] in [row["event_id"] for row in admin.call("GET", "/trash/calendar", 200)["items"]]
calendar_restore = f"/trash/calendar/{event['event_id']}/restore"
bob.call("POST", calendar_restore, 403)
admin.call("POST", calendar_restore, 204)
assert event["event_id"] in [row["event_id"] for row in alice.call("GET", agenda_path, 200)["events"]]
admin.call("POST", calendar_restore, 404)
if MINIO:
    retained_path = f"{files_path}/{retained['attachment_id']}"
    alice.call("GET", retained_path, 200)
    alice.call("DELETE", retained_path, 204)
alice.call("DELETE", event_path, 204)
alice.call("DELETE", f"/todos/{task}", 204)
print("Kalender: izin, widget, lampiran, soft delete, dan pemulihan lulus.")


page = alice.call("POST", "/pages", 201, {
    "title": "Security test", "content": {"version": 1, "blocks": []},
})["page_id"]
page_link = links + "pages?ids=" + str(page)
assert alice.call("GET", page_link, 200) == [dict(id=page,title="Security test")]
assert bob.call("GET", page_link, 200) == []
assert alice.call("GET", links+"pages", 200)
linked = dict(goal, pages=[page], events=[event["event_id"]])
alice.call("PUT", annual, 400, dict(revision=2, goals=[dict(linked,pages=[page,page])]))
alice.call("PUT", annual, 200, dict(revision=2, goals=[linked]))
assert alice.call("GET", annual, 200)["goals"] == [linked]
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
assert not matches(alice, "Baca", "resolutions")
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

# Widget tidak boleh memperluas cakupan sumber, sekalipun role boleh melihat semua agenda.
admin.call("POST", calendar_restore, 204)
calendar_viewer = admin.call("POST", "/api/rbac/roles", 200, {
    "role_name": "security_calendar_viewer", "role_description": "Calendar widget scope",
    "permissions": [
        {"feature": "dashboard_calendar", "action": "read", "scope": "role", "target_role_ids": [alice_role, carol_role]},
        {"feature": "calendar", "action": "read", "scope": "role", "target_role_ids": [alice_role]},
    ],
})["role_id"]
assign(bob_id, calendar_viewer)
widget = bob.call("GET", widget_path, 200)
assert [row["event_id"] for row in widget["events"]] == [event["event_id"]]
assert not widget["tasks"]
admin.call("PATCH", f"/api/rbac/roles/{calendar_viewer}", 200, {
    "role_name": "security_calendar_viewer", "role_description": "Calendar widget scope",
    "permissions": [
        {"feature": "dashboard_calendar", "action": "read", "scope": "role", "target_role_ids": [carol_role]},
        {"feature": "calendar", "action": "read", "scope": "all"},
    ],
})
assert not bob.call("GET", widget_path, 200)["events"]
admin.call("DELETE", event_path, 204)

# Uji endpoint fitur yang terdaftar dengan role tanpa izin. Handler harus menolak
# sebelum membaca body atau menyentuh data, termasuk URL API yang dibuka langsung.
empty_role = admin.call("POST", "/api/rbac/roles", 200, {
    "role_name": "security_no_access", "role_description": "No access", "permissions": [],
})["role_id"]
assign(bob_id, empty_role)
denied_routes = [
    ("GET", "/api/dashboard/summary"), ("GET", widget_path), ("GET", "/audit-logs"),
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
for endpoint in ["todos", "pages", "snippets", "calendar"]:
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
bob.call("PATCH", f"/api/rbac/users/{carol_id}/role", 403, {"role_id": alice_role})
bob.call("GET", "/api/rbac/users", 403)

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
# Pakai akun admin dengan sesi nyata. Token dev tidak berwenang mengubah status TOTP.
mfa_admin_id = signup("security_mfa_admin")
mfa_target_id = signup("security_mfa_user")
built_in_admin = next(role["role_id"] for role in admin.call("GET", "/api/rbac/roles", 200) if role["role_name"] == "admin")
assign(mfa_admin_id, built_in_admin)
real_admin = Client()
real_admin.login("security_mfa_admin", password)
mfa_account = Client()
mfa_account.login("security_mfa_user", password)
mfa_policy = f"/api/rbac/users/{mfa_target_id}/totp"
admin.call("PATCH", mfa_policy, 403, {"required": True})
mfa_account.call("GET", "/api/rbac/totp", 403)
real_admin.call("PATCH", mfa_policy, 403, {"required": True}, csrf=False)
real_admin.call("PATCH", mfa_policy, 204, {"required": True})
mfa_account.call("GET", "/session", 401)


def login_step(client, name, status=202):
    return client.call("POST", "/login", status, {"username": name, "password": password})


def current_code(setup_key):
    step = int(time.time()) // 30
    digest = hmac.digest(base64.b32decode(setup_key), struct.pack(">Q", step), "sha1")
    offset = digest[-1] & 15
    return f"{(struct.unpack('>I', digest[offset:offset+4])[0] & 0x7fffffff) % 1000000:06d}"


def verify_step(client, challenge, code, status=200, **kwargs):
    return client.call("POST", "/login/totp", status, {"challenge_token": challenge["challenge_token"], "code": code}, **kwargs)


mfa = login_step(mfa_account, "security_mfa_user")
assert mfa["setup_required"] and base64.b64decode(mfa["qr_code_png"]).startswith(b"\x89PNG")
mfa_account.call("GET", "/session", 401)
verify_step(mfa_account, mfa, "000000", 403, origin="https://untrusted.invalid")
code = current_code(mfa["setup_key"])
recovery = verify_step(mfa_account, mfa, code)["recovery_codes"]
assert len(recovery) == 8 and len(set(recovery)) == 8
mfa_account.csrf = mfa_account.call("GET", "/session", 200)["csrf_token"]
assert mfa_account.call("GET", "/api/profile/totp", 200)["admin_required"]
mfa_account.call("PATCH", "/api/profile/totp", 403, {"required": False, "current_password": password, "code": recovery[1]})
verify_step(mfa_account, mfa, code, 401)
fresh = Client()
challenge = login_step(fresh, "security_mfa_user")
assert not challenge["setup_required"] and "setup_key" not in challenge and "qr_code_png" not in challenge
verify_step(fresh, challenge, code, 401)
assert "recovery_codes" not in verify_step(fresh, challenge, recovery[0])
assert any(row["user_id"] == mfa_target_id and row["enrolled"] for row in real_admin.call("GET", "/api/rbac/totp", 200))
verify_step(fresh, login_step(fresh, "security_mfa_user"), recovery[0], 401)
# Percobaan dari challenge berbeda tetap memakai kuota yang sama untuk satu akun.
for attempt in range(4):
    verify_step(fresh, login_step(fresh, "security_mfa_user"), "invalid", 429 if attempt == 3 else 401)
login_step(fresh, "security_mfa_user", 429)
real_admin.call("PATCH", mfa_policy, 204, {"required": False})
mfa_account.call("GET", "/session", 401)
login_step(mfa_account, "security_mfa_user", 200)

# Admin dapat mewajibkan TOTP untuk dirinya. Sesi lama tidak dapat dihidupkan kembali.
real_admin.call("PATCH", f"/api/rbac/users/{mfa_admin_id}/totp", 204, {"required": True})
real_admin.call("GET", "/session", 401)
admin_setup = login_step(real_admin, "security_mfa_admin")
admin_codes = verify_step(real_admin, admin_setup, current_code(admin_setup["setup_key"]))["recovery_codes"]
real_admin.csrf = real_admin.call("GET", "/session", 200)["csrf_token"]
builtin_id = admin.call("GET", "/session", 200)["user"]["user_id"]
real_admin.call("PATCH", f"/api/rbac/users/{builtin_id}/totp", 204, {"required": True})
admin.call("GET", "/session", 401)
real_admin.call("PATCH", f"/api/rbac/users/{builtin_id}/totp", 204, {"required": False})
real_admin.call("PATCH", "/api/profile/totp", 200, {
    "required": False, "current_password": password, "code": admin_codes[0],
})
real_admin.call("GET", "/session", 401)
login_step(real_admin, "security_mfa_admin", 200)

# Akun biasa dapat memilih MFA sendiri, dengan password dan kode untuk menonaktifkannya.
self_user = public.call("POST", "/signup", 201, {
    "username": "security_mfa_self", "email": "security_mfa_self@example.test",
    "password": password, "profile": {}, "role": "admin",
})
assert self_user["role"]["role_name"] == "user"
self_client = Client()
self_client.login("security_mfa_self", password)
self_client.call("PATCH", "/api/profile/totp", 403, {"required": True, "current_password": password}, csrf=False)
self_client.call("PATCH", "/api/profile/totp", 401, {"required": True, "current_password": "incorrect"})
change = self_client.call("PATCH", "/api/profile/totp", 200, {"required": True, "current_password": password})
assert change["changed"]
self_client.call("GET", "/session", 401)
self_setup = login_step(self_client, "security_mfa_self")
self_backup = verify_step(self_client, self_setup, current_code(self_setup["setup_key"]))["recovery_codes"]
self_client.csrf = self_client.call("GET", "/session", 200)["csrf_token"]
assert self_client.call("GET", "/api/profile/totp", 200) == {
    "required": True, "enrolled": True, "admin_required": False,
}
self_client.call("PATCH", "/api/profile/totp", 401, {"required": False, "current_password": password})
assert self_client.call("PATCH", "/api/profile/totp", 200, {
    "required": False, "current_password": password, "code": self_backup[0],
})["changed"]
self_client.call("GET", "/session", 401)
login_step(self_client, "security_mfa_self", 200)
print("TOTP lulus: enrolmen, QR, cookie setelah verifikasi, kode pemulihan, replay, rate limit, RBAC, pencabutan sesi.")

# Verifikasi proxy yang dipakai server Vite dev dan build preview K3s.
for frontend in (DEV, PREVIEW):
    proxy = Client(base=frontend)
    for attempt in range(40):
        try:
            proxy.call("GET", "/session", 401)
            break
        except urllib.error.URLError:
            if attempt == 39:
                raise
            time.sleep(.25)
    if os.environ.get("TEST_MINESWEEPER") == "1":
        play_as_guest(proxy)
    proxy.login("security_alice", third_password)
    proxy.call("GET", "/sessions", 200)
    proxy.call("POST", "/logout", 204)
    proxy.call("GET", "/session", 401)
print("Proxy Vite dev dan preview lulus: login, daftar sesi, CSRF, logout.")
print("API lulus: sesi, CSRF, role per request, cakupan own/all/role, audit, dan penggantian/reset password.")
