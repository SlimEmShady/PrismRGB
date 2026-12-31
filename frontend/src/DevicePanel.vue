<script setup lang="ts">
import { computed, ref, toRefs } from "vue";
import { Check } from "lucide-vue-next";
import ValueSlider from "./ValueSlider.vue";
import Board from "./Board.vue";
import MouseLighting from "./MouseLighting.vue";
import { category } from "./deviceInfo";
import { shapes, usable, support } from "./sharing";
import type { State, Config, Device, Mapping } from "./types";
const props = defineProps<{
  st: State;
  c: Config;
  devices: Device[];
  tab: number;
  dirty: boolean;
  command: (action: string, body?: unknown) => Promise<void>;
  ecoOn: (device: Device, mapping: Mapping) => boolean;
  setEco: (event: Event, mapping: Mapping) => void;
  fit: (device: Device, i: number, reset: boolean) => void;
}>();
const emit = defineEmits<{ edit: [] }>();
const edit = () => emit("edit");
const selected = defineModel<string>("selected", { required: true });
const msg = defineModel<string>("message", { required: true });
const { devices, c, st } = toRefs(props);
const p = computed(() => c.value.Profiles[c.value.Index]);
function autoSource(d: Device) {
  return d.Kind === 5 ? "Clavier" : d.Kind === 6 ? "Souris" : "Tous";
}
const led = ref(1);
function arrange() {
  devices.value.forEach((d, i) => props.fit(d, i, true));
  edit();
}
function test(i: number, n = 0) {
  props.command("test", { ID: device.value.ID, Zone: i, Size: n });
}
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
const device = computed(
  () => devices.value.find((x) => x.ID === selected.value) || devices.value[0],
);
const m = computed(() => c.value.Maps[device.value.ID]);
const inputs = computed(() =>
  Object.entries(st.value?.Inputs || {})
    .filter(([id]) => id.length === 12)
    .sort((a, b) => b[1].At - a[1].At),
);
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
    props.command("resize", { ID: id, Zone: i, Size: +v }).then(() =>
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
</script>
<template>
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
        Déplace les appareils sur l’effet. Tire le coin blanc pour ajuster leur
        taille.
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
      <p>{{ p.Name }} · {{ p.Effect }} · {{ p.Angle }}° · Formes indicatives</p>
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
          Sélectionne une position puis allume la LED pour vérifier sa touche
          physique. Si elle diffère, indique la touche allumée. Les deux
          positions seront échangées.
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
            extra.Code ? " · 0x" + extra.Code.toString(16).toUpperCase() : ""
          }}
        </p>
        <div class="row">
          <button @click="test(extra.Zone, extra.LED)">Identifier la LED</button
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
        Appuie sur le clavier ou bouge la souris, puis associe la source qui
        vient de réagir au périphérique sélectionné. Les commandes du volant
        n’activent pas le groupe clavier.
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
        <span>{{ Math.max(0, Math.floor((st.Now - v.At) / 1000)) }} s</span
        ><Check v-if="m.Source === key" />
      </button>
    </section>
    <section>
      <h3>Périphérique</h3>
      <select
        :value="device.ID"
        @input.stop
        @change.stop="selected = ($event.target as HTMLSelectElement).value"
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
        {{ device.LocalHID ? "détection directe" : device.Modes + " modes" }}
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
        Une couleur est prélevée au centre de la forme au début du cycle. Elle
        reste fixe.
      </p>
      <p v-if="!usable(device)">
        Pilotage indisponible. Vérifie le mode du contrôleur ou la taille des
        zones dans OpenRGB.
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
        <ValueSlider
          v-for="[key, title] in dimensions"
          :key="device.ID + key"
          :label="title"
          :min="['Height', 'Width'].includes(key) ? 5 : 0"
          :max="key === 'Rotation' ? 360 : 100"
          :increment="key === 'Rotation' ? 18 : 1"
          :unit="key === 'Rotation' ? '°' : '%'"
          v-model="m[key]"
          @edit="edit"
        />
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
            Test pendant 8 s sur la zone choisie. Les autres zones de cette
            carte s’éteignent temporairement. Active d’abord le pilotage.
          </p>
          <button v-if="st.Until > st.Now" @click="command('test', { ID: '' })">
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
            <button :disabled="dirty" @click="test(i)">Tester la zone</button>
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
            Active la lecture Windows ci-dessus pour associer une jauge si elle
            est disponible. Le mode Éco fonctionne aussi sans jauge.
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
              @change="setEco($event, m)"
          /></label>
          <p v-if="ecoOn(device, m)">
            Les LED utilisent 55 % de la luminosité choisie, ou 25 % quand la
            batterie est à 20 % ou moins hors charge. Maximum
            {{
              device.Kind === 5 && !device.Name.toUpperCase().includes("G915")
                ? c.FPS
                : Math.min(c.FPS, device.Kind === 6 ? 10 : 15)
            }}
            FPS. Sans délai d’extinction défini, les LED s’éteignent après 60 s.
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
            st.Ages[device.ID] >= 0 ? st.Ages[device.ID] + " s" : "en attente"
          }}
          (réglages appliqués)
        </p>
        <label
          v-if="(device.Kind === 5 || device.G502) && m.Source.length === 12"
          >Limiter au seul identifiant choisi<input
            type="checkbox"
            v-model="m.Strict"
        /></label>
        <p v-if="device.Kind === 5">
          Choisis « Clavier » pour ignorer la souris. La veille clavier commence
          après la première frappe détectée. Un identifiant individuel accepte
          aussi les autres claviers sauf en mode limité.
        </p>
        <label
          >Plancher des couleurs (%)<input
            type="number"
            min="0"
            max="100"
            v-model.number="m.Floor"
        /></label>
        <p>
          Essaie 30 % si le violet paraît trop sombre. Le noir et la veille
          restent préservés.
        </p>
        <label v-for="[key, title] in fields"
          >{{ title }}<input type="number" min="0" v-model.number="m[key]"
        /></label>
        <p>
          {{
            ecoOn(device, m)
              ? "En mode Éco, 0 s pour l’extinction utilise le délai de secours."
              : "0 seconde désactive l’étape."
          }}
          Les délais partent de la dernière activité. Le réveil est immédiat.
        </p></template
      >
    </section>
  </div>
</template>
