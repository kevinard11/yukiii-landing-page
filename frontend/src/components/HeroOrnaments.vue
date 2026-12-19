<template>
  <div class="hero-ornaments" aria-hidden="true">
    <svg class="upper" viewBox="0 0 620 60" fill="none">
      <path fill="var(--ribbon)" opacity=".23" d="M105 0Q185 46 275 23T465 33Q545 69 620 36V0Z" />
      <path fill="var(--ribbon)" opacity=".46" d="M218 0C320 53 388 -22 493 18Q570 50 620 22V0Z" />
      <path fill="var(--accent)" opacity=".65" d="M394 0C486 2 538 86 620 44V0Z" />
      <path stroke="var(--ribbon)" stroke-width="2" d="M150 0C284 93 353 -24 480 25Q564 60 620 14" />
      <path class="spark" fill="var(--spark)" d="M68 12Q70 25 83 27Q70 29 68 42Q66 29 53 27Q66 25 68 12" />
      <circle cx="100" cy="38" r="4" fill="var(--accent)" />
      <circle cx="32" cy="20" r="3" fill="var(--ribbon)" />
      <path class="spark" stroke="white" stroke-width="2" stroke-linecap="round" d="M565 23h16m-8-8v16" />
    </svg>
    <svg class="lower" viewBox="0 0 620 60" fill="none">
      <path fill="var(--accent)" opacity=".42" d="M0 14Q65 -8 150 27T334 37Q416 21 492 60H0Z" />
      <path fill="var(--ribbon)" opacity=".58" d="M0 33C114 -7 153 81 279 46Q351 22 406 60H0Z" />
      <path fill="var(--ribbon)" opacity=".45" d="M0 52Q63 8 149 41T317 60H0Z" />
      <path stroke="var(--ribbon)" stroke-width="2" d="M0 23C100 -20 190 85 310 41Q398 10 448 60" />
      <circle cx="507" cy="29" r="6" stroke="var(--ribbon)" stroke-width="2" />
      <path class="spark" fill="var(--spark)" d="M547 18Q549 34 565 36Q549 38 547 54Q545 38 529 36Q545 34 547 18" />
      <circle cx="586" cy="25" r="4" fill="var(--accent)" />
    </svg>
  </div>
</template>

<style scoped>
.hero-ornaments {
  --ribbon: #7862ed;
  --accent: #46bfee;
  --spark: #f59648;
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: -1;
}
.tone-blue .hero-ornaments {
  --ribbon: #3282db;
  --accent: #29c6af;
  --spark: #e88350;
}
.tone-peach .hero-ornaments {
  --ribbon: #e87572;
  --accent: #ffb03a;
  --spark: #9561d6;
}
svg { position: absolute; width: min(65%, 620px); height: auto; }
.upper { top: 0; right: 0; }
.lower { bottom: 0; left: 0; }

/* Gelombang mengembang dari tepi, sehingga area baca tetap bebas. */
@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .upper { transform-origin: right top; }
  .lower { transform-origin: left bottom; }
  svg, .spark, circle {
    transition: transform 550ms cubic-bezier(.2, .75, .25, 1);
  }
  .spark, circle {
    transform-box: fill-box;
    transform-origin: center;
  }
  .hero-frame:hover .hero-slide[aria-hidden="false"] .upper {
    transform: scaleX(calc(1.07 + var(--hero-offset, 0) * .045));
  }
  .hero-frame:hover .hero-slide[aria-hidden="false"] .lower {
    transform: scaleX(calc(1.07 - var(--hero-offset, 0) * .045));
  }
  .hero-frame:hover .hero-slide[aria-hidden="false"] .spark {
    transform: rotate(135deg) scale(1.22);
    animation: shimmer 1.8s ease-in-out var(--shimmer-delay, 0ms) infinite;
  }
  .hero-frame:hover .hero-slide[aria-hidden="false"] circle {
    transform: translateY(-5px) scale(1.2);
    transition-delay: 90ms;
  }
  .lower { --shimmer-delay: 350ms; }

  @keyframes shimmer {
    50% { opacity: .58; }
  }
}

/* Sisakan sisi kanan bawah untuk tombol panah pada layar kecil. */
@media (max-width: 720px) {
  .upper { width: min(95%, 405px); }
  .lower { width: min(100% - 110px, 340px); }
}
</style>
