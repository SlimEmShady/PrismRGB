<script setup lang="ts">
import { ref, watch } from "vue";
const props = withDefaults(
  defineProps<{
    label: string;
    min?: number;
    max: number;
    unit: string;
    increment?: number;
  }>(),
  { min: 0, increment: 1 },
);
const value = defineModel<number>({ required: true });
const emit = defineEmits<{ edit: [] }>();
const draft = ref<string>();
watch(value, (n) => {
  if (Number(draft.value) !== n) draft.value = undefined;
});
function set(n: number) {
  const next = Math.min(props.max, Math.max(props.min, n));
  if (next === value.value) return next;
  value.value = next;
  emit("edit");
  return next;
}
function typeNumber(e: Event) {
  const input = e.target as HTMLInputElement;
  draft.value = input.value;
  if (input.validity.valid && input.value !== "") set(input.valueAsNumber);
}
function finish(e: Event) {
  const input = e.target as HTMLInputElement;
  input.value = String(
    Number.isFinite(input.valueAsNumber)
      ? set(Math.round(input.valueAsNumber))
      : value.value,
  );
  draft.value = undefined;
}
function slide(e: Event) {
  const input = e.target as HTMLInputElement;
  draft.value = undefined;
  input.value = String(
    set(Math.round(input.valueAsNumber / props.increment) * props.increment),
  );
}
function arrow(e: KeyboardEvent) {
  if (props.increment === 1) return;
  const direction = { ArrowRight: 1, ArrowUp: 1, ArrowDown: -1, ArrowLeft: -1 }[
    e.key
  ];
  if (!direction) return;
  e.preventDefault();
  set(value.value + direction * props.increment);
}
</script>
<template>
  <div class="slider">
    <div class="row">
      <span class="slider-name">{{ label }}</span>
      <span class="numeric">
        <input
          type="number"
          :min="min"
          :max="max"
          :value="draft ?? value"
          :aria-label="label"
          @input.stop="typeNumber"
          @change.stop
          @blur="finish"
          @keydown.enter.prevent="($event.target as HTMLInputElement).blur()"
        />
        {{ unit }}
      </span>
    </div>
    <input
      type="range"
      :aria-label="label"
      :min="min"
      :max="max"
      :value="value"
      @input.stop="slide"
      @change.stop
      @keydown="arrow"
    />
  </div>
</template>
