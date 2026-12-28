<script setup lang="ts">
import type { Mapping } from "./types";
defineProps<{ mapping: Mapping; status: string }>();
</script>
<template>
  <label
    >Activer l’animation de la souris
    <input
      type="checkbox"
      v-model="mapping.MouseAnimate"
      :disabled="!mapping.Enabled"
    />
  </label>
  <p v-if="mapping.Enabled" role="status">
    {{ status || "En attente du pilotage HID++…" }}
  </p>
  <p>
    PrismRGB pilote directement les huit LED sans changer le profil embarqué.
    Décoche l’animation pour figer le dégradé. Désactive le pilotage RGB pour
    rendre les LED à la souris.
  </p>
</template>
