<script setup lang="ts">
import { computed, ref } from "vue";
import {
  Download,
  Upload,
  Sun,
  Plus,
  Trash2,
  Keyboard,
  Mouse,
  Monitor,
  Palette,
  RefreshCw,
} from "lucide-vue-next";
import { presets } from "./presets";
import { category } from "./deviceInfo";
import { support, usable, download, shapes } from "./sharing";
import type { State, Config, Device, Mapping, Profile } from "./types";
import Landscape from "./Landscape.vue";
const props = defineProps<{
  st: State;
  c: Config;
  devices: Device[];
  guide: boolean;
  dirty: boolean;
  g915: boolean;
  charge: (key: string) => { Percent: number; Charging: boolean } | null;
  ecoOn: (device: Device, mapping: Mapping) => boolean;
  setEco: (event: Event, mapping: Mapping) => void;
  fit: (device: Device, i: number, reset: boolean) => void;
}>();
const emit = defineEmits<{
  finish: [];
  pick: [id: string];
  edit: [];
  refresh: [];
  rescan: [];
  message: [text: string];
}>();
const edit = () => emit("edit");
const step = ref(0);
const c = computed(() => props.c);
const p = computed(() => c.value.Profiles[c.value.Index]);
const sliders = [
  ["Light", "Luminosité", 100, "%"],
  ["Speed", "Vitesse", 100, "%"],
  ["Sat", "Saturation", 100, "%"],
  ["Angle", "Direction", 360, "°"],
] as const;
const gradient = computed(
  () =>
    "linear-gradient(90deg," +
    p.value.Palette.concat([...p.value.Palette].reverse()).join(",") +
    ")",
);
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
    emit("message", "Profil invalide");
  }
  el.value = "";
}
</script>
<template>
  <section class="guided" v-if="!c.Guided || guide">
    <div class="row">
      <strong>PREMIÈRE CONFIGURATION · {{ step + 1 }} / 3</strong
      ><button class="plain" @click="emit('finish')">
        Enregistrer et fermer
      </button>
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
        Active le pilotage des appareils de ton choix. Les autres gardent leur
        réglage actuel.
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
        Choisis la silhouette la plus proche. Sur batterie, le mode Éco réduit
        la luminosité. Tu pourras régler les délais dans Énergie.
      </p>
      <div
        class="row setupItem"
        v-for="d in devices.filter((v) => c.Maps[v.ID].Enabled && usable(v))"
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
      <button v-else class="primary" @click="emit('finish')">
        Enregistrer et ouvrir le studio
      </button>
    </div>
  </section>
  <div class="cols" v-else>
    <div>
      <section class="hero">
        <Landscape :colors="p.Effect === 'Fixe' ? [p.Palette[0]] : p.Palette" />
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
          <button title="Relire le SDK" @click="emit('refresh')">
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
          <button :disabled="st.Scanning || dirty" @click="emit('rescan')">
            Redétecter les périphériques
          </button>
        </div>
        <p v-if="st.Missing">
          {{ st.Missing }} · périphérique configuré absent de la liste OpenRGB.
          Réveille les appareils avant la détection.
        </p>
        <p v-if="st.ScanResult">{{ st.ScanResult }}</p>
        <p v-if="!devices.length">
          Aucun contrôleur détecté. Vérifie la connexion OpenRGB.
        </p>
        <div v-for="d in devices" class="device row">
          <component
            :is="d.Kind === 5 ? Keyboard : d.Kind === 6 ? Mouse : Monitor"
          /><button class="plain" @click="emit('pick', d.ID)">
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
</template>
