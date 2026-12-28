<script setup lang="ts">
import type { Language } from "./i18n";
defineProps<{ language: Language }>();
defineEmits<{ select: [language: Language] }>();
</script>
<template>
  <div
    class="flags"
    role="group"
    :aria-label="language === 'fr' ? 'Langue' : 'Language'"
  >
    <button
      v-for="code in ['fr', 'en'] as const"
      :key="code"
      type="button"
      :aria-pressed="language === code"
      :lang="code"
      :aria-label="code === 'fr' ? 'Français' : 'English'"
      :title="code === 'fr' ? 'Français' : 'English'"
      @click="$emit('select', code)"
    >
      <svg v-if="code === 'fr'" viewBox="0 0 30 20" aria-hidden="true">
        <path fill="#fff" d="M0 0h30v20H0z" />
        <path fill="#002395" d="M0 0h10v20H0z" />
        <path fill="#ed2939" d="M20 0h10v20H20z" />
      </svg>
      <svg v-else viewBox="0 0 30 20" aria-hidden="true">
        <path fill="#012169" d="M0 0h30v20H0z" />
        <path stroke="white" stroke-width="4" d="M0 0l30 20M0 20L30 0" />
        <path
          fill="#c8102e"
          d="M0 0l15 10h-3L0 2zm30 20L15 10h3l12 8zM0 20l15-10v2L3 20zm30-20L15 10V8L27 0z"
        />
        <path stroke="white" stroke-width="7" d="M15 0v20M0 10h30" />
        <path stroke="#c8102e" stroke-width="4" d="M15 0v20M0 10h30" />
      </svg>
    </button>
  </div>
</template>
<style scoped>
.flags {
  display: flex;
  gap: 2px;
}
button {
  padding: 6px;
  background: transparent;
  border-color: transparent;
}
button:hover,
button:focus-visible {
  border-color: var(--accent);
}
button svg {
  width: 27px;
  height: 18px;
  border-radius: 3px;
  overflow: hidden;
}
button[aria-pressed="false"] svg {
  filter: grayscale(1);
  opacity: 0.65;
}
@media (max-width: 1000px) {
  button {
    padding: 4px;
  }
  button svg {
    width: 24px;
    height: 16px;
  }
}
</style>
