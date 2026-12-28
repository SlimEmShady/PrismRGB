import type { ObjectDirective } from "vue";
import { translateText, type Language } from "./i18n";
type LocalText = { source: string; current: string };
const localText = new WeakMap<Node, LocalText>();
const localAttributes = new WeakMap<Element, Map<string, LocalText>>();
const localObservers = new WeakMap<HTMLElement, MutationObserver>();
const localLanguages = new WeakMap<HTMLElement, Language>();
function translateNode(node: Node, lang: Language) {
  const current = node.nodeValue || "";
  let state = localText.get(node);
  if (!state || current !== state.current) {
    state = { source: current, current };
    localText.set(node, state);
  }
  const match = /^(\s*)([\s\S]*?)(\s*)$/.exec(state.source)!;
  const next = match[1] + translateText(match[2], lang) + match[3];
  if (next !== current) node.nodeValue = next;
  state.current = next;
}
function translateAttribute(el: Element, name: string, lang: Language) {
  const current = el.getAttribute(name);
  if (current === null) return;
  let states = localAttributes.get(el);
  if (!states) localAttributes.set(el, (states = new Map()));
  let state = states.get(name);
  if (!state || current !== state.current) {
    state = { source: current, current };
    states.set(name, state);
  }
  const next = translateText(state.source, lang);
  if (next !== current) el.setAttribute(name, next);
  state.current = next;
}
function translateTree(root: Node, lang: Language) {
  const visit = (node: Node) => {
    if (node.nodeType === Node.TEXT_NODE) translateNode(node, lang);
    if (node instanceof Element) {
      if (node.matches("[translate=no],svg")) return;
      for (const attr of ["title", "placeholder", "aria-label"])
        translateAttribute(node, attr, lang);
      node.childNodes.forEach(visit);
    }
  };
  visit(root);
}
export const vLocalize: ObjectDirective<HTMLElement, Language> = {
  mounted(el, binding) {
    localLanguages.set(el, binding.value);
    translateTree(el, binding.value);
    const observer = new MutationObserver((records) => {
      const lang = localLanguages.get(el) || "en";
      for (const record of records) {
        if (
          record.target.parentElement?.closest("[translate=no]") ||
          (record.target instanceof Element &&
            record.target.hasAttribute("translate"))
        )
          continue;
        if (
          record.type === "characterData" &&
          record.target.nodeType === Node.TEXT_NODE
        )
          translateNode(record.target, lang);
        record.addedNodes.forEach((added) => translateTree(added, lang));
        if (record.type === "attributes" && record.attributeName)
          translateAttribute(
            record.target as Element,
            record.attributeName,
            lang,
          );
      }
    });
    observer.observe(el, {
      subtree: true,
      childList: true,
      characterData: true,
      attributes: true,
      attributeFilter: ["title", "placeholder", "aria-label"],
    });
    localObservers.set(el, observer);
  },
  updated(el, binding) {
    if (binding.value === binding.oldValue) return;
    localLanguages.set(el, binding.value);
    translateTree(el, binding.value);
  },
  beforeUnmount(el) {
    localObservers.get(el)?.disconnect();
    localObservers.delete(el);
    localLanguages.delete(el);
  },
};
