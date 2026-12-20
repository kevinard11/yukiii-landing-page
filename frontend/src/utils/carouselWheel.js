export function createCarouselWheel(step) {
  let lastTime = -Infinity;
  let movedDirection = 0;
  let momentumSlowed = false;
  let distance = 0;

  return (event) => {
    if (event.ctrlKey || event.metaKey) return;
    const shifted = event.shiftKey && event.deltaX === 0;
    const dx = shifted ? event.deltaY : event.deltaX;
    if (!dx || (!shifted && Math.abs(dx) <= Math.abs(event.deltaY))) return;

    if (event.cancelable) event.preventDefault();
    // Mouse dapat melaporkan jarak dalam baris atau halaman, bukan piksel.
    const unit = event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? 100 : 1;
    const delta = dx * unit;
    const direction = Math.sign(delta);
    const paused = event.timeStamp - lastTime > 180;
    lastTime = event.timeStamp;

    // Satu sapuan bisa berlangsung lebih lama daripada animasi slide.
    // Abaikan ekor momentum sampai ada jeda, arah baru, atau dorongan
    // baru setelah gerakan melambat. Kursor boleh tetap di dalam hero.
    if (paused) {
      movedDirection = 0;
      momentumSlowed = false;
      distance = 0;
    }
    if (movedDirection) {
      if (Math.abs(delta) <= 4) momentumSlowed = true;
      if (momentumSlowed && Math.abs(delta) >= 18) {
        movedDirection = 0;
        distance = 0;
      } else if (direction === movedDirection) {
        distance = 0;
        return;
      }
    }
    if (distance * delta < 0) distance = 0;
    distance += delta;
    if (Math.abs(distance) >= 36) {
      movedDirection = direction;
      momentumSlowed = false;
      step(direction);
      distance = 0;
    }
  };
}
