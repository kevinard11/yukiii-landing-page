import { expect, it } from "vitest";
import { stats, nextValue, progress, goalFromDraft } from "../src/pages/resolutionStats.js";

it("menghitung XP dari progres aktual tanpa bonus berulang", () => {
  expect(stats([])).toMatchObject({ level: 1, rank: "E", progress: 0 });
  const goal = { done: 1, target: 3 };
  expect(stats([goal]).xp).toBe(33);
  const done = { done: 1, target: 1 };
  expect(stats([done, goal])).toMatchObject({ level: 2, complete: 1, rank: "D", progress: 66 });
  expect(stats(Array(6).fill(done))).toMatchObject({ rank: "S", progress: 100 });
});

it("mendukung target turun, naik, pecahan dan batas XP", () => {
  const g = {start:80, target:70, done:75.5};
  expect(progress(g)).toBe(45);
  expect(nextValue(g)).toBe(74.5);
  expect(nextValue({...g, done:70.3})).toBe(70);
  expect(progress({...g, done:82})).toBe(0);
  expect(stats([{...g,done:69}])).toMatchObject({complete:1,xp:100});
  expect(progress({start:60,target:70,done:65})).toBe(50);
  expect(progress({start:10,target:0,done:1})).toBe(90);
});

it("menggunakan selisih pertama untuk kedua arah dan mempertahankan acuan saat edit", () => {
  for (const done of [60, 80]) {
    const goal = goalFromDraft({done, target:70});
    expect(progress(goal)).toBe(0);
    const halfway = goalFromDraft({done:(done+70)/2, target:70},goal);
    expect(progress(halfway)).toBe(50);
    expect(progress(goalFromDraft({done:70, target:70},halfway))).toBe(100);
  }
  expect(goalFromDraft({done:80,target:65},{target:90}).start).toBe(80);
  expect(goalFromDraft({done:6,target:12},{done:3,target:12}).start).toBe(0);
});
