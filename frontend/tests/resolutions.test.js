import { expect, it } from "vitest";
import { stats } from "../src/pages/resolutionStats.js";

it("menghitung XP dari progres aktual tanpa bonus berulang", () => {
  expect(stats([])).toMatchObject({ level: 1, rank: "E", progress: 0 });
  const goal = { done: 1, target: 3 };
  expect(stats([goal]).xp).toBe(33);
  const done = { done: 1, target: 1 };
  expect(stats([done, goal])).toMatchObject({ level: 2, complete: 1, rank: "D", progress: 66 });
  expect(stats(Array(6).fill(done))).toMatchObject({ rank: "S", progress: 100 });
});
