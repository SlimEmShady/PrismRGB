<script setup lang="ts">
import { RefreshCw, Download, ExternalLink } from "lucide-vue-next";
import type { Config, State } from "./types";
defineProps<{ c: Config; st: State; dirty: boolean }>();
const emit = defineEmits<{
  update: [];
  restart: [];
  message: [text: string];
  command: [action: string];
}>();
async function openRepository(event: MouseEvent) {
  const { openPrismRepository } = window as Window & {
    openPrismRepository?: () => Promise<void>;
  };
  if (!openPrismRepository) return;
  event.preventDefault();
  try {
    await openPrismRepository();
  } catch {
    emit("message", "Impossible d’ouvrir GitHub. Copie l’adresse du lien.");
  }
}
</script>
<template>
  <section>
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
    <p v-if="st.Usage" class="sub" translate="no">
      {{ c.Language === "fr" ? "Agent seul" : "Agent only" }} · CPU
      {{
        st.Usage.CPU.toLocaleString(c.Language, { maximumFractionDigits: 2 })
      }}
      % · RAM
      {{
        (st.Usage.WorkingSet / 1048576).toLocaleString(c.Language, {
          maximumFractionDigits: 1,
        })
      }}
      {{ c.Language === "fr" ? "Mio" : "MiB" }}
    </p>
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
      <button
        v-if="st.ReleaseVersion"
        class="primary"
        :disabled="dirty || st.ReleaseBusy || st.Demo"
        @click="emit('update')"
      >
        <Download /> Installer la mise à jour
      </button>
      <button
        :disabled="dirty || st.Demo || st.ReleaseBusy"
        @click="emit('command', 'check-release')"
      >
        Vérifier maintenant
      </button>
    </div>
    <div class="actions" style="flex-wrap: wrap">
      <button @click="emit('restart')"><RefreshCw /> Redémarrer l’agent</button>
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
    <button @click="emit('command', 'quit')">Quitter PrismRGB</button>
  </section>
</template>
