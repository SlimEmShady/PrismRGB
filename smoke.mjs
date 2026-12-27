import { chromium } from "playwright-core";
const b = await chromium.launch({
  executablePath: process.env.CHROMIUM || "/usr/bin/chromium",
  args: ["--no-sandbox"],
});
try {
  const p = await b.newPage({ viewport: { width: 1360, height: 960 } });
  p.setDefaultTimeout(5000);
  p.on("pageerror", console.error);
  await p.goto("http://127.0.0.1:17841");
  const click = (x) => (
    console.log(x),
    p.getByText(x, { exact: true }).first().click()
  );
  await p.waitForSelector("h1");
  if (
    !(await p.locator("link[rel=icon]").count()) ||
    !(await p.request.get("http://127.0.0.1:17841/favicon.svg")).ok()
  )
    throw Error("favicon");
  if (await p.getByText("Choisis les appareils à éclairer").count()) {
    await p.screenshot({ path: "../guide50.png" });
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
  await p.screenshot({ path: "../studio.png" });
  await click("Miami Ice");
  await click("Appliquer");
  await p.waitForSelector("text=Enregistré");
  await p.reload();
  await p.waitForSelector('h2:text("Miami Ice")');
  await click("GTA Sunset");
  await click("Appliquer");
  await click("Disposition");
  await p.waitForSelector(".map");
  await p.waitForTimeout(600);
  await p.screenshot({ path: "../layout.png" });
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
  await p.waitForSelector("text=v1.0.0");
  await p.locator(".keys button").filter({ hasText: "G1" }).first().click();
  await p.screenshot({ path: "../keys.png", fullPage: true });
  await click("Identifier la LED");
  await p.locator(".keypad select").selectOption("G2");
  await click("Appliquer");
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
  await p.screenshot({ path: "../battery42.png", fullPage: true });
  await p.locator("section select").last().selectOption("Clavier");
  await click("Appliquer");
  await p
    .locator("label")
    .filter({ hasText: "Lire les niveaux publiés" })
    .locator("input")
    .check();
  await click("Appliquer");
  await p.waitForSelector("text=Casque de démonstration", { timeout: 8500 });
  await click("Réglages");
  await p.getByText("Réinitialiser le mode Direct", { exact: true }).waitFor();
  const modeSelect = p.locator("#openrgb-mode");
  if ((await modeSelect.inputValue()) !== "")
    throw Error("default launch mode");
  await modeSelect.selectOption("external");
  const startup = p
    .locator("label")
    .filter({ hasText: "Démarrer à l’ouverture" })
    .locator("input");
  await startup.check();
  const freeze = p
    .locator("label")
    .filter({ hasText: "Figer l’animation" })
    .locator("input");
  const onlyTower = p
    .locator("label")
    .filter({ hasText: "Couleur fixe sur la tour uniquement" })
    .locator("input");
  await onlyTower.check();
  await p
    .locator("label")
    .filter({ hasText: "Mode fixe" })
    .locator("select")
    .selectOption({ label: "Fixe matériel via OpenRGB" });
  await freeze.check();
  if (await onlyTower.isChecked()) throw Error("conflicting board options");
  await p
    .locator("label")
    .filter({ hasText: "Pilotage Z890" })
    .locator("select")
    .selectOption("sync");
  await p.waitForSelector("text=ARGB_V2_1 · 240 LED");
  await click("Rechercher les autres logiciels RGB");
  await p.waitForSelector("text=Simulation · aucun processus Windows");
  await click("Appliquer");
  await p.waitForSelector("text=Commande vérifiée");
  await click("Vérifier et réparer l’entrée");
  await p.waitForSelector("text=Enregistré");
  await click("Tester le bleu fixe");
  await p.getByText(/Arrêter le bleu/).click();
  await p.getByText("Tester le bleu fixe", { exact: true }).waitFor();
  await click("Laisser la carte à OpenRGB");
  await p.waitForSelector("text=Pilotage désactivé dans Studio.");
  await click("Reprendre le pilotage");
  await p.getByText("Laisser la carte à OpenRGB", { exact: true }).waitFor();
  const report = JSON.stringify(await exported("Rapport anonyme"));
  if (/G915|G502|QuadCast|ID|Palette|Source|Name|At"/.test(report))
    throw Error("private data");
  await p.screenshot({ path: "../compat50.png" });
  await p.waitForSelector("text=Agent Windows");
  await p.waitForSelector("text=Diagnostic G915");
  await p.screenshot({ path: "../diagnostic.png", fullPage: true });
  // A second browser session receives a simulated PC with no Logitech hardware.
  const friend = await b.newPage({ viewport: { width: 1360, height: 960 } });
  friend.setDefaultTimeout(5000);
  await friend.route("**/api/state", async (route) => {
    const response = await route.fetch(),
      data = await response.json();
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
    await route.fulfill({ response, json: data });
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
  await friend.close();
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
  await click("Redémarrer l’agent");
  await p.waitForTimeout(3000);
  await p.waitForSelector("text=v1.0.0");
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
  await click("Réglages");
  await p.waitForSelector("text=Commande vérifiée");
  if ((await modeSelect.inputValue()) !== "external")
    throw Error("lost launch mode");
  if (!(await freeze.isChecked()) || !(await startup.isChecked()))
    throw Error("lost settings");
  await startup.uncheck();
  await click("Appliquer");
  await p.waitForSelector("text=Démarrage désactivé.");
  if (newInstance === oldInstance) throw Error("restart");
  await p.evaluate(() =>
    fetch("/api/quit", { method: "POST", headers: { "X-Prism": "1" } }),
  );
  console.log("OK");
} finally {
  await b.close();
}
