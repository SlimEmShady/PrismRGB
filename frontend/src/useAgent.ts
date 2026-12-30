import { onMounted, onUnmounted, ref, watch, type Ref } from "vue";
import type { Config, Device, State } from "./types";
import { systemLanguage } from "./i18n";
type Session = {
  st: Ref<State | undefined>;
  cfg: Ref<Config | undefined>;
  msg: Ref<string>;
  dirty: Ref<boolean>;
  stopped: Ref<boolean>;
  tab: Ref<number>;
  fit: (d: Device, i: number) => void;
};
export function useAgent({ st, cfg, msg, dirty, stopped, tab, fit }: Session) {
  async function api(
    action: string,
    body?: unknown,
    signal?: AbortSignal,
    headers: Record<string, string> = {},
  ) {
    const r = await fetch("/api/" + action, {
      method: "POST",
      headers: { "X-Prism": "1", ...headers },
      signal,
      body: typeof body === "string" ? body : JSON.stringify(body),
    });
    if (!r.ok) throw Error((await r.text()) || "Action indisponible");
    return r;
  }
  const missedPolls = ref(0);
  let timer: ReturnType<typeof setTimeout> | undefined;
  let current: AbortController | undefined;
  function cancel() {
    clearTimeout(timer);
    current?.abort();
    current = undefined;
  }
  function refresh() {
    cancel();
    if (!document.hidden && !stopped.value) void poll(false);
  }
  async function poll(wait: boolean) {
    if (stopped.value || document.hidden) return;
    const req = new AbortController();
    current = req;
    const timeout = setTimeout(() => req.abort(), 6500);
    const headers: Record<string, string> = {};
    if (wait && st.value && st.value.Change !== undefined) {
      headers["X-Prism-After"] = String(st.value.Change);
      headers["X-Prism-Instance"] = st.value.Instance;
      if (tab.value !== 0) headers["X-Prism-Live"] = "1";
    }

    const savedBeforePoll = saveRevision;
    try {
      const next: State = await (
        await api("state", undefined, req.signal, headers)
      ).json();
      if (current !== req) return;
      if (st.value?.Instance && next.Instance !== st.value.Instance) {
        location.reload();
        return;
      }
      missedPolls.value = 0;
      st.value = next;
      if (
        !cfg.value ||
        (!dirty.value && !saving && savedBeforePoll === saveRevision)
      ) {
        cfg.value = JSON.parse(JSON.stringify(next.Config)) as Config;
        if (!cfg.value.Language) {
          cfg.value.Language = systemLanguage();
          edit();
        }
      } else
        for (const [id, map] of Object.entries(next.Config.Maps))
          cfg.value.Maps[id] ??= map;
      next.Devices?.forEach((d, i) => fit(d, i));
      if (msg.value === "Agent inaccessible") msg.value = "";
    } catch {
      if (current !== req) return;
      missedPolls.value++;
      msg.value = "Agent inaccessible";
    } finally {
      clearTimeout(timeout);
    }
    if (current === req) {
      const wait = !missedPolls.value && st.value?.Change !== undefined;
      timer = setTimeout(() => void poll(wait), wait ? 50 : 1200);
    }
  }
  let saveRevision = 0;
  // Native selects emit input before Vue commits v-model on change.
  // Rendering a dirty flag between those events restores the previous option.
  function onInput(event: Event) {
    if (!(event.target instanceof HTMLSelectElement)) edit();
  }
  function edit() {
    if (!cfg.value) return;
    dirty.value = true;
    msg.value = "";
    if (saveTimer) clearTimeout(saveTimer);
    saveTimer = setTimeout(() => void apply(), 400);
  }
  let saveTimer: ReturnType<typeof setTimeout> | undefined;
  let saving = false;
  let saveQueued = false;
  async function apply() {
    if (!cfg.value || !dirty.value) return;
    if (saveTimer) clearTimeout(saveTimer);
    saveTimer = undefined;
    if (saving) {
      saveQueued = true;
      return;
    }
    saving = true;
    let succeeded = false;
    try {
      const snapshot = JSON.stringify(cfg.value);
      await api("save", snapshot);
      saveRevision++;
      succeeded = true;
      if (JSON.stringify(cfg.value) === snapshot) {
        dirty.value = false;
        msg.value = "Enregistré";
      }
    } catch (e) {
      msg.value = String(e);
    } finally {
      saving = false;
      if (saveQueued || (succeeded && dirty.value)) {
        saveQueued = false;
        if (saveTimer) clearTimeout(saveTimer);
        saveTimer = setTimeout(() => void apply(), 150);
      }
    }
  }
  async function command(k: string, b?: unknown) {
    try {
      await api(k, b);
      if (k === "quit") {
        stopped.value = true;
        cancel();
      } else msg.value = "Demande envoyée";
    } catch (e) {
      msg.value = String(e);
    }
  }

  watch(tab, refresh);
  onMounted(() => {
    document.addEventListener("visibilitychange", refresh);
    refresh();
  });
  onUnmounted(() => {
    cancel();
    clearTimeout(saveTimer);
    document.removeEventListener("visibilitychange", refresh);
  });
  return { api, command, apply, onInput, edit, missedPolls };
}
