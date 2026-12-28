import assert from "node:assert/strict";
import { test } from "vitest";
import { navigationFor, mayOpenRoute } from "../src/router/privateNavigation.js";
import { uploadBank } from "../src/pages/exams/importBank.js";

test("Ujian Soal memerlukan izin di menu dan URL langsung", () => {
  assert.equal(mayOpenRoute("dashboard-exams", () => false), false);
  const exams = (feature) => feature === "exams";
  assert.equal(mayOpenRoute("dashboard-exams", exams), true);
  assert.equal(navigationFor(exams)[0].items[0].route, "/dashboard/ujian-soal");
});

test("impor mengabaikan berkas lain dan berhenti bila diagram hilang", async () => {
  const file = { name: "ccna.json", webkitRelativePath: "bank/ccna.json",
    text: async () => '[{"id":"1","images":["a.png"]}]' };
  const api = async (action, data) => {
    assert.equal(action, "import");
    assert.deepEqual(data, [{id:"1", images:[]}]);
    return 1;
  };
  await assert.rejects(uploadBank([file], api), /diagram/);
  file.text = async () => '[{"id":"1"}]';
  assert.equal(await uploadBank([file, {name:"other"}], api), 1);
});
