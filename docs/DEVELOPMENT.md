# Developing PrismRGB

Run commands from the repository root. Use Node 24, the Go version from go.mod and NSIS 3 for Windows packaging.

- `frontend/src` contains Vue components, translations, palettes and shared types. Vite produces `frontend/dist`, embedded by `frontend/assets.go`.
- `main.go` preserves the Go executable identity used by previous installers. The Windows icon belongs beside this entry point.
- `internal/agent` owns the local API, profiles, rendering, OpenRGB, HID++ and Windows integration. Go tests live alongside their implementations.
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
