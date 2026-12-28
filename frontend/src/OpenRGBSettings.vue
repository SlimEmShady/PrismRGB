<script setup lang="ts">
import { Monitor } from "lucide-vue-next";
import type { State, Config } from "./types";
defineProps<{ st: State; c: Config; dirty: boolean }>();
const emit = defineEmits<{ manage: [action: string] }>();
</script>
<template>
  <section>
    <div class="row">
      <h3><Monitor />OpenRGB {{ st.Integration.Version }}</h3>
      <strong :style="{ color: st.Online ? '#71dfc7' : '#ffc277' }">{{
        st.Demo ? "Simulation" : st.Online ? "Connecté" : "En attente"
      }}</strong>
    </div>
    <p v-if="st.Integration.Service">
      Service Windows · {{ st.Integration.Start }}
    </p>
    <p v-else-if="!st.Online && !st.Demo">
      PrismRGB attend le serveur local sur le port 6742.
    </p>
    <button
      v-if="!st.Demo && !st.Integration.Installed && !st.Online"
      :disabled="dirty || st.Integration.Busy"
      @click="emit('manage', 'install')"
    >
      Installer OpenRGB
    </button>
    <details class="advanced">
      <summary>Connexion et mises à jour</summary>
      <template v-if="st.Integration.Service">
        <p>
          Le démarrage différé laisse Windows initialiser les périphériques.
          Changer ce réglage nécessite une autorisation Windows et concerne tous
          les utilisateurs.
        </p>
        <button
          v-if="!st.Integration.Start.toLowerCase().includes('différé')"
          :disabled="st.Integration.Busy || dirty"
          @click="emit('manage', 'delayed')"
        >
          Passer au démarrage différé
        </button>
      </template>
      <label v-else
        >Au lancement<select v-model="c.OpenRGBMode" id="openrgb-mode">
          <option value="">OpenRGB réduit</option>
          <option value="external">Serveur externe uniquement</option>
          <option v-if="c.OpenRGBMode === 'portable'" value="portable">
            Serveur portable
          </option>
        </select></label
      >
      <p v-if="dirty">
        Attends la fin de l’enregistrement avant la maintenance.
      </p>
      <div class="actions">
        <button
          :disabled="st.Demo || st.Integration.Busy || dirty"
          @click="emit('manage', 'inspect')"
        >
          Actualiser
        </button>
        <button
          v-if="st.Integration.Installed"
          :disabled="st.Demo || st.Integration.Busy || dirty"
          @click="emit('manage', 'upgrade')"
        >
          Mettre à jour OpenRGB
        </button>
      </div>
    </details>
    <p v-if="st.Integration.Result" role="status">
      {{ st.Integration.Result }}
    </p>
  </section>
</template>
