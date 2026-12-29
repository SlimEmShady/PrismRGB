<script setup lang="ts">
import { computed } from "vue";
import type { Mapping } from "./types";
const props = defineProps<{
  mapping: Mapping;
  status: string;
  busy: boolean;
  active: number;
}>();
const emit = defineEmits<{ identify: [address: number]; edit: [] }>();
const addresses = [1, 2, 3, 4, 5, 6, 7, 8];
const order = computed(() =>
  props.mapping.MouseOrder?.[0] ? props.mapping.MouseOrder : addresses,
);
function move(event: Event) {
  const slot = Number((event.target as HTMLSelectElement).value);
  const next = [...order.value];
  const from = next.indexOf(props.active);
  if (from < 0 || from === slot) return;
  [next[slot], next[from]] = [next[from], next[slot]];
  props.mapping.MouseOrder = next;
  emit("edit");
}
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
  <details class="advanced">
    <summary>Vérifier les 8 LED</summary>
    <p>
      Molette vers le haut, clique sur une position de gauche à droite. Une
      seule LED doit s’allumer en turquoise pendant 8 secondes.
    </p>
    <div class="strip-test">
      <button
        v-for="(id, slot) in order"
        :key="slot"
        type="button"
        :disabled="busy || !mapping.Enabled"
        :aria-pressed="active === id"
        @click="emit('identify', id)"
      >
        {{ slot + 1 }}
      </button>
    </div>
    <template v-if="active">
      <label
        >Position réellement allumée
        <select :value="order.indexOf(active)" @input.stop @change.stop="move">
          <option v-for="n in addresses" :key="n" :value="n - 1">
            {{ n }}
          </option>
        </select>
      </label>
      <p>
        Si la position est différente, sélectionne la bonne pour échanger les
        deux LED.
      </p>
      <button @click="emit('identify', 0)">Arrêter le test</button>
    </template>
    <button
      v-if="order.some((id, i) => id !== i + 1)"
      @click="
        mapping.MouseOrder = [...addresses];
        emit('edit');
      "
    >
      Réinitialiser l’ordre
    </button>
  </details>
</template>
<style scoped>
.strip-test {
  display: grid;
  grid-template-columns: repeat(8, minmax(0, 1fr));
  gap: 4px;
  margin: 12px 0;
}
.strip-test button {
  padding: 8px 0;
}
.strip-test button[aria-pressed="true"] {
  background: #64ebda;
  color: #111320;
}
select {
  max-width: 65%;
}
</style>
