import type { Device } from "./types";
export function clock(ms: number) {
  return new Date(ms).toLocaleTimeString("fr-FR", {
    hour: "2-digit",
    minute: "2-digit",
  });
}
export function category(d: Device) {
  const name = d.Name.toUpperCase().replaceAll(" ", "");
  return name.includes("G915")
    ? "Clavier"
    : name.includes("G502X")
      ? "Souris"
      : "";
}
