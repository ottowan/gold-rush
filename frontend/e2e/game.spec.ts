import { test, expect, type Page } from "@playwright/test";
const btn = (p: Page, name: string) =>
  p.getByRole("button", { name, exact: true });
async function open(p: Page, name: string) {
  await p.goto("/");
  await btn(p, "EN").click();
  await p.getByPlaceholder("Miner").fill(name);
}
for (const n of [2, 5])
  test(n + " independent miners", async ({ browser }, info) => {
    const players: Page[] = [];
    for (let i = 0; i < n; i++) {
      const p = await browser.newPage({
        viewport: i
          ? { width: 390, height: 844 }
          : { width: 1440, height: 900 },
      });
      players.push(p);
      await open(p, "Miner" + i);
      if (!i) {
        await p.screenshot({ path: info.outputPath("home.png") });
        await p.getByText(/Create room/).click();
      } else {
        await p
          .getByPlaceholder("Room code")
          .fill(
            (await players[0].locator(".code").innerText())
              .trim()
              .toLowerCase(),
          );
        await btn(p, "Join room").click();
      }
      await expect(p.locator(".seat")).toHaveCount(i + 1);
    }
    const host = players[0];
    await host.locator("select").selectOption("90");
    await expect(players[1].locator("select")).toHaveValue("90");
    for (const p of players) {
      await btn(p, "Ready").click();
      await expect(btn(p, "Unready")).toBeVisible();
    }
    await btn(host, "Start").click();
    for (const [i, p] of players.entries()) {
      await expect(p.locator(".tile")).toHaveCount(n === 5 ? 126 : 72);
      expect(
        await p.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      ).toBe(true);
      await p.screenshot({
        path: info.outputPath("game" + i + ".png"),
        fullPage: true,
      });
    }
    const actor =
      players[
        Number(
          (await host.locator(".active span").innerText()).match(
            /Miner(\d)/,
          )?.[1],
        )
      ];
    const before = await actor.locator(".open").count();
    await actor.locator(".legal").first().click();
    for (const p of players)
      await expect(p.locator(".open,.cave")).toHaveCount(before + 1);
    await actor.reload();
    await expect(actor.locator(".bar strong")).toHaveText("3 AP");
    await actor.getByText(/Survey ·/).click();
    await actor.locator(".legal").first().click();
    await expect(actor.locator(".bar strong")).toHaveText("2 AP");
    await expect(actor.locator(".open em").first()).not.toHaveText("◆?");
    await expect(
      players
        .find((x) => x !== actor)!
        .locator(".open em")
        .first(),
    ).toHaveText("◆?");
    for (let i = 0; i < 8 * n; i++) {
      const round = Math.floor(i / n);
      const who = players[(players.indexOf(actor) + round + (i % n)) % n];
      await expect(who.locator(".bar b").first()).toHaveText(
        "Round " + (round + 1) + "/8",
      );
      await who.locator(".end button").click();
    }
    for (const p of players) await expect(p.locator("article")).toHaveCount(n);
    for (const p of players) {
      await btn(p, "Rematch").click();
      await expect(btn(p, "Ready")).toBeVisible();
    }
    for (const p of players) await p.close();
  });
test("solo and AI finish", async ({ page }) => {
  await open(page, "Gold");
  for (const name of ["Solo Sandbox", "Play vs AI"]) {
    await btn(page, name).click();
    for (let i = 1; i <= 8; i++) {
      await expect(page.locator(".bar b").first()).toHaveText(
        "Round " + i + "/8",
        { timeout: 12000 },
      );
      await page.locator(".end button").click({ timeout: 15000 });
    }
    await expect(page.locator("article")).toHaveCount(
      name === "Solo Sandbox" ? 1 : 2,
      { timeout: 12000 },
    );
    await btn(page, "Back home").click();
  }
});
test("wrong credential has no view", async ({ page }) => {
  await open(page, "Gold");
  await btn(page, "Solo Sandbox").click();
  await expect(page.locator(".bar")).toBeVisible();
  expect(
    await page.evaluate(
      () =>
        new Promise((resolve) => {
          const ws = new WebSocket(
            location.origin.replace("http", "ws") + "/ws",
          );
          ws.onopen = () =>
            ws.send(
              JSON.stringify({
                Code: JSON.parse(sessionStorage.miner).Code,
                Token: "wrong",
              }),
            );
          ws.onmessage = (e) => resolve(JSON.parse(e.data));
        }),
    ),
  ).toEqual({ Error: "session" });
});
