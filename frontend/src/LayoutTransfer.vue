<script setup lang="ts">
import { ref, toRefs } from "vue";
import { Download, Upload, Layers3 } from "lucide-vue-next";
import { download, placement, parseLayout, type Slot } from "./sharing";
import type { Config, Device } from "./types";
const props = defineProps<{ c: Config; devices: Device[] }>();
const { devices, c } = toRefs(props);
const emit = defineEmits<{ edit: []; message: [text: string] }>();
const slots = ref<Slot[]>([]);
function exportLayout() {
  download("disposition", {
    format: "PrismRGB-layout-1",
    slots: devices.value.map((d) => ({
      type: d.Kind,
      position: placement(c.value.Maps[d.ID]),
    })),
  });
}
async function loadLayout(e: Event) {
  const el = e.target as HTMLInputElement;
  const file = el.files?.[0];
  if (!file) return;
  el.value = "";
  try {
    if (file.size > 262144) throw Error();
    const list = parseLayout(JSON.parse(await file.text()));
    for (const item of list) {
      const matches = devices.value.filter((d) => d.Kind === item.type);
      if (
        matches.length === 1 &&
        list.filter((v) => v.type === item.type).length === 1
      )
        item.target = matches[0].ID;
    }
    slots.value = list;
  } catch {
    slots.value = [];
    emit("message", "Disposition invalide");
  }
}
function transfer() {
  const ids = slots.value.filter((x) => x.target).map((x) => x.target);
  if (
    !ids.length ||
    new Set(ids).size !== ids.length ||
    ids.some((id) => !devices.value.some((d) => d.ID === id))
  ) {
    emit("message", "Choisis au moins un appareil, une seule fois chacun.");
    return;
  }
  for (const item of slots.value)
    if (item.target) Object.assign(c.value.Maps[item.target], item.position);
  slots.value = [];
  emit("edit");
}
</script>
<template>
  <section>
    <div class="row">
      <h3><Layers3 />Partager la disposition</h3>
      <div class="actions">
        <button @click="exportLayout"><Download />Exporter le plan</button>
        <button @click="($refs.plan as HTMLInputElement).click()">
          <Upload />Importer un plan
        </button>
        <input
          hidden
          ref="plan"
          type="file"
          accept=".json"
          @input.stop
          @change.stop="loadLayout"
        />
      </div>
    </div>
    <template v-if="slots.length">
      <p>
        Associe chaque forme à un seul appareil. Les cases ignorées conservent
        leurs réglages. Vérifie le résultat avant d’appliquer.
      </p>
      <label v-for="(slot, i) in slots"
        >{{ i + 1 }} · {{ slot.position.Shape }} ({{ slot.position.X }},
        {{ slot.position.Y }})
        <select v-model="slot.target" @input.stop @change.stop>
          <option value="">Ignorer</option>
          <option v-for="d in devices" :value="d.ID">{{ d.Name }}</option>
        </select></label
      >
      <div class="actions">
        <button @click="slots = []">Annuler l’import</button
        ><button @click="transfer" class="primary">
          Prévisualiser le plan
        </button>
      </div>
    </template>
  </section>
</template>
