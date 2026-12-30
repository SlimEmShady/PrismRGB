<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted } from "vue";
import type { Device, Mapping, Profile } from "./types";
const props = defineProps<{
  anchors: Record<string, [number, number]>;
  highlight: string;
  devices: Device[];
  maps: Record<string, Mapping>;
  chosen: string;
  profile: Profile;
  phase: number;
  on: boolean;
}>();
const emit = defineEmits<{ pick: [id: string]; edit: [] }>();
const compact: Record<string, [number, number]> = {
  "Clavier TKL": [18, 6],
  "Clavier 75%": [16, 6],
  "Clavier 65%": [16, 5],
  "Clavier 60%": [15, 5],
};
function fans(shape: string) {
  return shape === "Ventilateur double" ? 2 : 3;
}
const canvas = ref<HTMLCanvasElement>();
let handle = 0,
  tick = 0,
  last = 0,
  anchor = 0;
const mod = (n: number, v: number) => ((n % v) + v) % v;
const colors = computed(() =>
  props.profile.Palette.map((v) =>
    [1, 3, 5].map((i) => parseInt(v.slice(i, i + 2), 16)),
  ),
);
const background = computed(() => {
  const { Effect, Angle, Light, Sat, Speed, Palette } = props.profile;
  return JSON.stringify([props.on, Effect, Angle, Light, Sat, Speed, Palette]);
});
let painted = "";
function paint(now: number) {
  handle = 0;
  if (document.hidden || !visible) return;
  const p = props.profile;
  const animated =
    props.on &&
    p.Speed > 0 &&
    (p.Effect === "Vague" || p.Effect === "Respiration");
  if (animated) schedule();
  if (now - last < 33 && painted === background.value) return;
  const ctx = canvas.value?.getContext("2d");
  if (!ctx) return;
  if (!animated && painted === background.value) return;
  painted = background.value;
  if (!last) {
    tick = props.phase;
    anchor = props.phase;
  }
  const dt = last ? Math.min(0.1, (now - last) / 1000) : 0;
  tick += (dt * p.Speed) / 200;
  if (anchor !== props.phase) {
    tick += (mod(props.phase - tick + 1, 2) - 1) * 0.32;
    anchor = props.phase;
  }
  last = now;
  const a = (p.Angle * Math.PI) / 180,
    x = Math.cos(a) * 640,
    y = Math.sin(a) * 640;
  const grad = ctx.createLinearGradient(
    640 - 2 * x,
    400 - 2 * y,
    640 + 2 * x,
    400 + 2 * y,
  );
  const palette = colors.value;
  const light =
    (props.on ? p.Light / 100 : 0) *
    (p.Effect === "Respiration"
      ? 0.55 + 0.45 * Math.cos(2 * Math.PI * tick)
      : 1);
  for (let i = 0; i <= 200; i++) {
    let u =
      1 -
      Math.abs(mod(i / 100 - 0.5 + (p.Effect === "Vague" ? tick : 0), 2) - 1);
    if (p.Effect === "Vague") u = u * u * (3 - 2 * u);
    if (p.Effect === "Fixe") u = 0;
    u *= palette.length - 1;
    const j = Math.floor(u),
      k = u - j;
    const rgb = palette[j].map(
      (v, c) => v * (1 - k) + (palette[j + 1] || palette[j])[c] * k,
    );
    const gray = 0.299 * rgb[0] + 0.587 * rgb[1] + 0.114 * rgb[2];
    grad.addColorStop(
      i / 200,
      "rgb(" +
        rgb
          .map((v) => Math.round((gray + ((v - gray) * p.Sat) / 100) * light))
          .join(",") +
        ")",
    );
  }
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, 1280, 800);
}
let visible = true;
let observer: IntersectionObserver | undefined;
function schedule() {
  if (!handle && visible && !document.hidden)
    handle = requestAnimationFrame(paint);
}
function resume() {
  cancelAnimationFrame(handle);
  handle = last = 0;
  painted = "";
  schedule();
}
watch(background, schedule);
onMounted(() => {
  document.addEventListener("visibilitychange", resume);
  observer = new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting;
    resume();
  });
  if (canvas.value) observer.observe(canvas.value);
  schedule();
});
onUnmounted(() => {
  observer?.disconnect();
  document.removeEventListener("visibilitychange", resume);
  cancelAnimationFrame(handle);
});
function drag(e: PointerEvent, d: Device, resize = false) {
  e.preventDefault();
  emit("pick", d.ID);
  const target = e.currentTarget as HTMLElement;
  target.setPointerCapture(e.pointerId);
  const r = canvas.value!.getBoundingClientRect();
  const old = { ...props.maps[d.ID] };
  const clamp = (n: number, min = 0) =>
    Math.max(min, Math.min(100, Math.round(n)));
  target.onpointermove = (a) => {
    if (!target.hasPointerCapture(a.pointerId)) return;
    const dx = a.clientX - e.clientX,
      dy = a.clientY - e.clientY;
    const m = props.maps[d.ID],
      angle = (old.Rotation * Math.PI) / 180;
    if (resize) {
      m.Width = clamp(
        old.Width +
          (200 * (dx * Math.cos(angle) + dy * Math.sin(angle))) / r.width,
        5,
      );
      m.Height = clamp(
        old.Height +
          (200 * (dy * Math.cos(angle) - dx * Math.sin(angle))) / r.height,
        5,
      );
    } else {
      m.X = clamp(old.X + (100 * dx) / r.width);
      m.Y = clamp(old.Y + (100 * dy) / r.height);
    }
    emit("edit");
  };
}
</script>
<template>
  <div class="map studioMap">
    <canvas width="1280" height="800" ref="canvas"></canvas>
    <div class="grid"></div>
    <article
      v-for="d in devices"
      :key="d.ID"
      :title="d.Name"
      :class="{ chosen: chosen === d.ID }"
      @pointerdown="drag($event, d)"
      :style="{
        left: maps[d.ID].X + '%',
        top: maps[d.ID].Y + '%',
        width: maps[d.ID].Width + '%',
        height: maps[d.ID].Height + '%',
        transform:
          'translate(-50%,-50%) rotate(' + maps[d.ID].Rotation + 'deg)',
      }"
    >
      <svg
        viewBox="0 0 100 100"
        preserveAspectRatio="none"
        fill="#10111e"
        stroke="#dedcf999"
        stroke-width=".8"
      >
        <g v-if="compact[maps[d.ID].Shape]">
          <rect x=".5" y="1" width="99" height="98" rx="4" />
          <svg
            x="2"
            y="5"
            width="96"
            height="90"
            :viewBox="
              '0 0 ' +
              compact[maps[d.ID].Shape][0] * 10 +
              ' ' +
              compact[maps[d.ID].Shape][1] * 10
            "
            preserveAspectRatio="none"
          >
            <g
              v-for="r in compact[maps[d.ID].Shape][1]"
              :transform="'translate(0 ' + (r - 1) * 10 + ')'"
            >
              <template v-for="j in compact[maps[d.ID].Shape][0]">
                <rect
                  v-if="
                    !(r === compact[maps[d.ID].Shape][1] && j > 4 && j < 10) &&
                    !(j === 16 && maps[d.ID].Shape === 'Clavier TKL' && r === 5)
                  "
                  :x="(j - 1) * 10 + 1"
                  y="1"
                  :width="
                    r === compact[maps[d.ID].Shape][1] && j === 4 ? 58 : 8
                  "
                  height="8"
                  fill="#383550"
                  rx="1.5"
                  stroke-width=".4"
                />
              </template>
            </g>
          </svg>
        </g>
        <g v-else-if="maps[d.ID].Shape === 'Casque'">
          <path
            d="M11 68V46A39 39 0 0 1 89 46V68"
            fill="none"
            stroke="#181624"
            stroke-width="12"
          />
          <path
            d="M11 68V46A39 39 0 0 1 89 46V68"
            fill="none"
            stroke="#eee"
            stroke-width="2"
          />
          <rect
            v-for="x in [2, 69]"
            :x="x"
            y="48"
            width="29"
            height="47"
            rx="12"
            stroke="white"
            stroke-width="2"
          />
        </g>
        <g v-else-if="maps[d.ID].Shape === 'Tapis'">
          <rect
            x="1"
            y="2"
            width="98"
            height="96"
            rx="7"
            stroke="white"
            stroke-width="2"
          />
          <path d="M5 87h11" stroke-width="3" />
        </g>
        <g
          v-else-if="
            [
              'Carte graphique',
              'Watercooling',
              'Ventilateur double',
              'Ventilateur triple',
            ].includes(maps[d.ID].Shape)
          "
        >
          <rect x=".5" y="1" width="99" height="98" rx="4" />
          <path
            v-if="maps[d.ID].Shape === 'Carte graphique'"
            d="M0 5V96M12 96H52"
            stroke="#efbc66"
            stroke-width="4"
          />
          <path
            v-if="maps[d.ID].Shape === 'Watercooling'"
            d="M1 5H99M1 95H99"
            stroke="#aaa4dc"
            stroke-width="5"
          />
          <g
            v-for="n in fans(maps[d.ID].Shape)"
            :transform="
              'translate(' +
              ((n - 0.5) * 100) / fans(maps[d.ID].Shape) +
              ' 50) scale(' +
              1 / fans(maps[d.ID].Shape) +
              ' .92)'
            "
          >
            <circle r="44" stroke="white" stroke-width="5" />
            <path
              v-for="i in 8"
              :transform="'rotate(' + 45 * i + ')'"
              d="M0 -7Q-32 -24 -8 -36L7 -36Q-5 -24 6 -7Z"
              fill="#4a4758"
            />
            <circle r="10" />
          </g>
        </g>
        <g v-else-if="maps[d.ID].Shape === 'Clavier'">
          <rect x=".5" y="1" width="99" height="98" rx="3" />
          <g v-if="d.Extras?.length">
            <g
              v-for="([x, y], name) in anchors"
              :transform="'translate(' + x + ' ' + y + ')'"
              stroke="none"
            >
              <rect
                x="-2.1"
                y="-5.7"
                width="4.2"
                height="11.4"
                rx="1"
                :fill="
                  chosen === d.ID && name === highlight ? '#ac80ff' : '#403a5a'
                "
              />
              <text
                transform="scale(1 2.6)"
                text-anchor="middle"
                y=".8"
                fill="white"
                font-size="2.35"
                font-weight="bold"
              >
                {{ name === "Logo" ? "G" : name.startsWith("G") ? name : "•" }}
              </text>
            </g>
            <rect x="87" y="5" width="10" height="6" rx="2" fill="#403a5a" />
          </g>
          <g :transform="d.Extras?.length ? 'translate(6 0) scale(.94 1)' : ''">
            <g v-for="r in 6" stroke="none">
              <template v-for="j in 22">
                <rect
                  v-if="
                    !(r === 6 && j >= 5 && j <= 10) &&
                    !(r === 5 && j === 17) &&
                    !(r === 4 && j >= 16 && j <= 18) &&
                    !(r === 5 && j === 18)
                  "
                  :x="2 + (j - 1) * 4.4"
                  :y="15 + (r - 1) * 13.4"
                  width="3.85"
                  height="11"
                  rx=".7"
                  fill="#302d42"
                />
                <rect
                  v-if="
                    !(r === 6 && j >= 5 && j <= 10) &&
                    !(r === 5 && j === 17) &&
                    !(r === 4 && j >= 16 && j <= 18) &&
                    !(r === 5 && j === 18)
                  "
                  :x="3 + (j - 1) * 4.4"
                  :y="19 + (r - 1) * 13.4"
                  width="1.75"
                  height="3"
                  rx=".3"
                  fill="white"
                />
              </template>
            </g>
            <rect
              x="19.6"
              y="82"
              width="25.8"
              height="11"
              rx="1"
              fill="#302d42"
            />
          </g>
        </g>
        <g v-else-if="maps[d.ID].Shape === 'Souris'">
          <path d="M37 3Q84 -4 92 31L96 71Q97 97 55 99L9 92L20 65L14 33Z" />
          <path
            d="M50 2L52 43L20 34M52 43L92 31M26 8L39 26L26 32L18 23Z"
            fill="#222232"
          />
          <rect x="45" y="11" width="12" height="20" rx="5" fill="#444055" />
          <path
            d="M22 66Q57 96 87 67"
            pathLength="80"
            :stroke-dasharray="d.G502 ? '8 2' : undefined"
            stroke="white"
            stroke-width="4"
            fill="none"
          />
        </g>
        <g v-else-if="maps[d.ID].Shape === 'Micro'">
          <path d="M49 66V94M14 94H86" stroke="#151321" stroke-width="10" />
          <rect x="18" y="2" width="64" height="80" rx="23" />
          <rect x="24" y="5" width="52" height="55" rx="18" fill="white" />
          <path
            v-for="n in 12"
            :d="'M25 ' + (n * 4 + 8) + 'h50'"
            stroke="#151522"
            stroke-width="2"
          />
          <ellipse
            cx="50"
            cy="58"
            rx="46"
            ry="12"
            fill="none"
            stroke="#242638"
            stroke-width="7"
          />
        </g>
        <g v-else-if="maps[d.ID].Shape === 'Carte mère'">
          <rect x="1" y="1" width="98" height="98" rx="3" />
          <path
            d="M5 6H28V48L17 58H5ZM7 65H62V79H7ZM9 85H63V93H9Z"
            fill="#333346"
          />
          <path
            d="M7 36L22 11M11 41L26 16M8 71H58"
            stroke="white"
            stroke-width="2"
          />
          <rect x="33" y="20" width="21" height="21" rx="2" fill="#37354b" />
          <path
            v-for="n in 4"
            :d="'M' + (54 + n * 3) + ' 8V50'"
            stroke="#989ab0"
          />
        </g>
        <g
          v-if="['Carte mère', 'Ventilateur'].includes(maps[d.ID].Shape)"
          v-for="n in maps[d.ID].Shape === 'Carte mère' ? 3 : 1"
          :transform="
            maps[d.ID].Shape === 'Carte mère'
              ? 'translate(82 ' + (21 + (n - 1) * 29) + ') scale(.27)'
              : 'translate(50 50)'
          "
        >
          <circle r="48" />
          <circle r="42" stroke="white" stroke-width="6" />
          <path
            v-for="i in 8"
            :transform="'rotate(' + 45 * i + ')'"
            d="M0 -7Q-32 -24 -8 -36L7 -36Q-5 -24 6 -7Z"
            fill="#4a4758"
          />
          <circle r="10" />
        </g>
        <rect
          v-if="['RAM', 'Ruban'].includes(maps[d.ID].Shape)"
          x="1"
          y="3"
          width="98"
          height="94"
          rx="4"
          stroke="white"
          stroke-width="4"
        />
      </svg>
      <span>{{ d.Name }}</span>
      <b v-if="chosen === d.ID" @pointerdown.stop="drag($event, d, true)"></b>
    </article>
  </div>
</template>
<style scoped>
.studioMap {
  height: auto;
  aspect-ratio: 1.6;
  background: #181721;
  isolation: isolate;
}
canvas,
.grid {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}
.studioMap .grid {
  inset: 0;
  width: 100%;
  height: 100%;
  background: radial-gradient(#ffffff55 1px, transparent 1px) 0 0/19px 19px;
  pointer-events: none;
  border-radius: 0;
}
article {
  position: absolute;
  cursor: grab;
  touch-action: none;
  user-select: none;
  mix-blend-mode: multiply;
}
article svg {
  width: 100%;
  height: 100%;
  display: block;
}
article.chosen {
  z-index: 2;
  outline: 2px solid white;
  outline-offset: 3px;
  mix-blend-mode: normal;
}
article.chosen svg {
  mix-blend-mode: multiply;
}
article span {
  position: absolute;
  bottom: calc(100% + 7px);
  left: 50%;
  transform: translateX(-50%);
  white-space: nowrap;
  font-size: 11px;
  background: #100e20dd;
  color: white;
  border-radius: 5px;
  padding: 3px 6px;
  pointer-events: none;
}
article b {
  position: absolute;
  right: -8px;
  bottom: -8px;
  border-radius: 3px;
  width: 14px;
  height: 14px;
  background: white;
  cursor: nwse-resize;
  touch-action: none;
}
article {
  mix-blend-mode: normal;
}
article svg {
  mix-blend-mode: multiply;
}
</style>
