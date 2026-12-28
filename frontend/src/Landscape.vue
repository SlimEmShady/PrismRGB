<script setup lang="ts">
defineProps<{ colors: string[] }>();
function hills(seed: number, y: number) {
  let path = "M0 300 ";
  for (let i = 0; i <= 100; i++) {
    path +=
      "L" +
      i * 10 +
      " " +
      (y +
        12 * Math.sin(i / 4 + seed) +
        8 * Math.cos(i / 2 + seed) +
        5 * Math.sin(i * 9) -
        Math.abs(i - 66) * 1.3) +
      " ";
  }
  return path + "V300Z";
}
</script>
<template>
  <svg
    viewBox="0 0 1000 300"
    preserveAspectRatio="xMidYMid slice"
    width="100%"
    height="100%"
  >
    <defs>
      <linearGradient id="sky" x2="0" y2="1">
        <stop stop-color="#161241" />
        <stop
          v-for="(c, i) in colors"
          :key="i"
          :offset="0.12 + (0.56 * i) / Math.max(1, colors.length - 1)"
          :stop-color="c"
        />
        <stop offset="1" stop-color="#270e52" />
      </linearGradient>
      <linearGradient id="sun" x2="0" y2="1">
        <stop stop-color="#fff4af" />
        <stop offset="1" stop-color="#ff7963" />
      </linearGradient>
      <linearGradient id="shade">
        <stop stop-color="#110f20" />
        <stop offset=".62" stop-color="#110f20" stop-opacity="0" />
      </linearGradient>
      <radialGradient id="glow">
        <stop stop-color="#ffb448" />
        <stop offset="1" stop-color="#ff5734" stop-opacity="0" />
      </radialGradient>
      <clipPath id="disc"><circle cx="665" cy="142" r="85" /></clipPath>
      <g id="tree" fill="#100d22">
        <path d="M-8 230 Q-3 100 0 0 Q7 100 8 230Z" />
        <path
          v-for="i in 11"
          :key="i"
          d="M0 0Q40 -35 85 11L60 1L58 5L43 -3L45 2Q28 -6 0 0"
          :transform="
            'rotate(' +
            (i * 29 - 175) +
            ') scale(' +
            ((i % 3) * 0.15 + 0.67) +
            ')'
          "
        />
      </g>
    </defs>
    <rect width="1000" height="300" fill="url(#sky)" />
    <circle
      v-for="i in 84"
      :key="i"
      :cx="(i * 391) % 1000"
      :cy="(i * i * 7) % 127"
      :r="0.4 + (i % 4) * 0.25"
      fill="white"
      opacity=".6"
    />
    <circle cx="665" cy="142" r="200" fill="url(#glow)" />
    <g clip-path="url(#disc)" fill="url(#sun)">
      <rect x="570" y="52" width="190" height="82" />
      <rect
        v-for="i in 8"
        :key="i"
        x="570"
        :y="124 + i * 12"
        width="190"
        :height="11 - i * 0.9"
      />
    </g>
    <path :d="hills(1, 203)" fill="#651963" opacity=".78" />
    <path :d="hills(5, 224)" fill="#30144d" />
    <path d="M0 208H1000V300H0Z" fill="#211442" />
    <path
      v-for="i in 46"
      :key="i"
      :d="
        'M' +
        (641 + Math.cos(i * 25) * 23 - i * 0.6) +
        ' ' +
        (208 + i * 2) +
        'h' +
        (40 + Math.sin(i * 14) * 30 + i)
      "
      stroke="#ff799d"
      :opacity="0.85 - i / 56"
    />
    <path
      d="M0 195L480 218L577 258L308 300H0ZM750 300L802 250L1000 199V300Z"
      fill="#100d22"
    />
    <use href="#tree" transform="translate(890 83) rotate(12)" />
    <use href="#tree" transform="translate(832 162) rotate(7) scale(.5)" />
    <use href="#tree" transform="translate(444 141) rotate(-12) scale(.65)" />
    <use href="#tree" transform="translate(353 58) rotate(-16) scale(1.2)" />
    <rect width="1000" height="300" fill="url(#shade)" />
  </svg>
</template>
