export type Profile = {
  Builtin?: boolean;
  Favorite?: boolean;
  Name: string;
  Effect: string;
  Palette: string[];
  Speed: number;
  Angle: number;
  Light: number;
  Sat: number;
  App: string;
};
export type Mapping = {
  Wireless: boolean;
  Eco: boolean;
  Meter: string;
  NoEco: boolean;
  Raw: boolean;
  MouseAnimate?: boolean;
  MouseOrder: number[];
  Keys: string[];
  KeyLayout: number;
  Enabled: boolean;
  Reverse: boolean;
  X: number;
  Y: number;
  Height: number;
  Floor: number;
  Strict: boolean;
  Shape: string;
  Width: number;
  Rotation: number;
  Light: number;
  Dim: number;
  Level: number;
  Off: number;
  Fade: number;
  Source: string;
};
export type Device = {
  G502?: boolean;
  LocalHID?: boolean;
  Global: boolean;
  Matrix: boolean;
  Modes: number;
  Extras:
    | {
        Name: string;
        Role: string;
        Code: number;
        Zone: number;
        LED: number;
        Index: number;
      }[]
    | null;
  ID: string;
  Name: string;
  Shape: string;
  Kind: number;
  Count: number;
  NativeFixed: boolean;
  Direct: boolean;
  Split: boolean;
  Zones: { Name: string; Count: number; Min: number; Max: number }[] | null;
};
export type Config = {
  Language?: "en" | "fr";
  NoUpdates: boolean;
  OpenRGBMode: string;
  BoardRevision: number;
  BoardFixed: boolean;
  DirectFixed: boolean;
  TowerMode: string;
  TowerHold: boolean;
  Guided: boolean;
  WindowsPower: boolean;
  NoBattery: boolean;
  HideLevels: boolean;
  On: boolean;
  Lock: boolean;
  Startup: boolean;
  FPS: number;
  Profiles: Profile[];
  Index: number;
  Maps: Record<string, Mapping>;
};
export type State = {
  Change: number;
  Usage?: { CPU: number; WorkingSet: number };
  ReleaseStatus: string;
  ReleaseBusy: boolean;
  ReleaseVersion: string;
  Integration: {
    Service: boolean;
    Managed: boolean;
    Adaptive: boolean;
    IT5711: boolean;
    Guarded: boolean;
    Installed: boolean;
    Busy: boolean;
    Start: string;
    Result: string;
    Version: string;
  };

  Missing: string;
  AutoScan: boolean;
  WaitingSDK: boolean;
  ServerOrigin: string;
  RGBApps: string;
  Boards: Record<
    string,
    {
      Native: boolean;
      Reads: number;
      Entry: string;
      PrimeResult: string;
      PrimeUntil: number;
      BlackFrames: number;
      Matched: number;
      Changed: number;
      Unavailable: number;
      LastResult: string;
      Verification: string;
      At: number;
      Frames: number;
      NonBlack: number;
      First: string;
      Split: boolean;
    }
  > | null;
  MouseStatus: string;
  MouseSearch: string;
  MouseSearching: boolean;
  StartInfo: string;
  StartOK: boolean;
  LastLogin: number;
  SDKStarts: number;
  FirstSDKMillis: number;
  FirstBoardMillis: number;
  BootAdaptive: boolean;
  BootPhase: string;
    IT5711: boolean;
    Guarded: boolean;
  WindowsBusy: boolean;
  WindowsError: string;
  WindowsLevels: Record<
    string,
    { Name: string; Percent: number; At: number }
  > | null;
  Reading: boolean;
  ReadError: string;
  ReadLog: string;
  ReadBlock: string;
  ReadStarted: number;
  LastManual: number;
  Attempts: Record<string, number>;
  KeyboardAt: number;
  Scanning: boolean;
  ScanResult: string;
  MonitoringReady: boolean;
  LastScan: number;
  Found: number;
  Batteries: Record<
    string,
    { At: number; Percent: number; Name: string; Charging: boolean }
  >;
  Version: string;
  Instance: string;
  Anchors: Record<string, [number, number]>;
  DefaultEffect: Pick<Profile, "Effect" | "Speed" | "Light" | "Sat" | "Angle">;
  Config: Config;
  Ages: Record<string, number>;
  Phase: number;
  Until: number;
  ProbeID: string;
  ProbeZone: number;
  ProbeLED: number;
  Locked: boolean;
  Demo: boolean;
  Ready: boolean;
  Online: boolean;
  Status: string;
  Notice: string;
  Inputs: Record<string, { Name: string; At: number }>;
  Devices: Device[] | null;
  Now: number;
  Active: number;
};
