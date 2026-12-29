import type { Device, Mapping, State } from "./types";
export const shapes = [
  "Clavier",
  "Souris",
  "Micro",
  "Carte mère",
  "Ventilateur",
  "RAM",
  "Ruban",
  "Clavier TKL",
  "Clavier 75%",
  "Clavier 65%",
  "Clavier 60%",
  "Casque",
  "Carte graphique",
  "Ventilateur double",
  "Ventilateur triple",
  "Watercooling",
  "Tapis",
];
export function usable(d: Device) {
  return d.Global || (d.Direct && d.Count > 0);
}
export function support(d: Device) {
  if (d.G502)
    return d.Direct
      ? "G502 X PLUS · HID++ · 8 LED"
      : "Lecture seule · format de LED non reconnu";
  if (d.Global) return "Couleur fixe";
  if (!d.Direct) return "Lecture seule";
  if (!d.Count) return "Aucune LED";
  return d.Count === 1 ? "Animation · 1 LED" : d.Count + " LED · Direct";
}
export function download(name: string, data: unknown) {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(
    new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }),
  );
  a.download = "PrismRGB-" + name + ".json";
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}
export function diagnostic(s: State) {
  return {
    version: s.Version,
    simulation: s.Demo,
    online: s.Online,
    connection: s.ServerOrigin || "external",
    sessions: s.SDKStarts,
    startup: {
      acceleratedConfigured: s.BootAdaptive,
      preparation: s.BootPhase || undefined,
      firstSdkMs: s.FirstSDKMillis || undefined,
      firstBoardWriteMs: s.FirstBoardMillis || undefined,
    },
    automaticScan: s.AutoScan,
    missing: s.Missing,
    towerMode: s.Config.TowerMode,
    fps: s.Config.FPS,
    controllers:
      s.Devices?.map((d) => ({
        type: d.Kind,
        leds: d.Count,
        modes: d.Modes,
        matrix: d.Matrix,
        direct: d.Direct,
        global: d.Global,
        zones: d.Zones?.map(({ Min, Max, Count }) => ({ Min, Max, Count })),
        enabled: s.Config.Maps[d.ID]?.Enabled,
        writes: s.Boards?.[d.ID]?.Frames,
        lit: s.Boards?.[d.ID]?.NonBlack,
        checks: s.Boards?.[d.ID]?.Reads,
        initialization: s.Boards?.[d.ID]?.PrimeResult || undefined,
        directEntry: s.Boards?.[d.ID]?.Entry || undefined,
        blackFrames: s.Boards?.[d.ID]?.BlackFrames,
        matches: s.Boards?.[d.ID]?.Matched,
        differences: s.Boards?.[d.ID]?.Changed,
        unavailable: s.Boards?.[d.ID]?.Unavailable,
        lastCheck:
          s.Boards?.[d.ID]?.LastResult ||
          (d.Kind === 0 ? "pending" : undefined),
      })) || [],
  };
}
export function placement({
  Shape,
  X,
  Y,
  Width,
  Height,
  Rotation,
  Reverse,
}: Mapping) {
  return { Shape, X, Y, Width, Height, Rotation, Reverse };
}
export type Slot = {
  type: number;
  position: ReturnType<typeof placement>;
  target: string;
};
export function parseLayout(x: any): Slot[] {
  if (
    x?.format !== "PrismRGB-layout-1" ||
    !Array.isArray(x.slots) ||
    !x.slots.length ||
    x.slots.length > 256
  )
    throw Error();
  return x.slots.map(({ type, position: p }: any) => {
    if (
      !Number.isInteger(type) ||
      type < 0 ||
      type > 65535 ||
      !shapes.includes(p.Shape) ||
      typeof p.Reverse !== "boolean"
    )
      throw Error();
    for (const k of ["X", "Y", "Width", "Height", "Rotation"]) {
      if (
        !Number.isInteger(p[k]) ||
        p[k] < (k === "Width" || k === "Height" ? 1 : 0) ||
        p[k] > (k === "Rotation" ? 360 : 100)
      )
        throw Error();
    }
    return { type, position: placement(p), target: "" };
  });
}
