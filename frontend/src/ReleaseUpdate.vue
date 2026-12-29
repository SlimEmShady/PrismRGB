<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { ArrowRight, Download, X } from "lucide-vue-next";
import type { State } from "./types";
import type { Language } from "./i18n";

const props = defineProps<{
  st: State;
  dirty: boolean;
  language: Language;
  settings: boolean;
  api: (action: string, body?: unknown) => Promise<Response>;
}>();
type Preview = {
  Version: string;
  ReviewID: string;
  Partial: boolean;
  Notes: { Version: string; Body: string }[];
};
const dialog = ref<HTMLDialogElement>();
const preview = ref<Preview>();
const dismissed = ref("");
const loading = ref(false);
const sending = ref(false);
const failed = ref(false);
const fr = computed(() => props.language === "fr");
const disabled = computed(
  () => props.dirty || props.st.ReleaseBusy || sending.value,
);
let request = 0;

// Render GitHub text as text only. Older releases without language headings
// keep their original wording instead of guessing the language of each line.
function lines(body: string) {
  const all = body.split(/\r?\n/);
  const local: string[] = [];
  let section = "";
  for (const line of all) {
    const heading = /^#{1,4}\s+(English|Français)\s*$/i.exec(line);
    if (heading) section = heading[1].toLowerCase().slice(0, 2);
    else if (section === props.language) local.push(line);
  }
  return (local.some((line) => line.trim()) ? local : all)
    .map((line) => line.trim())
    .filter((line) => line && !/^#+\s+PrismRGB\s+v?\d/i.test(line))
    .map((line) => line.replace(/^(?:[-*+]\s+|#{1,6}\s+)/, ""));
}

async function open() {
  const Version = props.st.ReleaseVersion;
  if (!Version || disabled.value || loading.value) return;
  const id = ++request;
  preview.value = undefined;
  failed.value = false;
  loading.value = true;
  if (!dialog.value?.open) dialog.value?.showModal();
  try {
    const data: Preview = await (
      await props.api("release-notes", { Version })
    ).json();
    if (data.Version !== Version || !data.ReviewID || !data.Notes?.length)
      throw Error();
    if (id === request) preview.value = data;
  } catch {
    if (id === request) failed.value = true;
  } finally {
    if (id === request) loading.value = false;
  }
}
function reset() {
  ++request;
  loading.value = false;
  preview.value = undefined;
}
watch(
  () => props.st.ReleaseVersion,
  () => {
    dismissed.value = "";
    dialog.value?.close();
  },
);
async function install() {
  if (!preview.value || disabled.value || failed.value) return;
  const { Version, ReviewID } = preview.value;
  if (Version !== props.st.ReleaseVersion) return;
  sending.value = true;
  try {
    await props.api("install-release", { Version, ReviewID });
    dialog.value?.close();
  } catch {
    failed.value = true;
  } finally {
    sending.value = false;
  }
}
defineExpose({ open });
</script>

<template>
  <div
    v-if="!settings && st.ReleaseVersion && dismissed !== st.ReleaseVersion"
    class="update-bar row"
  >
    <strong role="status">{{ st.ReleaseStatus }}</strong>
    <div class="actions">
      <button class="primary" :disabled="disabled" @click="open">
        <Download /> Installer la mise à jour
      </button>
      <button
        class="plain"
        :aria-label="fr ? 'Plus tard' : 'Later'"
        @click="dismissed = st.ReleaseVersion"
      >
        <X />
      </button>
    </div>
  </div>
  <dialog
    ref="dialog"
    translate="no"
    aria-labelledby="release-heading"
    @close="reset"
    @cancel="sending && $event.preventDefault()"
  >
    <div class="row title">
      <div>
        <h2 id="release-heading">
          {{ fr ? "Notes de version" : "Release notes" }}
        </h2>
        <div class="actions versions">
          PrismRGB {{ st.Version }} <ArrowRight />
          <strong>{{ st.ReleaseVersion }}</strong>
        </div>
      </div>
      <button
        class="plain"
        autofocus
        :disabled="sending"
        :aria-label="fr ? 'Fermer' : 'Close'"
        @click="dialog?.close()"
      >
        <X />
      </button>
    </div>
    <div class="history" tabindex="0" :aria-busy="loading">
      <p v-if="loading" role="status">
        {{ fr ? "Chargement des notes…" : "Loading release notes…" }}
      </p>
      <p v-else-if="failed" role="alert">
        {{
          fr
            ? "Mise à jour indisponible. Réessaie ou vérifie à nouveau les mises à jour."
            : "Update unavailable. Retry or check for updates again."
        }}
      </p>
      <template v-else-if="preview">
        <p v-if="preview.Partial" class="warning" role="status">
          {{
            fr
              ? "Historique incomplet. Certaines versions intermédiaires peuvent manquer."
              : "Incomplete history. Some intermediate releases may be missing."
          }}
          <button :disabled="sending" @click="open">
            {{ fr ? "Réessayer" : "Retry" }}
          </button>
        </p>
        <article v-for="(note, index) in preview.Notes" :key="note.Version">
          <h3>
            v{{ note.Version }}
            <span v-if="index === 0">{{
              fr ? "Dernière version" : "Latest release"
            }}</span>
          </h3>
          <ul v-if="lines(note.Body).length">
            <li v-for="(line, n) in lines(note.Body)" :key="n">{{ line }}</li>
          </ul>
          <p v-else>
            {{
              fr
                ? "Aucune note publiée pour cette version."
                : "No release notes were published for this version."
            }}
          </p>
        </article>
      </template>
    </div>
    <footer>
      <p>
        {{
          fr
            ? "L’éclairage s’interrompra brièvement pendant l’installation."
            : "Lighting will pause briefly during installation."
        }}
      </p>
      <div class="actions">
        <button :disabled="sending" @click="dialog?.close()">
          {{ fr ? "Annuler" : "Cancel" }}
        </button>
        <button
          v-if="failed"
          class="primary"
          :disabled="disabled"
          @click="open"
        >
          {{ fr ? "Réessayer" : "Retry" }}
        </button>
        <button
          v-else
          class="primary"
          :disabled="disabled || !preview"
          @click="install"
        >
          <Download />{{
            fr ? "Confirmer l’installation" : "Confirm installation"
          }}
        </button>
      </div>
    </footer>
  </dialog>
</template>

<style scoped>
.update-bar {
  background: #211b33;
  border: 1px solid #48396d;
  border-radius: 14px;
  padding: 12px 16px;
  margin-bottom: 18px;
  flex-wrap: wrap;
}
.update-bar strong {
  font-weight: 500;
  color: #e0d6ff;
}
dialog {
  width: min(560px, 94vw);
  max-height: 86vh;
  background: #161720;
  color: #f4f3fc;
  border: 1px solid #3b394b;
  border-radius: 18px;
  box-shadow: 0 20px 80px #0009;
  padding: 0;
}
dialog[open] {
  display: flex;
  flex-direction: column;
}
dialog::backdrop {
  background: #05060bc9;
}
.title,
footer {
  padding: 22px 26px;
  flex: none;
}
.title {
  border-bottom: 1px solid var(--border);
}
.title h2 {
  margin: 0;
  font-size: 23px;
  letter-spacing: -0.6px;
}
.versions {
  color: #b4b4c9;
  font-size: 14px;
  margin-top: 8px;
}
.versions strong,
li::marker {
  color: #bc9eff;
}
.history {
  overflow: auto;
  padding: 0 26px;
  min-height: 84px;
  overflow-wrap: anywhere;
  line-height: 1.55;
  scrollbar-color: #4c4561 transparent;
}
article {
  padding: 20px 0;
}
article + article,
footer {
  border-top: 1px solid var(--border);
}
article h3 {
  margin: 0;
  font-size: 16px;
}
article span {
  color: #cab3ff;
  font-size: 12px;
  background: #302447;
  padding: 3px 9px;
  border-radius: 20px;
  font-weight: 500;
}
ul {
  padding-left: 19px;
  margin: 10px 0 0;
  color: #d4d4e4;
}
li + li {
  margin-top: 7px;
}
.warning {
  color: #ffd497;
}
.warning button {
  margin-top: 8px;
}
footer p {
  margin: 0 0 16px;
}
footer .actions {
  justify-content: flex-end;
  flex-wrap: wrap;
}
</style>
