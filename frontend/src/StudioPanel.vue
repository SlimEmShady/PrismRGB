<script setup lang="ts">
import { computed, ref, nextTick } from "vue";
import {
  Download,
  Upload,
  Sun,
  Plus,
  Copy,
  LockKeyhole,
  Trash2,
  Keyboard,
  Mouse,
  Monitor,
  Palette,
  RefreshCw,
} from "lucide-vue-next";
import ValueSlider from "./ValueSlider.vue";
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
const presets = computed(() => c.value.Profiles.filter((v) => v.Builtin));
const personal = computed(() => c.value.Profiles.filter((v) => !v.Builtin));
const full = computed(() => personal.value.length >= 64);
const nameField = ref<HTMLInputElement>();
const english = computed(() => c.value.Language === "en");
function preset(profile: Profile) {
  c.value.Index = c.value.Profiles.indexOf(profile);
  edit();
}
function uniqueName(name: string, suffix = "") {
  const taken = new Set(
    c.value.Profiles.map((v) => v.Name.trim().toLowerCase()),
  );
  for (let n = 1; ; n++) {
    const end = suffix + (n === 1 ? "" : " " + n);
    const candidate = name.slice(0, 32 - end.length).trimEnd() + end;
    if (!taken.has(candidate.toLowerCase())) return candidate;
  }
}
function add(profile: Profile, suffix = "") {
  if (full.value)
    return emit("message", "Limite de 64 profils personnels atteinte");
  const index = personal.value.length;
  c.value.Profiles.splice(index, 0, {
    ...profile,
    Builtin: false,
    Name: uniqueName(
      profile.Name.trim() || (english.value ? "New profile" : "Nouveau profil"),
      suffix,
    ),
    Palette: [...profile.Palette],
    App: "",
  });
  c.value.Index = index;
  edit();
  nextTick(() => {
    nameField.value?.focus();
    nameField.value?.select();
  });
}
function createProfile() {
  add({
    Name: "",
    Effect: "Fixe",
    Palette: ["#ffffff"],
    Light: 80,
    Sat: 100,
    Angle: 0,
    Speed: 14,
    App: "",
  });
}
function duplicate() {
  add(p.value, english.value ? " · copy" : " · copie");
}
function remove() {
  if (p.value.Builtin) return;
  c.value.Profiles.splice(c.value.Index, 1);
  c.value.Index = Math.max(0, c.value.Index - 1);
  edit();
}
function exportFile() {
  const { Name, Effect, Palette, Speed, Light, Sat, Angle } = p.value;
  download("effet", { Name, Effect, Palette, Speed, Light, Sat, Angle });
}
async function importFile(e: Event) {
  const el = e.target as HTMLInputElement;
  try {
    if (!el.files?.length) return;
    if (el.files[0].size > 65536 || full.value) throw Error();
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
          :key="v.Name"
          translate="no"
          @click="preset(v)"
          :class="{ active: p === v }"
        >
          <i
            :style="{
              background: 'linear-gradient(110deg,' + v.Palette.join(',') + ')',
            }"
          ></i
          >{{ v.Name }}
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
          <h3>Profils par défaut</h3>
          <span class="sub"
            >Sélectionne un profil sans écraser tes réglages</span
          >
        </div>
        <div class="tiles">
          <button
            v-for="v in presets"
            :key="v.Name"
            translate="no"
            @click="preset(v)"
            :class="{ chosen: p === v }"
          >
            <b
              :style="{
                background:
                  'linear-gradient(115deg,' + v.Palette.join(',') + ')',
              }"
            ></b
            >{{ v.Name }}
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
          <button @click="createProfile" :disabled="full">
            <Plus />Créer un profil
          </button>
        </div>
        <select v-model="c.Index" aria-label="Profil">
          <optgroup
            v-if="personal.length"
            :label="english ? 'My profiles' : 'Mes profils'"
          >
            <option
              translate="no"
              v-for="(v, i) in personal"
              :key="i"
              :value="i"
            >
              {{ v.Name }}
            </option>
          </optgroup>
          <optgroup
            :label="english ? 'Default profiles' : 'Profils par défaut'"
          >
            <option
              translate="no"
              v-for="(v, i) in presets"
              :key="v.Name"
              :value="personal.length + i"
            >
              {{ v.Name }}
            </option>
          </optgroup>
        </select>
        <div class="row profile-actions">
          <small v-if="p.Builtin"><LockKeyhole />Profil verrouillé</small>
          <button @click="duplicate" :disabled="full"><Copy />Dupliquer</button>
          <button v-if="!p.Builtin" @click="remove" title="Supprimer">
            <Trash2 />Supprimer
          </button>
        </div>
        <p v-if="full">Limite de 64 profils personnels atteinte</p>
        <fieldset :disabled="p.Builtin" :key="c.Index">
          <label v-if="!p.Builtin"
            >Nom<input
              ref="nameField"
              v-model="p.Name"
              maxlength="32"
              @blur="
                if (!p.Name.trim()) {
                  p.Name = uniqueName(
                    english ? 'New profile' : 'Nouveau profil',
                  );
                  edit();
                }
              "
          /></label>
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
        </fieldset>
      </section>
      <section>
        <h3><Sun /> Réglages de l’effet</h3>
        <fieldset :disabled="p.Builtin" :key="c.Index">
          <template v-for="[key, name, max, unit] in sliders" :key="key">
            <ValueSlider
              v-if="
                key !== 'Speed' || ['Vague', 'Respiration'].includes(p.Effect)
              "
              v-model="p[key]"
              :label="name"
              :max="max"
              :unit="unit"
              @edit="edit"
            />
          </template>
          <label
            >Jeu au premier plan<input
              v-model="p.App"
              placeholder="Le Mans Ultimate.exe"
          /></label>
        </fieldset>
        <div class="actions">
          <button @click="exportFile"><Download />Exporter</button
          ><button
            :disabled="full"
            @click="($refs.file as HTMLInputElement).click()"
          >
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
