import assert from "node:assert/strict";
import { afterEach, test, vi } from "vitest";
afterEach(() => vi.restoreAllMocks());
import { clearCSRFToken, requestFormData, requestJson } from "../src/services/apiClient.js";

test("cookie dipulihkan dengan CSRF, termasuk untuk multipart dan pencabutan sesi", async () => {
  const sent = [];
  vi.spyOn(globalThis, "fetch").mockImplementation( async (path, options) => {
    sent.push({ path, options });
    if (path === "/session") {
      return Response.json({ user: { user_id: 1 }, csrf_token: "csrf-from-session" });
    }
    return new Response(null, { status: 204 });
  });

  await requestJson("/session");
  await requestJson("/todos/1", { method: "PATCH", body: { title: "Catatan" } });
  await requestFormData("/pages/1/images", { body: new FormData() });
  await requestJson("/reset-password", { method: "POST", body: { email: "person@example.test" } });
  await requestJson("/logout", { method: "POST" });
  await requestJson("/sessions", { method: "DELETE" });

  assert.deepEqual(sent.map(({ options }) => options.headers.get("X-CSRF-Token")),
    [null, "csrf-from-session", "csrf-from-session", null, "csrf-from-session", null]);
  assert.equal(sent[2].options.headers.has("Content-Type"), false);
  assert.equal(sent[2].options.credentials, "include");
  clearCSRFToken();
});
