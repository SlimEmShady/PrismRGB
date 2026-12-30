# Developing PrismRGB

Run commands from the repository root. Use Node 24, the Go version from go.mod and NSIS 3 for Windows packaging.

- `frontend/src` contains Vue components, translations, palettes and shared types. Vite produces `frontend/dist`, embedded by `frontend/assets.go`.
- `main.go` preserves the Go executable identity used by previous installers. The Windows icon belongs beside this entry point.
- `internal/agent` coordinates profiles, the local API, discovery and Windows integration. It samples shared state once, renders outside the lock and sends a batch to each output.
- `internal/lighting` computes RGBX pixels from a compiled palette and LED geometry. The agent owns the device buffer pair and pins the last transmitted frame until the next successful write.
- `internal/openrgb` owns the SDK connection protocol and its reusable packet buffer. One session is the sole writer.
- `internal/logitech` isolates the G502 HID++ protocol and its asynchronous worker. Windows receiver access and battery probes share one lock.
- `internal/wininput` identifies input sources using Windows Raw Input headers. It never reads key values.
- `frontend/src/useAgent.ts` owns visibility-aware state requests, reconnects and serialized saves. State changes wake waiting clients. Timed refreshes cover activity and battery ages.
- `cmd/desktop` hosts WebView2. Closing it leaves the agent running.
- `installer` contains NSIS and the embedded service policy. The policy check uses mocks.

Build the interface before compiling Go. On Windows, run `build.cmd` to produce the installer under `out/`.

For development on Linux, run the following in a clean checkout.

```sh
npm --prefix frontend ci
npm --prefix frontend run build
go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
go build -o /tmp/prism-test .
SIM_EXE=/tmp/prism-test go test -race -count=1 ./...
```

For the browser walkthrough, launch a separate copy of the Linux simulation in a fresh directory, then run `CHROMIUM=/path/to/chrome node frontend/smoke.mjs`. The walkthrough changes simulated settings, restarts the simulation and exits it. Keep port 17841 free before starting.

Before a release, check a Windows upgrade with existing profiles, sign-in startup, WebView2, controller reconnects, G5, battery readings and motherboard lighting after reboot. These depend on hardware or Windows services that the Linux simulation cannot exercise.

## Pull requests and releases

Work on a branch and open a pull request against `main` for each change. Review the diff, check the test results and Windows build, then merge the pull request. Include its number in the merge commit body to keep the history easy to follow.

For a stable release, update the version, changelog and bilingual release notes in the pull request. Set the merge commit title to exactly `Release vX.Y.Z`, replacing `X.Y.Z` with the package version. GitHub Actions uses this title on `main` to publish the installer and checksum. Verify both assets on the latest release.

## Testing the 2.0 preview

The beta installer updates the current installation. Before the first preview installation, it keeps a copy of the existing settings in `%LOCALAPPDATA%\Programs\PrismRGB\config.pre-v2.json`. Reinstalling the beta leaves this copy intact. To roll back, quit PrismRGB from the tray, run the stable installer and keep your current settings. To undo edits made during testing as well, quit the agent and restore the saved copy as `config.json` before reopening it.

Use the same profile and frame rate on both builds. Check the first sign-in after a reboot, independent wake of the keyboard and mouse, the onboard G5 action, the eight mouse LEDs, USB reconnects, and a display-only power cycle. Check that Quit still ends the agent. The settings panel reports CPU as a percentage of total machine capacity and RAM as working set, excluding the desktop and OpenRGB.

Run `go test -run '^TestAnimationBudget$' -bench '^BenchmarkStudio368$' -benchmem -count=3 ./internal/agent` for the renderer. CI checks the 1.5.1 pixel sequence and rejects new allocations in the warmed scene. Compare timings on the same host. The Windows job reports an idle sample on a clean runner with the UI closed and no USB hardware. Neither benchmark measures end-to-end hardware latency.
