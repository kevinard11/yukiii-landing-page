import { expect, test, vi } from "vitest";
import { createCarouselWheel } from "../src/utils/carouselWheel.js";

function wheel(deltaX, timeStamp, options = {}) {
  return { deltaX, deltaY: 0, timeStamp, cancelable: true, preventDefault: vi.fn(), ...options };
}

test("sapuan kecil dijumlahkan dan momentum tidak melewati slide berikutnya", () => {
  const step = vi.fn();
  const handle = createCarouselWheel(step);
  handle(wheel(18, 0));
  expect(step).not.toHaveBeenCalled();
  handle(wheel(20, 30));
  handle(wheel(80, 90));
  handle(wheel(40, 230));
  handle(wheel(-50, 500));
  expect(step.mock.calls).toEqual([[1], [-1]]);
});

test("scroll vertikal dan zoom tetap ditangani browser", () => {
  const step = vi.fn();
  const handle = createCarouselWheel(step);
  for (const event of [wheel(40, 0, { deltaY: 60 }), wheel(50, 50, { ctrlKey: true })]) {
    handle(event);
    expect(event.preventDefault).not.toHaveBeenCalled();
  }
  expect(step).not.toHaveBeenCalled();
});

test("Shift dan roda mouse mendukung satuan baris", () => {
  const step = vi.fn();
  const event = wheel(0, 0, { shiftKey: true, deltaMode: 1, deltaY: -3 });
  createCarouselWheel(step)(event);
  expect(event.preventDefault).toHaveBeenCalled();
  expect(step).toHaveBeenCalledWith(-1);
});

test("satu sapuan panjang hanya memindahkan satu slide walau animasi selesai", () => {
  const step = vi.fn();
  const handle = createCarouselWheel(step);
  for (let time = 0; time <= 1000; time += 100) handle(wheel(40, time));
  expect(step.mock.calls).toEqual([[1]]);
  handle(wheel(45, 1250));
  expect(step.mock.calls).toEqual([[1], [1]]);
});

test("momentum yang mereda diabaikan dan sapuan baru dapat langsung berbalik", () => {
  const step = vi.fn();
  const handle = createCarouselWheel(step);
  [100, 90, 80, 60, 50, 40, 20, 5, 1].forEach((dx, i) => handle(wheel(dx, i * 100)));
  expect(step).toHaveBeenCalledTimes(1);
  handle(wheel(60, 850));
  handle(wheel(-60, 950));
  expect(step.mock.calls).toEqual([[1], [1], [-1]]);
});

test("fluktuasi momentum dan pantulan kecil tidak dihitung sebagai sapuan baru", () => {
  const step = vi.fn();
  const handle = createCarouselWheel(step);
  [55, 75, 65, 58, 48, 45, 48, 43, 32, 18, 9, 3, -1, 2, 1].forEach((dx, i) => handle(wheel(dx, i * 70)));
  expect(step.mock.calls).toEqual([[1]]);
  handle(wheel(-18, 1000));
  handle(wheel(-20, 1020));
  expect(step.mock.calls).toEqual([[1], [-1]]);
});
