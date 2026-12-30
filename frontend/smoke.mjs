import { chromium } from "playwright-core";
const b = await chromium.launch({
  executablePath: process.env.CHROMIUM || "/usr/bin/chromium",
  args: ["--no-sandbox"],
});
try {
  const p = await b.newPage({
    locale: "fr-FR",
    viewport: { width: 1360, height: 960 },
  });
  p.setDefaultTimeout(5000);
  const errors = [];
  let restarting = false;
  p.on("pageerror", (error) => errors.push(error.message));
  p.on("console", (message) => {
    if (message.type() !== "error") return;
    // The local API intentionally stops listening between agent instances.
    // Only the background state poll may be refused during that handover.
    const url = message.location().url;
    if (
      restarting &&
      url === "http://127.0.0.1:17841/api/state" &&
      message.text() === "Failed to load resource: net::ERR_CONNECTION_REFUSED"
    ) {
      console.log("State poll during restart, waiting for the new instance");
      return;
    }
    errors.push(message.text() + " " + url);
  });
  await p.goto("http://127.0.0.1:17841");
  const click = (x) => (
    console.log(x),
    p.getByText(x, { exact: true }).first().click()
  );
  await p.waitForSelector("h1");
  const stateAtStart = await p.request.post(
    "http://127.0.0.1:17841/api/state",
    { headers: { "X-Prism": "1" } },
  );
  if (!(await stateAtStart.json()).Demo) throw Error("Simulation required");
  // A transient API outage must not restart the engine or leave active
  // controls on a disconnected window. Resume without a manual refresh.
  const interrupted = await b.newPage({ locale: "fr-FR" });
  interrupted.setDefaultTimeout(8000);
  let offline = false;
  await interrupted.route("**/api/state", (route) =>
    offline ? route.fulfill({ status: 503, body: "" }) : route.continue(),
  );
  await interrupted.goto("http://127.0.0.1:17841");
  await interrupted.waitForSelector("h1");
  offline = true;
  await interrupted.waitForSelector(".agent-offline");
  if (!(await interrupted.locator("main").evaluate((el) => el.inert)))
    throw Error("Disconnected controls still enabled");
  offline = false;
  await interrupted.waitForSelector(".agent-offline", { state: "hidden" });
  await interrupted.waitForSelector("main:not([inert])");
  await interrupted.close();
  console.log("OK - temporary agent outage");
  await p.getByRole("button", { name: "English", exact: true }).click();
  await p.waitForSelector("text=Saved");
  await p.reload();
  await p.waitForSelector("text=Lighting studio");
  await p.getByRole("button", { name: "Français", exact: true }).click();
  await p.waitForSelector("text=Enregistré");
  if (
    !(await p.locator("link[rel=icon]").count()) ||
    !(await p.request.get("http://127.0.0.1:17841/favicon.svg")).ok()
  )
    throw Error("favicon");
  if (await p.getByText("Choisis les appareils à éclairer").count()) {
    if (process.env.SCREENSHOTS) await p.screenshot({ path: "../guide50.png" });
    await click("Continuer");
    await click("Continuer");
    await click("Enregistrer et ouvrir le studio");
    await p.waitForSelector("text=Enregistré");
  }
  async function exported(label) {
    const pending = p.waitForEvent("download");
    await click(label);
    const result = await pending;
    return JSON.parse(
      await (
        await import("node:fs/promises")
      ).readFile(await result.path(), "utf8"),
    );
  }
  const effect = await exported("Exporter");
  if ("App" in effect || !effect.Palette) throw Error("profile privacy");
  if (process.env.SCREENSHOTS) await p.screenshot({ path: "../studio.png" });
  if ((await p.locator(".tiles button").count()) !== 15)
    throw Error("preset count");
  await click("Neon Tokyo");
  await p.waitForSelector("text=Enregistré");
  await click("Miami Ice");
  await p.waitForSelector("text=Enregistré");
  await p.reload();
  await p.waitForSelector('h2:text("Miami Ice")');
  await click("GTA Sunset");
  await p.waitForSelector("text=Enregistré");
  await click("Disposition");
  await p.waitForSelector(".map");
  // Exercise the visibility transition even on headless runners where
  // minimizing the actual host window is unavailable.
  const canvas = p.locator(".map canvas").first();
  await canvas.scrollIntoViewIfNeeded();
  await p.evaluate(() => {
    const proto = CanvasRenderingContext2D.prototype;
    const fill = proto.fillRect;
    window.paintCount = 0;
    proto.fillRect = function (...args) {
      window.paintCount++;
      return fill.apply(this, args);
    };
  });
  await p.waitForFunction(() => window.paintCount > 1);
  const count = await p.evaluate(() => {
    Object.defineProperty(document,"hidden",{value:true,configurable:true});
    document.dispatchEvent(new Event("visibilitychange"));
    return window.paintCount;
  });
  await p.waitForTimeout(300);
  if ((await p.evaluate(() => window.paintCount)) !== count)
    throw Error("Hidden layout kept painting");
  await p.evaluate(() => {
    delete document.hidden;
    document.dispatchEvent(new Event("visibilitychange"));
  });
  await p.waitForFunction((previous) => window.paintCount > previous, count);
  console.log("OK - hidden preview paused and resumed");
  const device = p.locator('select:has(option[value="mouse"])').last();
  const original = await device.inputValue();
  await device.selectOption("mouse");
  await p
    .getByText("Pilotage RGB", { exact: true })
    .last()
    .locator("input")
    .check();
  await p
    .getByText("Activer l’animation de la souris")
    .locator("input")
    .check();
  await p.waitForSelector("text=Enregistré");
  const state = await p.request.post("http://127.0.0.1:17841/api/state", {
    headers: { "X-Prism": "1" },
  });
  if (!(await state.json()).Config.Maps.mouse.MouseAnimate)
    throw Error("animation setting");
  await device.selectOption(original);
  await p.waitForTimeout(600);
  if (process.env.SCREENSHOTS) await p.screenshot({ path: "../layout.png" });
  const layout = await exported("Exporter le plan");
  if (
    !layout.slots.length ||
    JSON.stringify(layout).includes("G915") ||
    "Source" in layout.slots[0].position
  )
    throw Error("layout privacy");
  layout.slots[0].position.Shape = "Casque";
  const upload = async (data) =>
    p
      .locator("input[type=file]")
      .last()
      .setInputFiles({
        name: "plan.json",
        mimeType: "application/json",
        buffer: Buffer.from(JSON.stringify(data)),
      });
  await upload({
    format: "PrismRGB-layout-1",
    slots: [{ type: 6, position: { Shape: "x" } }],
  });
  await p.waitForSelector("text=Disposition invalide");
  await upload(layout);
  await click("Prévisualiser le plan");
  await p.locator("article").first().click();
  if (
    !(await p
      .locator("select")
      .evaluateAll((nodes) => nodes.some((n) => n.value === "Casque")))
  )
    throw Error("layout not applied");
  await p.locator("article").nth(2).click();
  await p.locator("article.chosen b").waitFor();
  await p.waitForSelector(".brand .version");
  await p.locator(".keys button").filter({ hasText: "G1" }).first().click();
  if (process.env.SCREENSHOTS)
    await p.screenshot({ path: "../keys.png", fullPage: true });
  await click("Identifier la LED");
  await p.locator(".keypad select").selectOption("G2");
  await p.waitForSelector("text=Enregistré");
  await p.waitForTimeout(1400);
  if ((await p.locator(".keys .active").textContent()) !== "G2")
    throw Error("mapping");
  await p.locator(".keypad select").selectOption("G1");
  const grip = await p.locator("article.chosen b").boundingBox();
  const old = await p.locator("article.chosen").boundingBox();
  await p.mouse.move(grip.x + 7, grip.y + 7);
  await p.mouse.down();
  await p.mouse.move(grip.x + 20, grip.y + 15);
  await p.mouse.up();
  const updated = await p.locator("article.chosen").boundingBox();
  if (updated.width <= old.width || updated.height <= old.height)
    throw Error("resize");
  await p.locator("article").last().click();
  await p.getByText("Tester la zone", { exact: true }).first().click();
  await p.getByText(/Arrêter le test/).click();
  await p.locator("article").nth(2).click();
  await click("Énergie");
  await p.waitForSelector("text=Batteries LIGHTSPEED");
  await click("Relever maintenant");
  await p.waitForSelector("text=Simulation sans récepteur USB");
  await p.waitForSelector("text=Dernière tentative à");
  if (process.env.SCREENSHOTS)
    await p.screenshot({ path: "../battery42.png", fullPage: true });
  await p.locator("section select").last().selectOption("Clavier");
  await p.waitForSelector("text=Enregistré");
  await p
    .locator("label")
    .filter({ hasText: "Lire les niveaux publiés" })
    .locator("input")
    .check();
  await p.waitForSelector("text=Enregistré");
  await p.waitForSelector("text=Casque de démonstration", { timeout: 8500 });
  await click("Réglages");
  // selectOption dispatches input and change together, hiding Vue render races.
  const fps = p.locator('select:has(option[value="60"])').last();
  await fps.press("End");
  await p.waitForSelector("text=Enregistré");
  await p.reload();
  await click("Réglages");
  if ((await fps.inputValue()) !== "60") throw Error("native select reverted");
  await fps.press("Home");
  await p.waitForSelector("text=Enregistré");
  const saved = await p.request.post("http://127.0.0.1:17841/api/state", {
    headers: { "X-Prism": "1" },
  });
  if ((await saved.json()).Config.FPS !== 5) throw Error("FPS not persisted");
  if (await p.getByText("Tester le bleu fixe").count())
    throw Error("legacy tools");
  await click("Connexion et mises à jour");
  const modeSelect = p.locator("#openrgb-mode");
  if ((await modeSelect.inputValue()) !== "")
    throw Error("default launch mode");
  await modeSelect.selectOption("external");
  const startup = p
    .locator("label")
    .filter({ hasText: "Démarrer à l’ouverture" })
    .locator("input");
  await startup.check();
  const towerEffect = p.locator("#tower-effect");
  await towerEffect.selectOption("fixed");
  await towerEffect.selectOption("hold");
  await p.waitForSelector("text=Enregistré");
  await p.waitForSelector("text=Commande vérifiée");
  await click("Diagnostic des périphériques");
  const report = JSON.stringify(await exported("Rapport anonyme"));
  if (/G915|G502|QuadCast|ID|Palette|Source|Name|At"/.test(report))
    throw Error("private data");
  if (process.env.SCREENSHOTS) await p.screenshot({ path: "../compat50.png" });
  await p.waitForSelector("text=Agent Windows");
  await p.waitForSelector("text=Diagnostic G915");
  if (process.env.SCREENSHOTS)
    await p.screenshot({ path: "../diagnostic.png", fullPage: true });
  // These synthetic inventories are isolated from the real agent's change
  // counter. Otherwise the mocked response can outlive its browser context.
  const snapshot = await (await p.request.post("http://127.0.0.1:17841/api/state", {
    headers: { "X-Prism": "1" },
  })).json();
  delete snapshot.Change;
  // A second browser session receives a simulated PC with no Logitech hardware.
  const friend = await b.newPage({
    locale: "fr-FR",
    viewport: { width: 1360, height: 960 },
  });
  friend.setDefaultTimeout(5000);
  await friend.route("**/api/state", async (route) => {
    const data = structuredClone(snapshot);
    data.Online = true;
    data.Config.Guided = true;
    data.Config.WindowsPower = false;
    const base = data.Config.Maps.mic;
    data.Config.Maps = {};
    data.Devices = ["Clavier 65%", "Casque", "Carte graphique", "Tapis"].map(
      (shape, i) => {
        const ID = "test" + i;
        data.Config.Maps[ID] = {
          ...base,
          KeyLayout: 0,
          Shape: shape,
          Enabled: i < 3,
        };
        return {
          ID,
          Name: ["Clavier USB", "Casque sans fil", "GPU", "Tapis de bureau"][i],
          Kind: [5, 8, 2, 7][i],
          Shape: shape,
          Direct: i < 2,
          Global: i === 2,
          Count: 12,
          Modes: 1,
        };
      },
    );
    await route.fulfill({ json: data });
  });
  await friend.goto("http://127.0.0.1:17841");
  await friend.getByText("Couleur fixe", { exact: true }).waitFor();
  await friend.getByText("Lecture seule", { exact: true }).waitFor();
  if (await friend.getByText(/G915/).count()) throw Error("false G915 alert");
  await friend.getByText("Énergie", { exact: true }).click();
  if (await friend.getByText("Batteries LIGHTSPEED").count())
    throw Error("unexpected Logitech");
  await friend
    .locator("label")
    .filter({ hasText: "Mode Éco" })
    .locator("input")
    .check();
  await friend.getByText(/Les LED utilisent/).waitFor();
  await friend.getByText("Disposition", { exact: true }).click();
  if ((await friend.locator("article svg").count()) < 4) throw Error("shapes");
  await friend.unrouteAll({ behavior: "wait" });
  await friend.close();
  const hid = await b.newPage();
  hid.setDefaultTimeout(6000);
  let detected = false;
  await hid.route("**/api/state", async (route) => {
    const data = structuredClone(snapshot);
    data.Online = true;
    data.Demo = false;
    data.Config.Guided = true;
    if (!detected) data.Devices = data.Devices.filter((d) => d.ID !== "mouse");
    else {
      data.Devices.find((d) => d.ID === "mouse").LocalHID = true;
      data.MouseSearch = "G502 X PLUS détectée directement via HID++.";
    }
    await route.fulfill({ json: data });
  });
  await hid.route("**/api/mouse-search", async (route) => {
    detected = true;
    await route.fulfill({ status: 202, body: "" });
  });
  await hid.goto("http://127.0.0.1:17841");
  await hid.getByText("Réglages", { exact: true }).click();
  await hid.getByText("Diagnostic des périphériques", { exact: true }).click();
  await hid.getByText("Rechercher la G502 via HID++").click();
  await hid.getByText("G502 X PLUS détectée directement via HID++.").waitFor();
  await hid.getByText("Disposition", { exact: true }).click();
  await hid
    .locator('select:has(option[value="mouse"])')
    .last()
    .selectOption("mouse");
  await hid.getByText(/détection directe ·/).waitFor();
  await hid.unrouteAll({ behavior: "wait" });
  await hid.close();
  // Mock Windows integration and update endpoints. No system commands run.
  for (const language of ["fr", "en"]) {
    const view = await b.newPage();
    view.setDefaultTimeout(5000);
    view.on("pageerror", (e) => errors.push(e.message));
    const french = language === "fr";
    let installs = 0;
    const serviceActions = [];
    await view.route("**/api/integration", (route) => {
      serviceActions.push(route.request().postDataJSON().Action);
      return route.fulfill({ status: 202, body: "" });
    });
    await view.route("**/api/state", async (route) => {
      const data = structuredClone(snapshot);
      data.Demo = false;
      data.Config.Language = language;
      const guarded = serviceActions.at(-1) === "guarded";
      const adaptive = guarded || serviceActions.at(-1) === "adaptive" || (french && !serviceActions.length);
      if (!french) data.Devices.forEach((d) => d.Split = false);
      data.BootPhase = guarded ? "ready" : "";
      data.FirstBoardMillis = 35100;
      data.FirstSDKMillis = 32700;
      data.Integration = {
        Service: true, Installed: true, Managed: adaptive, Adaptive: adaptive,
        IT5711: french, Guarded: guarded,
        Start: guarded ? "Démarrage en deux temps" : adaptive ? "Après stabilisation USB" : "Automatique différé",
      };
      data.ReleaseVersion = "2.2.0";
      data.ReleaseStatus = "PrismRGB v2.2.0 disponible.";
      await route.fulfill({ json: data });
    });
    await view.route("**/api/release-notes", async (route) => {
      await route.fulfill({
        json: {
          Version: "2.2.0",
          ReviewID: "test",
          Partial: !french,
          Notes: [
            {
              Version: "2.2.0",
              Body: "### English\n- Keyboard wake\n### Français\n- Réveil du clavier",
            },
            { Version: "2.1.1", Body: "- <img src=x>" },
            { Version: "2.1.0", Body: "" },
          ],
        },
      });
    });
    await view.route("**/api/install-release", async (route) => {
      const body = route.request().postDataJSON();
      if (body.Version !== "2.2.0" || body.ReviewID !== "test")
        errors.push("wrong release");
      installs++;
      await route.fulfill({ status: 202, body: "" });
    });
    await view.goto("http://127.0.0.1:17841");
    const install = view.getByRole("button", {
      name: french ? "Installer la mise à jour" : "Install update",
      exact: true,
    });
    await install.click();
    const modal = view.getByRole("dialog");
    await modal
      .getByText(french ? "Réveil du clavier" : "Keyboard wake", {
        exact: true,
      })
      .waitFor();
    if (
      (await modal.locator("article").count()) !== 3 ||
      (await modal.locator("img").count()) ||
      installs
    )
      throw Error("release preview");
    if (!french) await modal.getByText(/Incomplete history/).waitFor();
    if (process.env.SCREENSHOTS && french)
      await view.screenshot({ path: "/tmp/preview135.png" });
    await view.keyboard.press("Escape");
    await modal.waitFor({ state: "hidden" });
    if (installs) throw Error("installed on cancel");
    await view
      .getByText(french ? "Réglages" : "Settings", { exact: true })
      .first()
      .click();
    await view.getByText(french ? "Connexion et mises à jour" : "Connection and updates", { exact: true }).click();
    await view.getByText(/32\.7 s/).waitFor();
    const accelerate = view.getByRole("button", {
      name: french ? "Activer le démarrage en deux temps" : "Enable accelerated startup",
    });
    await accelerate.click();
    await view.getByText(french ? "Démarrage en deux temps" : "After USB stabilization", {exact: true}).waitFor();
    await view.getByRole("button", {
      name: french ? "Passer au démarrage différé" : "Switch to delayed startup",
    }).click();
    await accelerate.waitFor();
    if (serviceActions.join(",") !== (french ? "guarded,delayed" : "adaptive,delayed"))
      throw Error("unexpected OpenRGB startup action");
    const repo = view.getByRole("link", {
      name: french ? "PrismRGB sur GitHub" : "PrismRGB on GitHub",
      exact: true,
    });
    const destination = "https://github.com/SlimEmShady/PrismRGB";
    if ((await repo.getAttribute("href")) !== destination)
      throw Error("wrong project URL");
    if (french) {
      // Emulate the fixed WebView2 binding, without starting a browser.
      let calls = 0;
      await view.exposeFunction("openPrismRepository", () => calls++);
      await repo.click();
      if (calls !== 1) throw Error("missing desktop link action");
    } else {
      await view.context().route(destination, (route) =>
        route.fulfill({ contentType: "text/html", body: "Repository" }),
      );
      const [popup] = await Promise.all([view.waitForEvent("popup"), repo.click()]);
      await popup.waitForURL(destination);
      if (await popup.evaluate(() => window.opener !== null))
        throw Error("external page has access to PrismRGB");
      await popup.close();
    }
    await install.click();
    await modal
      .getByRole("button", {
        name: french ? "Confirmer l’installation" : "Confirm installation",
      })
      .click();
    await modal.waitFor({ state: "hidden" });
    if (installs !== 1) throw Error("installation count");
    await view.unrouteAll({ behavior: "wait" });
    await view.close();
  }
  const oldInstance = await p.evaluate(
    async () =>
      (
        await (
          await fetch("/api/state", {
            method: "POST",
            headers: { "X-Prism": "1" },
          })
        ).json()
      ).Instance,
  );
  restarting = true;
  await Promise.all([
    p.waitForEvent("framenavigated", {
      predicate: (frame) => frame === p.mainFrame(),
      timeout: 12000,
    }),
    click("Redémarrer l’agent"),
  ]);
  restarting = false;
  await p.waitForSelector(".brand .version");
  const newInstance = await p.evaluate(
    async () =>
      (
        await (
          await fetch("/api/state", {
            method: "POST",
            headers: { "X-Prism": "1" },
          })
        ).json()
      ).Instance,
  );
  if (!newInstance || newInstance === oldInstance) throw Error("restart");
  await click("Réglages");
  await p.waitForSelector("text=Commande vérifiée");
  await click("Connexion et mises à jour");
  if ((await modeSelect.inputValue()) !== "external")
    throw Error("lost launch mode");
  if (
    (await towerEffect.inputValue()) !== "hold" ||
    !(await startup.isChecked())
  )
    throw Error("lost settings");
  await startup.uncheck();
  await p.waitForSelector("text=Enregistré");
  await p.waitForSelector("text=Démarrage désactivé.");
  await p.evaluate(() =>
    fetch("/api/quit", { method: "POST", headers: { "X-Prism": "1" } }),
  );
  if (errors.length) throw Error(errors.join("\n"));
  console.log("OK");
} finally {
  await b.close();
}
