<template>
  <svg viewBox="0 0 520 300" aria-hidden="true">
    <defs>
      <linearGradient id="top" x2="1" y2="1">
        <stop stop-color="#eef6ff" />
        <stop offset="1" stop-color="#91a2ff" />
      </linearGradient>
      <linearGradient id="edge">
        <stop stop-color="#536cea" />
        <stop offset=".5" stop-color="#758aff" />
        <stop offset=".51" stop-color="#3549ba" />
        <stop offset="1" stop-color="#1c308c" />
      </linearGradient>
      <g id="box">
        <path
          fill="url(#edge)"
          d="M-77 0v22q0 5 6 8l64 32q7 4 14 0l64-32q6-3 6-8V0Z"
        />
        <path
          fill="url(#top)"
          stroke="white"
          d="M-73 -4l66-33q7-4 14 0l66 33q8 4 0 8L7 37q-7 4-14 0L-73 4q-8-4 0-8Z"
        />
        <path
          stroke="#122880"
          stroke-width="10"
          stroke-dasharray="5 3"
          d="M-68 18l46 23"
        />
        <path
          stroke="#55ffdc"
          stroke-width="5"
          stroke-dasharray="4 3"
          d="M15 46l18-9"
        />
      </g>
      <g id="node">
        <use href="#box" />
        <path
          stroke="#455ac6"
          stroke-width="5"
          fill="none"
          d="M-28 0h56M0-15v30M-20-6l-9 6 9 6M20-6l9 6-9 6"
        />
      </g>
    </defs>
    <g stroke="#70e5da" stroke-width="2" fill="none">
      <path
        d="M80 89v81l180 90 180-90V89M80 89l360 90M440 89L80 179M260 38v215"
        stroke-dasharray="6 5"
      />
    </g>
    <use
      v-for="p in ['80 74', '440 74', '260 35', '80 175', '440 175', '260 248']"
      :key="p"
      href="#node"
      :transform="'translate(' + p + ') scale(.63)'"
    />
    <use href="#box" x="260" y="140" />
    <use href="#box" x="260" y="108" />
    <use href="#box" x="260" y="76" />
    <path
      stroke="#374fce"
      stroke-width="8"
      fill="none"
      d="M230 76l23 12 38-24"
    />
  </svg>
</template>
