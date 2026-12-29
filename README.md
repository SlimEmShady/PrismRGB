# PrismRGB

PrismRGB synchronizes RGB lighting across compatible PC devices on Windows through OpenRGB. Create lighting effects, arrange devices, and save profiles. Battery-aware lighting is available for supported wireless devices.

[Download PrismRGB for Windows x64](https://github.com/SlimEmShady/PrismRGB/releases/latest). PrismRGB can install OpenRGB if needed. Your profiles and settings stay on your PC.

OpenRGB is an independent project. Device support depends on OpenRGB and the hardware.

## Test locally

Install **Go 1.24.6 or later** and **Node.js 24 with npm**. From the repository root, build the embedded interface and run the Go tests.

```sh
npm --prefix frontend ci
npm --prefix frontend run build
go test ./...
```

**Windows x64 · real devices** — Quit any running copy of PrismRGB from the system tray to free port `17841`. Start the OpenRGB SDK server on `127.0.0.1:6742`, then run these commands in PowerShell.

```powershell
go build -o ./out/local/PrismRGB-UI.exe ./cmd/desktop
go build -o ./out/local/PrismRGB.exe .
./out/local/PrismRGB.exe
```

The desktop window uses WebView2. You can also open [the local interface](http://127.0.0.1:17841/) in a browser. Local settings are saved in `out/local/config.json`. Before rebuilding, stop the agent using **Quitter** in the system tray menu.

**Linux · simulated devices** — Run `go run .` and open [the local interface](http://127.0.0.1:17841/). No OpenRGB or hardware is needed. Stop with Ctrl+C.

After editing Vue files, rerun `npm --prefix frontend run build`, then repeat the launch steps for your OS.

---

# PrismRGB en français

PrismRGB synchronise l’éclairage RGB des périphériques compatibles sous Windows avec OpenRGB. Crée des effets, organise tes appareils et enregistre des profils. L’éclairage adapté à la batterie est disponible pour les périphériques sans fil compatibles.

[Télécharger PrismRGB pour Windows x64](https://github.com/SlimEmShady/PrismRGB/releases/latest). PrismRGB peut installer OpenRGB si nécessaire. Tes profils et réglages restent sur ton PC.

OpenRGB est un projet indépendant. La compatibilité dépend d’OpenRGB et du matériel.

## Tester en local

Installe **Go 1.24.6 ou plus récent** et **Node.js 24 avec npm**. À la racine du dépôt, compile l’interface intégrée et lance les tests Go.

```sh
npm --prefix frontend ci
npm --prefix frontend run build
go test ./...
```

**Windows x64 · périphériques réels** — Quitte PrismRGB depuis l’icône près de l’horloge pour libérer le port `17841`. Démarre le serveur SDK d’OpenRGB sur `127.0.0.1:6742`, puis lance ces commandes dans PowerShell.

```powershell
go build -o ./out/local/PrismRGB-UI.exe ./cmd/desktop
go build -o ./out/local/PrismRGB.exe .
./out/local/PrismRGB.exe
```

La fenêtre Windows utilise WebView2. Tu peux aussi ouvrir [l’interface locale](http://127.0.0.1:17841/) dans un navigateur. Les réglages locaux sont enregistrés dans `out/local/config.json`. Utilise **Quitter** dans le menu de l’icône près de l’horloge pour arrêter l’agent avant de recompiler.

**Linux · périphériques simulés** — Lance `go run .` et ouvre [l’interface locale](http://127.0.0.1:17841/). Tu peux tester sans OpenRGB ni matériel RGB. Arrête l’agent avec Ctrl+C.

Après avoir modifié les fichiers Vue, relance `npm --prefix frontend run build`, puis répète les étapes de lancement de ton système.
