<script setup lang="ts">
import { vLocalize } from "./localize";
import ReleaseUpdate from "./ReleaseUpdate.vue";
import LanguageFlags from "./LanguageFlags.vue";
import { presets } from "./presets";
import OpenRGBSettings from "./OpenRGBSettings.vue";
import { category } from "./deviceInfo";
import TowerSettings from "./TowerSettings.vue";
import BatteryPanel from "./BatteryPanel.vue";
import MouseLighting from "./MouseLighting.vue";
import { ref, computed, watch } from "vue";
import { systemLanguage, type Language } from "./i18n";
import {
  Power,
  ExternalLink,
  Sun,
  Settings2,
  Keyboard,
  Mouse,
  Monitor,
  Layers3,
  SlidersHorizontal,
  BatteryCharging,
  Plus,
  RefreshCw,
  Download,
  Upload,
  Trash2,
  Check,
  Palette,
  RotateCcw,
} from "lucide-vue-next";
import Landscape from "./Landscape.vue";
import Board from "./Board.vue";
import type { State, Mapping, Device, Config, Profile } from "./types";
import {
  shapes,
  usable,
  support,
  download,
  diagnostic,
  placement,
  parseLayout,
  type Slot,
} from "./sharing";
const update = ref<InstanceType<typeof ReleaseUpdate>>();
const slots = ref<Slot[]>([]),
  step = ref(0),
  guide = ref(false);
function exportLayout() {
  download("disposition", {
    format: "PrismRGB-layout-1",
    slots: devices.value.map((d) => ({
      type: d.Kind,
      position: placement(c.value.Maps[d.ID]),
    })),
  });
}
async function loadLayout(e: Event) {
  const el = e.target as HTMLInputElement;
  const file = el.files?.[0];
  if (!file) return;
  el.value = "";
  try {
    if (file.size > 262144) throw Error();
    const list = parseLayout(JSON.parse(await file.text()));
    for (const item of list) {
      const matches = devices.value.filter((d) => d.Kind === item.type);
      if (
        matches.length === 1 &&
        list.filter((v) => v.type === item.type).length === 1
      )
        item.target = matches[0].ID;
    }
    slots.value = list;
  } catch {
    slots.value = [];
    msg.value = "Disposition invalide";
  }
}
function transfer() {
  const ids = slots.value.filter((x) => x.target).map((x) => x.target);
  if (
    !ids.length ||
    new Set(ids).size !== ids.length ||
    ids.some((id) => !devices.value.some((d) => d.ID === id))
  ) {
    msg.value = "Choisis au moins un appareil, une seule fois chacun.";
    return;
  }
  for (const item of slots.value)
    if (item.target) Object.assign(c.value.Maps[item.target], item.position);
  slots.value = [];
  edit();
}
async function finish() {
  c.value.Guided = true;
  guide.value = false;
  step.value = 0;
  tab.value = 0;
  edit();
  await apply();
}
function autoSource(d: Device) {
  return d.Kind === 5 ? "Clavier" : d.Kind === 6 ? "Souris" : "Tous";
}
function ecoOn(d: Device, v: Mapping) {
  return !v.NoEco && (!!category(d) || v.Eco);
}
function setEco(e: Event, v = m.value) {
  const on = (e.target as HTMLInputElement).checked;
  v.Eco = on;
  v.NoEco = !on;
  edit();
}
const led = ref(1);
function fit(d: Device, i: number, reset = false) {
  const v = c.value.Maps[d.ID];
  if (!v) return;
  v.Shape ||= d.Shape || "Ruban";
  if (!v.Height || reset) {
    const k = shapes.indexOf(v.Shape);
    if (reset || v.Width === 65) {
      v.Width =
        [47, 10, 8, 26, 15, 28, 30, 39, 36, 33, 32, 16, 30, 26, 34, 36, 48][
          k
        ] || 30;
      v.X = [32, 66, 12 + (i % 4) * 13, 80, 40, 45, 50][k] || 50;
      v.Y = [71, 80, 25, 35, 38, 25, 15 + (i % 5) * 17][k] || 50;
    }
    v.Height = Math.min(
      100,
      Math.max(
        5,
        Math.round(
          v.Width *
            1.6 *
            ([
              0.34, 1.65, 2.45, 1.2, 1, 0.24, 0.12, 0.4, 0.44, 0.38, 0.38, 1.15,
              0.34, 0.5, 0.34, 0.42, 0.5,
            ][k] || 0.12),
        ),
      ),
    );
  }
}
function arrange() {
  devices.value.forEach((d, i) => fit(d, i, true));
  edit();
}
function test(i: number, n = 0) {
  command("test", { ID: device.value.ID, Zone: i, Size: n });
}
const tabs = ["Studio", "Disposition", "Énergie", "Réglages"];
const icons = [SlidersHorizontal, Layers3, BatteryCharging, Settings2];
const sliders = [
  ["Light", "Luminosité", 100, "%"],
  ["Speed", "Vitesse", 100, "%"],
  ["Sat", "Saturation", 100, "%"],
  ["Angle", "Direction", 360, "°"],
] as const;
const fields = [
  ["Dim", "Atténuation après (s)"],
  ["Level", "Intensité résiduelle (%)"],
  ["Off", "Extinction après (s)"],
  ["Fade", "Transition (ms)"],
] as const;
const dimensions = [
  ["X", "Horizontal"],
  ["Y", "Vertical"],
  ["Width", "Largeur"],
  ["Height", "Hauteur"],
  ["Rotation", "Rotation"],
] as const;
const st = ref<State>(),
  cfg = ref<Config>(),
  tab = ref(0),
  msg = ref(""),
  selected = ref(""),
  dirty = ref(false),
  stopped = ref(false);
const c = computed(() => cfg.value!);
const language = computed<Language>(() =>
  c.value?.Language === "fr" ? "fr" : "en",
);
watch(
  language,
  (value) => {
    document.documentElement.lang = value;
  },
  { immediate: true },
);
const p = computed(() => c.value.Profiles[c.value.Index]),
  devices = computed(
    () => st.value?.Devices?.filter((d) => cfg.value?.Maps[d.ID]) || [],
  );
const device = computed(
  () => devices.value.find((x) => x.ID === selected.value) || devices.value[0],
);
const m = computed(() => c.value.Maps[device.value.ID]);
const inputs = computed(() =>
  Object.entries(st.value?.Inputs || {})
    .filter(([id]) => id.length === 12)
    .sort((a, b) => b[1].At - a[1].At),
);
const gradient = computed(
  () =>
    "linear-gradient(90deg," +
    p.value.Palette.concat([...p.value.Palette].reverse()).join(",") +
    ")",
);
async function api(action: string, body?: unknown) {
  const r = await fetch("/api/" + action, {
    method: "POST",
    headers: { "X-Prism": "1" },
    signal: action === "state" ? AbortSignal.timeout?.(6000) : undefined,
    body: typeof body === "string" ? body : JSON.stringify(body),
  });
  if (!r.ok) throw Error((await r.text()) || "Action indisponible");
  return r;
}
const missedPolls = ref(0);
async function poll() {
  if (stopped.value) return;
  const savedBeforePoll = saveRevision;
  try {
    const next: State = await (await api("state")).json();
    if (st.value?.Instance && next.Instance !== st.value.Instance) {
      location.reload();
      return;
    }
    missedPolls.value = 0;
    st.value = next;
    if (
      !cfg.value ||
      (!dirty.value && !saving && savedBeforePoll === saveRevision)
    ) {
      cfg.value = JSON.parse(JSON.stringify(next.Config)) as Config;
      if (!cfg.value.Language) {
        cfg.value.Language = systemLanguage();
        edit();
      }
    } else
      for (const [id, map] of Object.entries(next.Config.Maps))
        cfg.value.Maps[id] ??= map;
    next.Devices?.forEach((d, i) => fit(d, i));
    if (msg.value === "Agent inaccessible") msg.value = "";
  } catch {
    missedPolls.value++;
    msg.value = "Agent inaccessible";
  }
  setTimeout(poll, 1200);
}
let saveRevision = 0;
// Native selects emit input before Vue commits v-model on change.
// Rendering a dirty flag between those events restores the previous option.
function onInput(event: Event) {
  if (!(event.target instanceof HTMLSelectElement)) edit();
}
function edit() {
  if (!cfg.value) return;
  dirty.value = true;
  msg.value = "";
  if (saveTimer) clearTimeout(saveTimer);
  saveTimer = setTimeout(() => void apply(), 400);
}
let saveTimer: ReturnType<typeof setTimeout> | undefined;
let saving = false;
let saveQueued = false;
async function apply() {
  if (!cfg.value || !dirty.value) return;
  if (saveTimer) clearTimeout(saveTimer);
  saveTimer = undefined;
  if (saving) {
    saveQueued = true;
    return;
  }
  saving = true;
  let succeeded = false;
  try {
    const snapshot = JSON.stringify(c.value);
    await api("save", snapshot);
    saveRevision++;
    succeeded = true;
    if (JSON.stringify(c.value) === snapshot) {
      dirty.value = false;
      msg.value = "Enregistré";
    }
  } catch (e) {
    msg.value = String(e);
  } finally {
    saving = false;
    if (saveQueued || (succeeded && dirty.value)) {
      saveQueued = false;
      if (saveTimer) clearTimeout(saveTimer);
      saveTimer = setTimeout(() => void apply(), 150);
    }
  }
}
async function command(k: string, b?: unknown) {
  try {
    await api(k, b);
    if (k === "quit") stopped.value = true;
    else msg.value = "Demande envoyée";
  } catch (e) {
    msg.value = String(e);
  }
}
function setLanguage(value: Language) {
  if (value === language.value) return;
  c.value.Language = value;
  edit();
}
function preset(v: string[]) {
  Object.assign(p.value, { Name: v[0], Palette: v.slice(1), Effect: "Vague" });
  edit();
}
function add(profile: Profile) {
  c.value.Profiles.push(profile);
  c.value.Index = c.value.Profiles.length - 1;
  edit();
}
function duplicate() {
  add({
    ...p.value,
    Name: p.value.Name + " • copie",
    Palette: [...p.value.Palette],
    App: "",
  });
}
function exportFile() {
  const { Name, Effect, Palette, Speed, Light, Sat, Angle } = p.value;
  download("effet", { Name, Effect, Palette, Speed, Light, Sat, Angle });
}
async function importFile(e: Event) {
  const el = e.target as HTMLInputElement;
  try {
    if (!el.files?.length) return;
    if (el.files[0].size > 65536 || c.value.Profiles.length >= 64)
      throw Error();
    const x = JSON.parse(await el.files[0].text());
    if (
      !Array.isArray(x.Palette) ||
      !x.Palette.length ||
      x.Palette.length > 12 ||
      !x.Palette.every((v: string) => /^#[0-9a-f]{6}$/i.test(v)) ||
      typeof x.Name !== "string" ||
      !["Vague", "Fixe", "Dégradé", "Respiration"].includes(x.Effect) ||
      !sliders.every(
        ([key, , max]) =>
          Number.isInteger(x[key]) && x[key] >= 0 && x[key] <= max,
      )
    )
      throw Error();
    const { Name, Effect, Palette, Speed, Light, Sat, Angle } = x;
    add({ Name, Effect, Palette, Speed, Light, Sat, Angle, App: "" });
  } catch {
    msg.value = "Profil invalide";
  }
  el.value = "";
}
function resize(i: number, n: number) {
  const v = prompt(
    "Nombre de LED adressables sur une branche (répartiteur) ou sur la chaîne complète (série)",
    String(n),
  );
  if (v && /^\d+$/.test(v)) {
    const z = device.value.Zones![i];
    if (+v < z.Min || +v > Math.min(z.Max, 4096)) {
      msg.value = "Valeur hors limites";
      return;
    }
    const id = device.value.ID;
    command("resize", { ID: id, Zone: i, Size: +v }).then(() =>
      setTimeout(() => {
        const count = st.value?.Devices?.find((d) => d.ID === id)?.Zones?.[i]
          ?.Count;
        msg.value =
          st.value?.Online && count === +v
            ? "Taille confirmée · " + count + " LED"
            : "Taille non confirmée. Relis le SDK.";
      }, 4200),
    );
  }
}
const keyIndex = ref(0);
const extras = computed(() => device.value?.Extras || []);
const ix = computed(() => Math.min(keyIndex.value, extras.value.length - 1));
const extra = computed(() => extras.value[ix.value]);
function role(i: number) {
  return m.value.Keys[i] || extras.value[i]?.Role || "";
}
function assign(name: string) {
  const other = extras.value.findIndex((_, j) => role(j) === name);
  if (other >= 0) m.value.Keys[other] = role(ix.value);
  m.value.Keys[ix.value] = name;
  edit();
}
async function integration(Action: string) {
  if (dirty.value) {
    await apply();
    if (dirty.value) return;
  }
  await command("integration", { Action });
}
async function openRepository(event: MouseEvent) {
  const { openPrismRepository } = window as Window & {
    openPrismRepository?: () => Promise<void>;
  };
  if (!openPrismRepository) return;
  event.preventDefault();
  try {
    await openPrismRepository();
  } catch {
    msg.value = "Impossible d’ouvrir GitHub. Copie l’adresse du lien.";
  }
}

async function systemAction(action: string) {
  if (dirty.value) {
    await apply();
    if (dirty.value) return;
  }
  try {
    await api(action);
    msg.value =
      action === "restart"
        ? "Redémarrage…"
        : "Sélectionne le fichier dans Windows.";
  } catch (e) {
    msg.value = String(e);
  }
}

function charge(k: string) {
  const b = st.value?.Batteries[k];
  return b && st.value && st.value.Now - b.At < 900000 ? b : null;
}
const g915 = computed(() =>
  devices.value.find((d) => category(d) === "Clavier"),
);
function keyboardStatus() {
  if (!st.value?.Online) return "En attente du serveur";
  if (!g915.value) return "Absent de la liste OpenRGB";
  const map = st.value.Config.Maps[g915.value.ID];
  if (!g915.value.Direct || !g915.value.Count)
    return "Détecté sans mode direct ou sans LED";
  if (!map?.Enabled) return "Détecté · pilotage désactivé";
  if (!st.value.Config.On) return "Détecté · éclairage général éteint";
  return "Détecté · pilotage activé";
}
async function rescan() {
  if (dirty.value) {
    await apply();
    if (dirty.value) return;
  }
  command("rescan");
}
async function requestBattery() {
  try {
    await api("battery");
    if (st.value) st.value.Reading = true;
    msg.value = "";
  } catch (e) {
    msg.value = String(e);
  }
}
async function copyReport() {
  const v = st.value!;
  const report = [
    "PrismRGB " + v.Version,
    v.Status,
    v.ReadBlock,
    v.ReadError,
    v.ReadLog,
  ]
    .filter(Boolean)
    .join("\n");
  try {
    await navigator.clipboard.writeText(report);
    msg.value = "Diagnostic copié";
  } catch {
    msg.value = "Sélectionne le texte du diagnostic pour le copier.";
  }
}
poll();
</script>
<template>
  <div v-if="stopped" class="empty">
    Agent arrêté. Tu peux fermer cet onglet.
  </div>
  <div v-else-if="st && cfg" v-localize="language" @input="onInput" @change="edit">
    <div v-if="missedPolls >= 2" class="banner agent-offline" role="alert">
      {{
        missedPolls < 8
          ? "Connexion à l’agent interrompue. Nouvelle tentative automatique…"
          : "L’agent ne répond plus. Ferme cette fenêtre et rouvre PrismRGB depuis le menu Démarrer."
      }}
    </div>
    <header :inert="missedPolls >= 2">
      <div class="wrap row">
        <strong class="brand"
          ><svg viewBox="0 0 36 32" width="36">
            <defs>
              <linearGradient id="logo">
                <stop stop-color="#8856ff" />
                <stop offset=".58" stop-color="#ff4fa6" />
                <stop offset="1" stop-color="#ffb156" />
              </linearGradient>
            </defs>
            <path
              fill="url(#logo)"
              d="M0 31L18 0L36 31H14L18 24H24L18 13L7 31Z"
            /></svg
          >Prism<span>RGB</span
          ><em class="version">v{{ st.Version }}</em></strong
        >
        <nav>
          <button
            v-for="(x, i) in tabs"
            :class="{ active: tab === i }"
            @click="tab = i"
          >
            <component :is="icons[i]" />{{ x }}
          </button>
        </nav>
        <div class="actions">
          <LanguageFlags :language="language" @select="setLanguage" />
          <button
            class="power"
            :class="{ on: c.On }"
            @click="
              c.On = !c.On;
              edit();
            "
            :title="
              c.On ? 'Tout éteindre et appliquer' : 'Tout allumer et appliquer'
            "
          >
            <Power />
          </button>
        </div>
      </div>
    </header>
    <main class="wrap" :inert="missedPolls >= 2">
      <div class="row heading">
        <div>
          <small
            ><i :class="{ ok: st.Online }"></i>{{ st.Status }} ·
            {{ c.FPS }} FPS</small
          >
          <h1>
            {{
              [
                "Studio lumière",
                "Disposition",
                "Économie d’énergie",
                "Réglages",
              ][tab]
            }}
          </h1>
        </div>
        <div class="actions">
          <span class="note">{{ msg }}</span><button
            v-if="dirty"
            @click="
              cfg = JSON.parse(JSON.stringify(st.Config));
              dirty = false;
              msg = '';
            "
            title="Annuler"
          >
            <RotateCcw />
          </button>
          <small v-if="dirty">Enregistrement automatique…</small>
        </div>
      </div>
      <ReleaseUpdate ref="update" :st="st" :dirty="dirty" :api="api"
        :settings="tab === 3" :language="language" />
      <div class="banner row" v-if="st.Config.Startup && !st.StartOK">
        <span>{{ st.StartInfo }}</span><button @click="tab = 3">
          Vérifier le démarrage
        </button>
      </div>
      <div v-if="st.Notice" class="banner">{{ st.Notice }}</div>
      <div v-if="st.BootPhase === 'waiting'" class="banner">
        Préparation d’OpenRGB avant les effets…
      </div>
      <div v-else-if="st.BootPhase === 'failed'" class="banner">
        Redémarrage d’OpenRGB non confirmé. Pilotage de la carte mère suspendu.
        Repasse au démarrage différé dans Réglages puis redémarre Windows.
      </div>
      <div
        class="banner"
        v-else-if="st.Status === 'Vérification des périphériques…'"
      >
        {{ st.Status }}
      </div>
      <div class="banner row" v-else-if="!st.Online && !st.Demo">
        <span>{{
          st.Integration.Service
            ? "En attente du service Windows OpenRGB sur 127.0.0.1, port 6742."
            : st.WaitingSDK
              ? "OpenRGB est déjà ouvert. Démarre son serveur SDK sur 127.0.0.1, port 6742. PrismRGB se connectera automatiquement."
              : st.Config.OpenRGBMode === "external"
                ? "En attente du serveur externe OpenRGB sur 127.0.0.1, port 6742."
                : st.Ready
                  ? "En attente du serveur local sur le port 6742."
                  : "OpenRGB est absent. Installe-le avec WinGet depuis les réglages."
        }}</span><button @click="command('connect')">
          {{
            st.WaitingSDK || st.Config.OpenRGBMode === "external"
              ? "Revérifier"
              : st.Ready
                ? "Relancer"
                : "Préparer OpenRGB"
          }}
        </button>
      </div>
      <div v-if="st.Active !== c.Index && !dirty" class="banner">
        Profil automatique actif · {{ c.Profiles[st.Active]?.Name }}
      </div>
      <section class="guided" v-if="tab === 0 && (!c.Guided || guide)">
        <div class="row">
          <strong>PREMIÈRE CONFIGURATION · {{ step + 1 }} / 3</strong
          ><button class="plain" @click="finish">Enregistrer et fermer</button>
        </div>
        <div class="route">
          <i v-for="i in 3" :class="{ reached: i <= step + 1 }"></i>
        </div>
        <template v-if="step === 0">
          <h2>Choisis les appareils à éclairer</h2>
          <p v-if="!devices.length">
            Démarre OpenRGB avec le bouton ci-dessus, puis réveille tes
            périphériques. Les appareils détectés apparaîtront ici.
          </p>
          <p v-else>
            Active le pilotage des appareils de ton choix. Les autres gardent
            leur réglage actuel.
          </p>
          <label v-for="d in devices" :key="d.ID"
            ><span
              >{{ d.Name }} <small>{{ support(d) }}</small></span
            ><input
              type="checkbox"
              v-model="c.Maps[d.ID].Enabled"
              :disabled="!usable(d)"
          /></label>
        </template>
        <template v-if="step === 1">
          <h2>Adapte les formes et l’autonomie</h2>
          <p>
            Choisis la silhouette la plus proche. Sur batterie, le mode Éco
            réduit la luminosité. Tu pourras régler les délais dans Énergie.
          </p>
          <div
            class="row setupItem"
            v-for="d in devices.filter(
              (v) => c.Maps[v.ID].Enabled && usable(v),
            )"
          >
            <strong>{{ d.Name }}</strong>
            <select
              v-model="c.Maps[d.ID].Shape"
              @change="fit(d, devices.indexOf(d), true)"
            >
              <option v-for="x in shapes" :value="x">
                {{ x === "Clavier" ? "Clavier 100%" : x }}
              </option>
            </select>
            <label
              >Sans fil<input type="checkbox" v-model="c.Maps[d.ID].Wireless"
            /></label>
            <label
              >Éco<input
                type="checkbox"
                :checked="ecoOn(d, c.Maps[d.ID])"
                @change="setEco($event, c.Maps[d.ID])"
            /></label>
          </div>
        </template>
        <template v-if="step === 2">
          <h2>Choisis une ambiance</h2>
          <p>
            Palette du profil actif · {{ p.Name }}. Tu pourras déplacer tes
            appareils dans Disposition.
          </p>
          <div class="actions themes">
            <button
              v-for="v in presets"
              :key="v[0]"
              translate="no"
              @click="preset(v)"
              :class="{ active: p.Name === v[0] }"
            >
              <i
                :style="{
                  background:
                    'linear-gradient(110deg,' + v.slice(1).join(',') + ')',
                }"
              ></i
              >{{ v[0] }}
            </button>
          </div>
          <label
            >Démarrer avec Windows<input type="checkbox" v-model="c.Startup"
          /></label>
        </template>
        <div class="row">
          <button @click="step--" :disabled="step === 0">Retour</button>
          <button
            v-if="step < 2"
            class="primary"
            :disabled="!devices.some((d) => usable(d) && c.Maps[d.ID].Enabled)"
            @click="step++"
          >
            Continuer
          </button>
          <button v-else class="primary" @click="finish">
            Enregistrer et ouvrir le studio
          </button>
        </div>
      </section>
      <div class="cols" v-else-if="tab === 0">
        <div>
          <section class="hero">
            <Landscape
              :colors="p.Effect === 'Fixe' ? [p.Palette[0]] : p.Palette"
            />
            <div class="caption">
              <small>APERÇU DU PROFIL</small>
              <h2 translate="no">{{ p.Name }}</h2>
              <span
                >{{ p.Effect }} &nbsp; / &nbsp;
                {{ p.Palette.length }} couleurs</span
              >
            </div>
            <div
              class="strip"
              :class="{
                move: p.Effect === 'Vague' && p.Speed,
                pulse: p.Effect === 'Respiration' && p.Speed,
              }"
              :style="{
                backgroundImage: p.Effect === 'Fixe' ? 'none' : gradient,
                backgroundColor: p.Palette[0],
                animationDuration: 400 / Math.max(1, p.Speed) + 's',
                filter:
                  'saturate(' +
                  p.Sat +
                  '%) brightness(' +
                  (c.On ? p.Light : 0) +
                  '%)',
              }"
            ></div>
          </section>
          <section>
            <div class="row">
              <h3>Ambiances</h3>
              <span class="sub">Remplace la palette du profil</span>
            </div>
            <div class="tiles">
              <button
                v-for="v in presets"
                :key="v[0]"
                translate="no"
                @click="preset(v)"
                :class="{ chosen: p.Name === v[0] }"
              >
                <b
                  :style="{
                    background:
                      'linear-gradient(115deg,' + v.slice(1).join(',') + ')',
                  }"
                ></b
                >{{ v[0] }}
              </button>
            </div>
          </section>
          <section>
            <div class="row">
              <h3>
                Périphériques <em>{{ devices.length }}</em>
              </h3>
              <button title="Relire le SDK" @click="command('refresh')">
                <RefreshCw />
              </button>
            </div>
            <div
              v-if="
                !g915 &&
                st.Online &&
                Object.values(c.Maps).some((v) => v.Enabled && v.KeyLayout)
              "
              class="banner"
            >
              <strong>G915 absent de la liste OpenRGB</strong>
              <p>
                Appuie sur une touche du G915 pour lancer la détection automatique.
                Les effets peuvent s’interrompre quelques secondes.
              </p>
              <button :disabled="st.Scanning || dirty" @click="rescan">
                Redétecter les périphériques
              </button>
            </div>
            <p v-if="st.Missing">
              {{ st.Missing }} · périphérique configuré absent de la liste
              OpenRGB. Réveille les appareils avant la détection.
            </p>
            <p v-if="st.ScanResult">{{ st.ScanResult }}</p>
            <p v-if="!devices.length">
              Aucun contrôleur détecté. Vérifie la connexion OpenRGB.
            </p>
            <div v-for="d in devices" class="device row">
              <component
                :is="d.Kind === 5 ? Keyboard : d.Kind === 6 ? Mouse : Monitor"
              /><button
                class="plain"
                @click="
                  selected = d.ID;
                  tab = 1;
                "
              >
                {{ d.Name }}</button
              ><small
                v-if="category(d) && !c.NoBattery"
                :class="['powerLabel', { mouse: category(d) === 'Souris' }]"
                >{{ charge(category(d))?.Percent ?? "—"
                }}{{ charge(category(d)) ? " %" : "" }}
                {{ charge(category(d))?.Charging ? "↯" : "" }}</small
              ><span>{{ support(d) }}</span>
              <input
                type="checkbox"
                :disabled="!usable(d)"
                v-model="c.Maps[d.ID].Enabled"
                :aria-label="d.Name"
              />
            </div>
          </section>
        </div>
        <aside>
          <section>
            <div class="row">
              <h3><Palette /> Profil</h3>
              <div class="actions">
                <button @click="duplicate" title="Dupliquer"><Plus /></button
                ><button
                  :disabled="c.Profiles.length === 1"
                  @click="
                    c.Profiles.splice(c.Index, 1);
                    c.Index = 0;
                    edit();
                  "
                  title="Supprimer"
                >
                  <Trash2 />
                </button>
              </div>
            </div>
            <select v-model="c.Index">
              <option translate="no" v-for="(v, i) in c.Profiles" :value="i">
                {{ v.Name }}
              </option>
            </select>
            <label>Nom<input v-model="p.Name" maxlength="32" /></label>
            <label
              >Effet<select v-model="p.Effect">
                <option
                  :value="effect"
                  v-for="effect in ['Vague', 'Dégradé', 'Fixe', 'Respiration']"
                >
                  {{ effect }}
                </option>
              </select></label
            >
            <div class="colors">
              <input
                v-for="(_, i) in p.Palette"
                type="color"
                v-model="p.Palette[i]"
                :title="p.Palette[i]"
              /><button
                v-if="p.Palette.length < 12"
                @click="
                  p.Palette.push('#ffffff');
                  edit();
                "
              >
                +</button
              ><button
                v-if="p.Palette.length > 1"
                @click="
                  p.Palette.pop();
                  edit();
                "
              >
                −
              </button>
            </div>
            <div class="sub" v-if="p.Effect === 'Fixe'">
              La première couleur est utilisée.
            </div>
          </section>
          <section>
            <h3><Sun /> Réglages de l’effet</h3>
            <template v-for="[key, name, max, unit] in sliders"
              ><div
                class="slider"
                v-if="
                  key !== 'Speed' || ['Vague', 'Respiration'].includes(p.Effect)
                "
              >
                <div class="row">
                  {{ name }}<span>{{ p[key] }}{{ unit }}</span>
                </div>
                <input type="range" :max="max" v-model.number="p[key]" /></div
            ></template>
            <label
              >Jeu au premier plan<input
                v-model="p.App"
                placeholder="Le Mans Ultimate.exe"
            /></label>
            <div class="actions">
              <button @click="exportFile"><Download />Exporter</button
              ><button @click="($refs.file as HTMLInputElement).click()">
                <Upload />Importer</button
              ><input
                hidden
                ref="file"
                type="file"
                accept=".json"
                @input.stop
                @change.stop="importFile"
              />
            </div>
          </section>
        </aside>
      </div>
      <BatteryPanel
        v-if="tab === 2"
        :st="st"
        :c="c"
        :language="language"
        :devices="devices"
        :charge="charge"
        @windows="command('windows')"
        @measure="requestBattery"
        @copy="copyReport"
      />
      <template v-if="tab === 1 || tab === 2">
        <section v-if="!devices.length">
          Connecte un périphérique compatible pour accéder aux réglages.
        </section>
        <div class="cols" v-else>
          <section v-if="tab === 1">
            <div class="row">
              <h3>Plan du bureau</h3>
              <button @click="arrange">Réorganiser</button>
            </div>
            <p>
              Déplace les appareils sur l’effet. Tire le coin blanc pour ajuster
              leur taille.
            </p>
            <Board
              :anchors="st.Anchors"
              :highlight="extra ? role(ix) : ''"
              :devices="devices"
              :maps="c.Maps"
              :chosen="device.ID"
              :profile="p"
              :phase="st.Phase"
              :on="c.On"
              @pick="selected = $event"
              @edit="edit"
            />
            <p>
              {{ p.Name }} · {{ p.Effect }} · {{ p.Angle }}° · Formes
              indicatives
            </p>
            <div class="actions" style="flex-wrap: wrap">
              <button
                v-for="d in devices"
                :class="{ active: device.ID === d.ID }"
                @click="selected = d.ID"
              >
                {{ d.Name }}
              </button>
            </div>
            <div class="keypad" v-if="extra && m.Shape === 'Clavier'">
              <div class="row">
                <h3>Logo et touches G</h3>
                <button
                  @click="
                    m.Keys.fill('');
                    edit();
                  "
                >
                  Réinitialiser
                </button>
              </div>
              <p>
                Sélectionne une position puis allume la LED pour vérifier sa
                touche physique. Si elle diffère, indique la touche allumée. Les
                deux positions seront échangées.
              </p>
              <div class="keys">
                <button
                  v-for="(v, j) in extras"
                  :class="{ active: ix === j }"
                  @click="keyIndex = j"
                >
                  {{ role(j) || v.LED }}
                </button>
              </div>
              <p>
                {{ device.Zones?.[extra.Zone]?.Name }} · LED {{ extra.LED }} ·
                {{ extra.Name || "Nom indisponible" }}
                {{
                  extra.Code
                    ? " · 0x" + extra.Code.toString(16).toUpperCase()
                    : ""
                }}
              </p>
              <div class="row">
                <button @click="test(extra.Zone, extra.LED)">
                  Identifier la LED</button
                ><button
                  v-if="st.ProbeID === device.ID && st.Until > st.Now"
                  @click="command('test', { ID: '' })"
                >
                  Arrêter
                </button>
              </div>
              <label
                >Touche physique<select
                  :value="role(ix)"
                  @change="assign(($event.target as HTMLSelectElement).value)"
                >
                  <option :value="r" v-for="r in Object.keys(st.Anchors)">
                    {{ r }}
                  </option>
                </select></label
              >
            </div>
          </section>
          <section v-else>
            <h3>Activité détectée</h3>
            <p>
              Appuie sur le clavier ou bouge la souris, puis associe la source
              qui vient de réagir au périphérique sélectionné. Les commandes du
              volant n’activent pas le groupe clavier.
            </p>
            <p v-if="!inputs.length">En attente d’une entrée Windows…</p>
            <button
              v-for="[key, v] in inputs"
              class="device row"
              @click="
                m.Source = key;
                edit();
              "
            >
              {{ v.Name }}
              <span
                >{{ Math.max(0, Math.floor((st.Now - v.At) / 1000)) }} s</span
              ><Check v-if="m.Source === key" />
            </button>
          </section>
          <section>
            <h3>Périphérique</h3>
            <select
              :value="device.ID"
              @input.stop
              @change.stop="
                selected = ($event.target as HTMLSelectElement).value
              "
            >
              <option v-for="d in devices" :value="d.ID">{{ d.Name }}</option>
            </select>
            <label
              >Pilotage RGB<input
                type="checkbox"
                :disabled="!usable(device)"
                v-model="m.Enabled"
            /></label>
            <p>
              {{ support(device) }} ·
              {{
                device.LocalHID ? "détection directe" : device.Modes + " modes"
              }}
              ·
              {{ device.Matrix ? "matrice fournie" : "forme indicative" }}
            </p>
            <MouseLighting
              v-if="device.G502 && device.Direct"
              :mapping="m"
              :key="device.ID"
              :status="st.MouseStatus"
              :busy="dirty || !c.On || st.Locked"
              :active="
                st.ProbeID === device.ID && st.Until > st.Now ? st.ProbeLED : 0
              "
              @identify="
                (address) =>
                  address ? test(0, address) : command('test', { ID: '' })
              "
              @edit="edit"
            />
            <p v-if="device.Global">
              Une couleur est prélevée au centre de la forme au début du cycle.
              Elle reste fixe.
            </p>
            <p v-if="!usable(device)">
              Pilotage indisponible. Vérifie le mode du contrôleur ou la taille
              des zones dans OpenRGB.
            </p>
            <template v-if="tab === 1">
              <template
                v-if="
                  device.Direct &&
                  device.Kind === 5 &&
                  device.Name.toUpperCase().includes('G915')
                "
              >
                <label
                  >Lissage de la vague<input
                    type="checkbox"
                    v-model="m.Raw"
                    :true-value="false"
                    :false-value="true"
                /></label>
              </template>
              <label
                >Forme<select
                  v-model="m.Shape"
                  @change="fit(device, devices.indexOf(device), true)"
                >
                  <option v-for="x in shapes" :value="x">
                    {{ x === "Clavier" ? "Clavier 100%" : x }}
                  </option>
                </select></label
              >
              <div class="slider" v-for="[key, title] in dimensions">
                <div class="row">
                  {{ title }}<span>{{ m[key] }}</span>
                </div>
                <input
                  type="range"
                  :min="['Height', 'Width'].includes(key) ? 5 : 0"
                  :max="key === 'Rotation' ? 360 : 100"
                  v-model.number="m[key]"
                />
              </div>
              <label v-if="device.Direct && device.Count > 1"
                >Inverser les LED<input type="checkbox" v-model="m.Reverse"
              /></label>
              <label
                >Intensité (%)<input
                  type="number"
                  min="0"
                  max="100"
                  v-model.number="m.Light"
              /></label>
              <template v-if="device.Direct && device.Kind === 0">
                <p>
                  Test pendant 8 s sur la zone choisie. Les autres zones de
                  cette carte s’éteignent temporairement. Active d’abord le
                  pilotage.
                </p>
                <button
                  v-if="st.Until > st.Now"
                  @click="command('test', { ID: '' })"
                >
                  Arrêter le test ·
                  {{ Math.ceil((st.Until - st.Now) / 1000) }} s
                </button>
                <label
                  >LED à isoler (n°)<input
                    type="number"
                    min="1"
                    v-model.number="led"
                    @input.stop
                    @change.stop /></label
              ></template>
              <div
                v-for="(z, i) in device.Zones"
                class="device"
                style="flex-wrap: wrap"
              >
                <div class="row">
                  {{ z.Name }} · {{ z.Count }} LED<button
                    v-if="device.Direct && z.Max > z.Min"
                    @click="resize(i, z.Count)"
                  >
                    Ajuster
                  </button>
                </div>
                <div
                  class="actions"
                  v-if="device.Direct && device.Kind === 0 && z.Count"
                  style="margin-top: 8px; flex-wrap: wrap"
                >
                  <button :disabled="dirty" @click="test(i)">
                    Tester la zone
                  </button>
                  <button
                    v-if="device.Direct && z.Max > z.Min"
                    :disabled="dirty || led < 1 || led > z.Count"
                    @click="test(i, led)"
                  >
                    LED {{ led }}
                  </button>
                </div>
              </div></template
            >
            <template v-else-if="usable(device)">
              <template v-if="usable(device)">
                <label
                  >Appareil sans fil<input type="checkbox" v-model="m.Wireless"
                /></label>
                <p v-if="m.Wireless && !c.WindowsPower && !category(device)">
                  Active la lecture Windows ci-dessus pour associer une jauge si
                  elle est disponible. Le mode Éco fonctionne aussi sans jauge.
                </p>
                <label v-if="m.Wireless && c.WindowsPower"
                  >Jauge Windows<select v-model="m.Meter">
                    <option value="">Aucune association</option>
                    <option
                      v-if="m.Meter && !st.WindowsLevels?.[m.Meter]"
                      :value="m.Meter"
                    >
                      Indisponible
                    </option>
                    <option v-for="(b, id) in st.WindowsLevels" :value="id">
                      {{ b.Name }} · {{ String(id).slice(-4) }}
                    </option>
                  </select></label
                >
                <p
                  v-if="
                    m.Wireless &&
                    m.Meter &&
                    c.WindowsPower &&
                    st.WindowsLevels?.[m.Meter]
                  "
                >
                  Niveau associé ·
                  {{
                    st.Now - st.WindowsLevels[m.Meter].At < 900000
                      ? st.WindowsLevels[m.Meter].Percent + " %"
                      : "expiré"
                  }}
                </p>
                <label
                  >Mode Éco<input
                    type="checkbox"
                    :checked="ecoOn(device, m)"
                    @change="setEco($event)"
                /></label>
                <p v-if="ecoOn(device, m)">
                  Les LED utilisent 55 % de la luminosité choisie, ou 25 % quand
                  la batterie est à 20 % ou moins hors charge. Maximum
                  {{
                    device.Kind === 5 && !device.Name.toUpperCase().includes('G915')
                      ? c.FPS
                      : Math.min(c.FPS, device.Kind === 6 ? 10 : 15)
                  }}
                  FPS. Sans délai d’extinction défini, les LED s’éteignent après
                  60 s.
                </p>
              </template>
              <p>Source d’activité</p>
              <select v-model="m.Source">
                <option value="">
                  {{
                    ecoOn(device, m)
                      ? "Auto · " + autoSource(device)
                      : "Jamais de veille"
                  }}
                </option>
                <option :value="k" v-for="k in ['Clavier', 'Souris', 'Tous']">
                  {{ k }}
                </option>
                <option v-for="[key, v] in inputs" :value="key">
                  {{ v.Name }}
                </option>
                <option
                  v-if="m.Source.length === 12 && !st.Inputs[m.Source]"
                  :value="m.Source"
                >
                  Source en attente · {{ m.Source }}
                </option>
              </select>
              <p v-if="m.Source || ecoOn(device, m)">
                Dernière activité prise en compte ·
                {{
                  st.Ages[device.ID] >= 0
                    ? st.Ages[device.ID] + " s"
                    : "en attente"
                }}
                (réglages appliqués)
              </p>
              <label
                v-if="
                  (device.Kind === 5 || device.G502) && m.Source.length === 12
                "
                >Limiter au seul identifiant choisi<input
                  type="checkbox"
                  v-model="m.Strict"
              /></label>
              <p v-if="device.Kind === 5">
                Choisis « Clavier » pour ignorer la souris. La veille clavier
                commence après la première frappe détectée. Un identifiant
                individuel accepte aussi les autres claviers sauf en mode
                limité.
              </p>
              <label
                >Plancher des couleurs (%)<input
                  type="number"
                  min="0"
                  max="100"
                  v-model.number="m.Floor"
              /></label>
              <p>
                Essaie 30 % si le violet paraît trop sombre. Le noir et la
                veille restent préservés.
              </p>
              <label v-for="[key, title] in fields"
                >{{ title
                }}<input type="number" min="0" v-model.number="m[key]"
              /></label>
              <p>
                {{
                  ecoOn(device, m)
                    ? "En mode Éco, 0 s pour l’extinction utilise le délai de secours."
                    : "0 seconde désactive l’étape."
                }}
                Les délais partent de la dernière activité. Le réveil est
                immédiat.
              </p></template
            >
          </section>
        </div></template
      >
      <section v-if="tab === 1 && devices.length">
        <div class="row">
          <h3><Layers3 />Partager la disposition</h3>
          <div class="actions">
            <button @click="exportLayout"><Download />Exporter le plan</button>
            <button @click="($refs.plan as HTMLInputElement).click()">
              <Upload />Importer un plan
            </button>
            <input
              hidden
              ref="plan"
              type="file"
              accept=".json"
              @input.stop
              @change.stop="loadLayout"
            />
          </div>
        </div>
        <template v-if="slots.length">
          <p>
            Associe chaque forme à un seul appareil. Les cases ignorées
            conservent leurs réglages. Vérifie le résultat avant d’appliquer.
          </p>
          <label v-for="(slot, i) in slots"
            >{{ i + 1 }} · {{ slot.position.Shape }} ({{ slot.position.X }},
            {{ slot.position.Y }})
            <select v-model="slot.target" @input.stop @change.stop>
              <option value="">Ignorer</option>
              <option v-for="d in devices" :value="d.ID">{{ d.Name }}</option>
            </select></label
          >
          <div class="actions">
            <button @click="slots = []">Annuler l’import</button
            ><button @click="transfer" class="primary">
              Prévisualiser le plan
            </button>
          </div>
        </template>
      </section>
      <section v-if="tab === 3">
        <div class="row">
          <h3><Power />Démarrage Windows</h3>
          <button
            v-if="c.Startup && !st.StartOK"
            @click="command('startup-settings')"
            :disabled="st.Demo"
          >
            Ouvrir les paramètres Windows
          </button>
        </div>
        <label
          >Démarrer à l’ouverture de session<input
            type="checkbox"
            v-model="c.Startup"
        /></label>
        <p :style="{ color: st.StartOK ? '#71dfc7' : '#ffc277' }">
          {{ st.StartInfo }}
        </p>
        <button
          v-if="c.Startup && !st.StartOK"
          @click="
            dirty = true;
            apply();
          "
        >
          Réparer le démarrage
        </button>
      </section>
      <OpenRGBSettings
        v-if="tab === 3"
        :st="st"
        :c="c"
        :dirty="dirty"
        @manage="integration"
      />
      <TowerSettings v-if="tab === 3" :c="c" :devices="devices" />
      <section v-if="tab === 3">
        <details class="advanced">
          <summary>Diagnostic des périphériques</summary>
          <div class="row">
            <h3><Monitor />Compatibilité</h3>
            <div class="actions">
              <button
                @click="
                  guide = true;
                  step = 0;
                  tab = 0;
                "
              >
                Ouvrir l’assistant
              </button>
              <button @click="download('diagnostic', diagnostic(st))">
                <Download />Rapport anonyme
              </button>
            </div>
          </div>
          <p>
            Le rapport contient les capacités et les nombres de LED, sans nom,
            identifiant matériel, profil ou chemin Windows.
          </p>
          <div class="device row" v-for="d in devices">
            <strong>{{ d.Name }}</strong><span
              >{{ d.Modes }} modes · {{ d.Zones?.length || 0 }} zones</span
            ><b :style="{ color: usable(d) ? '#71dfc7' : '#ffc277' }">{{
              support(d)
            }}</b>
          </div>
          <p>
            Direct permet les animations. Couleur fixe utilise le centre de la
            forme au début du cycle. Lecture seule indique qu’aucun mode
            exploitable n’a été identifié.
          </p>
          <template v-if="!st.Demo">
            <h3>Souris Logitech</h3>
            <p>
              {{
                st.MouseSearch ||
                (st.Online
                  ? "En attente de stabilisation USB…"
                  : "En attente du serveur OpenRGB…")
              }}
            </p>
            <button
              v-if="!devices.some((d) => d.G502)"
              :disabled="!st.Online || st.MouseSearching || st.Scanning"
              @click="command('mouse-search')"
            >
              <RefreshCw /> Rechercher la G502 via HID++
            </button>
            <p>Cette recherche ne relance pas la détection de la carte mère.</p>
          </template>
          <div class="row">
            <h3>
              <Keyboard />
              {{
                g915 || Object.values(c.Maps).some((v) => v.KeyLayout)
                  ? "Diagnostic G915"
                  : "Détection OpenRGB"
              }}
            </h3>
            <button
              :disabled="!st.Online || st.Demo || st.Scanning || dirty"
              @click="rescan"
            >
              <RefreshCw /> Redétecter les périphériques
            </button>
          </div>
          <p v-if="g915 || Object.values(c.Maps).some((v) => v.KeyLayout)">
            RGB · {{ keyboardStatus() }}<br />Claviers Windows ·
            {{
              st.KeyboardAt
                ? "dernière activité il y a " +
                  Math.max(0, Math.floor((st.Now - st.KeyboardAt) / 1000)) +
                  " s"
                : "aucune frappe depuis le lancement"
            }}<br />Batterie G915 ·
            {{
              st.Config.NoBattery
                ? "Lecture désactivée"
                : charge("Clavier")
                  ? charge("Clavier")?.Percent + " %"
                  : st.MonitoringReady
                    ? "Aucune mesure récente"
                    : "En attente de stabilisation"
            }}
          </p>
          <p v-if="st.Missing">
            {{ st.Missing }} · périphérique configuré absent de la liste
            OpenRGB. Réveille les appareils avant la détection.
          </p>
          <p v-if="st.ScanResult">{{ st.ScanResult }}</p>
          <p>
            Réveille les appareils avant de relancer la recherche. Les effets
            peuvent s’interrompre quelques secondes. La lecture des batteries
            reprend 5 s après la recherche.
          </p>
        </details>
      </section>
      <section v-if="tab === 3">
        <div class="row agent-heading">
          <h3>Agent Windows · v{{ st.Version }}</h3>
          <a
            href="https://github.com/SlimEmShady/PrismRGB"
            target="_blank"
            rel="noopener noreferrer"
            @click="openRepository"
          >
            PrismRGB sur GitHub <ExternalLink aria-hidden="true" />
          </a>
        </div>
        <label
          >Rechercher les mises à jour au démarrage
          <input
            type="checkbox"
            :checked="!c.NoUpdates"
            @change="c.NoUpdates = !($event.target as HTMLInputElement).checked"
          />
        </label>
        <p v-if="st.ReleaseStatus" role="status">{{ st.ReleaseStatus }}</p>
        <div class="actions" style="flex-wrap: wrap">
          <button v-if="st.ReleaseVersion" class="primary"
            :disabled="dirty || st.ReleaseBusy || st.Demo" @click="update?.open()">
            <Download /> Installer la mise à jour
          </button>
          <button :disabled="dirty || st.Demo || st.ReleaseBusy" @click="command('check-release')">
            Vérifier maintenant
          </button>
        </div>
        <div class="actions" style="flex-wrap: wrap">
          <button @click="systemAction('restart')">
            <RefreshCw /> Redémarrer l’agent
          </button>
        </div>
        <label
          >Éteindre au verrouillage de Windows<input
            type="checkbox"
            v-model="c.Lock" /></label
        ><label
          >Fréquence maximale<select v-model="c.FPS">
            <option v-for="n in [5, 10, 15, 24, 30, 45, 60]" :value="n">
              {{ n }} FPS
            </option>
          </select></label
        >
        <p>Ctrl + Alt + L · Allumer ou éteindre les LED pilotées</p>
        <p>
          Fermer la fenêtre laisse l’agent actif. Utilise le menu Démarrer pour
          revenir ici.
        </p>
        <button @click="command('quit')">Quitter PrismRGB</button>
      </section>
    </main>
  </div>
  <div class="empty" v-else>{{ msg || "Connexion à PrismRGB…" }}</div>
</template>
