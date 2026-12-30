<script setup lang="ts">
import AgentSettings from "./AgentSettings.vue";
import LayoutTransfer from "./LayoutTransfer.vue";
import StudioPanel from "./StudioPanel.vue";
import { vLocalize } from "./localize";
import ReleaseUpdate from "./ReleaseUpdate.vue";
import LanguageFlags from "./LanguageFlags.vue";
import { useAgent } from "./useAgent";
import OpenRGBSettings from "./OpenRGBSettings.vue";
import { category } from "./deviceInfo";
import TowerSettings from "./TowerSettings.vue";
import BatteryPanel from "./BatteryPanel.vue";
import DevicePanel from "./DevicePanel.vue";
import { ref, computed, watch } from "vue";
import { type Language } from "./i18n";
import {
  Power,
  Settings2,
  Keyboard,
  Monitor,
  Layers3,
  SlidersHorizontal,
  BatteryCharging,
  RefreshCw,
  Download,
  RotateCcw,
} from "lucide-vue-next";

import type { State, Mapping, Device, Config } from "./types";
import { shapes, usable, support, download, diagnostic } from "./sharing";
const update = ref<InstanceType<typeof ReleaseUpdate>>();
const guide = ref(false);
async function finish() {
  c.value.Guided = true;
  guide.value = false;
  tab.value = 0;
  edit();
  await apply();
}
function ecoOn(d: Device, v: Mapping) {
  return !v.NoEco && (!!category(d) || v.Eco);
}
function setEco(e: Event, v: Mapping) {
  const on = (e.target as HTMLInputElement).checked;
  v.Eco = on;
  v.NoEco = !on;
  edit();
}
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
const tabs = ["Studio", "Disposition", "Énergie", "Réglages"];
const icons = [SlidersHorizontal, Layers3, BatteryCharging, Settings2];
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
const devices = computed(
  () => st.value?.Devices?.filter((d) => cfg.value?.Maps[d.ID]) || [],
);
const { api, command, apply, onInput, edit, missedPolls } = useAgent({
  st,
  cfg,
  msg,
  dirty,
  stopped,
  tab,
  fit,
});
function setLanguage(value: Language) {
  if (value === language.value) return;
  c.value.Language = value;
  edit();
}
async function integration(Action: string) {
  if (dirty.value) {
    await apply();
    if (dirty.value) return;
  }
  await command("integration", { Action });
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
</script>
<template>
  <div v-if="stopped" class="empty">
    Agent arrêté. Tu peux fermer cet onglet.
  </div>
  <div
    v-else-if="st && cfg"
    v-localize="language"
    @input="onInput"
    @change="edit"
  >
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
      <ReleaseUpdate
        ref="update"
        :st="st"
        :dirty="dirty"
        :api="api"
        :settings="tab === 3"
        :language="language"
      />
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
      <StudioPanel
        v-if="tab === 0"
        :devices="devices"
        :c="c"
        :st="st"
        :dirty="dirty"
        :guide="guide"
        :g915="!!g915"
        :charge="charge"
        :eco-on="ecoOn"
        :set-eco="setEco"
        :fit="fit"
        @finish="finish"
        @pick="
          selected = $event;
          tab = 1;
        "
        @edit="edit"
        @rescan="rescan"
        @refresh="command('refresh')"
        @message="msg = $event"
      />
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
      <DevicePanel
        v-if="tab === 1 || tab === 2"
        :st="st"
        :tab="tab"
        :c="c"
        :devices="devices"
        :dirty="dirty"
        :command="command"
        :fit="fit"
        :set-eco="setEco"
        :eco-on="ecoOn"
        v-model:selected="selected"
        v-model:message="msg"
        @edit="edit"
      />
      <LayoutTransfer
        v-if="tab === 1 && devices.length"
        :devices="devices"
        :c="c"
        @edit="edit"
        @message="msg = $event"
      />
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
      <AgentSettings
        v-if="tab === 3"
        :st="st"
        :c="c"
        :dirty="dirty"
        @update="update?.open()"
        @restart="systemAction('restart')"
        @command="command"
        @message="msg = $event"
      />
    </main>
  </div>
  <div class="empty" v-else>{{ msg || "Connexion à PrismRGB…" }}</div>
</template>
