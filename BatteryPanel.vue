<script setup lang="ts">
import { computed } from "vue";
import { BatteryCharging, Mouse, Keyboard, RefreshCw } from "lucide-vue-next";
import { category, clock } from "./deviceInfo";
import type { State, Config, Device } from "./types";
const props = defineProps<{
  st: State;
  c: Config;
  language: "en" | "fr";
  devices: Device[];
  charge: (k: string) => State["Batteries"][string] | null;
}>();
const emit = defineEmits<{ windows: []; measure: []; copy: [] }>();
const wireless = computed(() =>
  ["Clavier", "Souris"].filter((k) =>
    props.devices.some((d) => category(d) === k),
  ),
);
function readLabel(k: string) {
  const v = props.st;
  if (v.Reading) return "Lecture en cours…";
  const b = props.charge(k);
  if (b)
    return (
      (b.Charging ? "En charge · " : "") +
      "Relevé à " +
      clock(b.At, props.language) +
      (v.Attempts[k] > b.At ? " · dernière tentative échouée" : "")
    );
  if (v.Attempts[k])
    return v.Batteries[k] ? "Mesure expirée" : "Aucun niveau obtenu";
  return "En attente de mesure";
}
</script>
<template>
  <section>
    <div class="row">
      <h3><BatteryCharging />Batteries Windows</h3>
      <button
        v-if="c.WindowsPower"
        :disabled="!st.Config.WindowsPower || st.WindowsBusy"
        @click="emit('windows')"
      >
        {{ st.WindowsBusy ? "Lecture…" : "Actualiser" }}
      </button>
    </div>
    <label
      >Lire les niveaux publiés par Windows<input
        type="checkbox"
        v-model="c.WindowsPower"
    /></label>
    <p>
      Option locale, toutes les 5 minutes. Certains appareils Bluetooth ne
      publient aucun niveau. La valeur peut être mise en cache par Windows.
    </p>
    <template v-if="c.WindowsPower">
      <p v-if="!st.Config.WindowsPower">Applique pour démarrer la lecture.</p>
      <p v-else-if="st.WindowsError">{{ st.WindowsError }}</p>
      <div v-for="(b, id) in st.WindowsLevels" class="device row">
        {{ b.Name }} · {{ String(id).slice(-4)
        }}<strong
          >{{ st.Now - b.At < 900000 ? b.Percent + " %" : "Expiré" }} ·
          {{ clock(b.At, language) }}</strong
        >
      </div>
    </template>
    <label v-if="c.WindowsPower || (wireless.length && !c.NoBattery)"
      >Afficher les niveaux près de l’horloge<input
        type="checkbox"
        v-model="c.HideLevels"
        :true-value="false"
        :false-value="true"
    /></label>
  </section>
  <section v-if="wireless.length">
    <div class="row">
      <h3><BatteryCharging />Batteries LIGHTSPEED</h3>
      <button
        :disabled="
          !st.MonitoringReady || st.Reading || st.Now - st.LastManual < 15000
        "
        @click="emit('measure')"
      >
        <RefreshCw />{{
          st.Reading
            ? "Lecture en cours…"
            : st.Now - st.LastManual < 15000
              ? "Réessayer dans " +
                Math.ceil((15000 - st.Now + st.LastManual) / 1000) +
                " s"
              : "Relever maintenant"
        }}
      </button>
    </div>
    <p v-if="st.ReadBlock">{{ st.ReadBlock }}</p>
    <div class="batteryGrid" v-if="!c.NoBattery">
      <div
        v-for="k in wireless"
        :class="{ mouse: k === 'Souris' }"
        class="chargeCard"
      >
        <div class="row">
          <strong
            ><component :is="k === 'Clavier' ? Keyboard : Mouse" />
            {{ devices.find((d) => category(d) === k)?.Name || k }}</strong
          ><b>{{ charge(k) ? charge(k)?.Percent + " %" : "—" }}</b>
        </div>
        <div class="meter">
          <div :style="{ width: (charge(k)?.Percent || 0) + '%' }"></div>
        </div>
        <small>{{ readLabel(k) }}</small>
      </div>
    </div>
    <template v-if="!c.NoBattery">
      <div v-if="st.Reading" class="banner">
        Interrogation des récepteurs Logitech… (12 s maximum)
      </div>
      <div v-else-if="st.LastScan">
        <p>
          Dernière tentative à {{ clock(st.LastScan, language) }} ·
          {{ st.Found }} niveau(x) obtenu(s)
        </p>
        <div v-if="st.ReadError" class="banner">{{ st.ReadError }}</div>
        <details v-if="st.ReadLog" :open="!!st.ReadError">
          <summary>Diagnostic USB</summary>
          <pre
            style="
              white-space: pre-wrap;
              overflow-wrap: anywhere;
              line-height: 1.55;
            "
            >{{ st.ReadLog }}</pre>
          <button @click="emit('copy')">Copier le diagnostic</button>
        </details>
      </div>
      <p>
        Premier relevé après détection, sans frappe ni mouvement. Si une jauge
        reste vide, deux nouvelles tentatives sont prévues après 15 puis 45
        secondes. Ensuite, relevé toutes les 5 minutes en activité ou après une
        minute en cas d’échec. Les mesures expirent après 15 minutes.
      </p>
    </template>
    <label
      >Lire les batteries Logitech<input
        type="checkbox"
        v-model="c.NoBattery"
        :true-value="false"
        :false-value="true"
    /></label>
  </section>
</template>
