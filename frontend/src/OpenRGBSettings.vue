<script setup lang="ts">
import { computed } from "vue";
import { Monitor } from "lucide-vue-next";
import type { State, Config } from "./types";
const props = defineProps<{ st: State; c: Config; dirty: boolean }>();
const twoStage = computed(() =>
  props.st.Integration.IT5711 || props.st.Devices?.some((d) => d.Split),
);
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
      <span>Service Windows ·</span> <span>{{ st.Integration.Start }}</span>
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
        <p v-if="st.FirstSDKMillis > 0">
          <span>Première connexion depuis le lancement de PrismRGB</span> ·
          {{ Math.round(st.FirstSDKMillis / 100) / 10 }} s
        </p>
        <p v-if="st.FirstBoardMillis > 0">
          <span>Premier envoi à la carte mère</span> ·
          {{ Math.round(st.FirstBoardMillis / 100) / 10 }} s
        </p>
        <p v-if="st.BootPhase === 'ready'">
          Redémarrage du service confirmé avant la connexion.
        </p>
        <template v-if="st.Integration.Start && st.Integration.Start !== 'Désactivé'">
          <p v-if="twoStage">
            Après stabilisation USB, PrismRGB redémarre une seule fois le service
            qu’il vient de lancer avant d’appliquer les effets. Les autres clients
            OpenRGB peuvent être brièvement déconnectés.
          </p>
          <p v-else>
            Le démarrage accéléré attend au moins 30 s après la connexion et
            vérifie la stabilité USB. Si les vérifications échouent, Windows
            conserve son démarrage différé.
          </p>
          <p>
            Ce réglage nécessite une autorisation Windows et concerne tous les
            utilisateurs. Si les LED clignotent, repasse au démarrage différé.
          </p>
          <div class="actions">
            <button
              v-if="twoStage && !st.Integration.Guarded"
              :disabled="st.Demo || st.Integration.Busy || dirty"
              @click="emit('manage', 'guarded')"
            >
              Activer le démarrage en deux temps
            </button>
            <button
              v-else-if="!twoStage && !st.Integration.Adaptive"
              :disabled="st.Demo || st.Integration.Busy || dirty"
              @click="emit('manage', 'adaptive')"
            >
              Activer le démarrage accéléré
            </button>
            <button
              v-if="st.Integration.Managed || st.Integration.Start !== 'Automatique différé'"
              :disabled="st.Demo || st.Integration.Busy || dirty"
              @click="emit('manage', 'delayed')"
            >
              Passer au démarrage différé
            </button>
          </div>
        </template>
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
