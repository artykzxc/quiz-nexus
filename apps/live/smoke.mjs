import { chromium } from "playwright-core";
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";

import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
const home = mkdtempSync(join(tmpdir(), "quiz-live-"));
function start() {
  return spawn("../../bin/server", [], {
    stdio: ["ignore", "pipe", "inherit"],
    env: { ...process.env, QUIZ_NEXUS_HOME: home },
  });
}
let server = start();
async function stop() {
  if (server.exitCode == null && !server.signalCode) {
    const done = once(server, "exit");
    server.kill();
    await done;
  }
}
async function hostURL() {
  const [line] = await once(server.stdout, "data");
  const url = line.toString().match(/http:\/\/127\.0\.0\.1:\d+\/host#\w+/)?.[0];
  assert(url, "Missing host URL");
  return url;
}
let browser;
try {
  const url = await hostURL();
  browser = await chromium.launch({
    executablePath: process.env.CHROMIUM || "/usr/bin/chromium",
  });
  const errors = [];
  async function page(url, width = 1200) {
    const p = await browser.newPage({ viewport: { width, height: 820 } });
    p.setDefaultTimeout(6000);
    p.on("pageerror", (e) => errors.push(e.message));
    await p.goto(url);
    return p;
  }
  const click = (p, name) => p.getByRole("button", { name }).click();
  const wait = (p, text) =>
    p.getByText(text, { exact: true }).first().waitFor();
  const host = await page(url);
  const stage = await page(new URL("/stage", url).href);
  await wait(host, "Открыть JSON");
  await click(host, /Космическая разминка/);
  await wait(stage, "Космическая разминка");
  await click(host, "Закрыть комнату");
  await host
    .locator("main")
    .getByText("Закрыть комнату", { exact: true })
    .click();
  const quiz = {
    title: "Тест",
    settings: {
      question_time: 0,
      answer_time: 60,
      progress_mode: "hybrid",
      speed_bonus: false,
    },
    questions: [{ question: "2 + 2", options: ["4", "5"], correct: 0 }],
  };
  await host.locator("input[type=file]").setInputFiles({
    name: "test.json",
    mimeType: "application/json",
    buffer: Buffer.from(JSON.stringify(quiz)),
  });
  await wait(stage, "Тест");
  const link = await stage.locator(".link").innerText();
  const a = await page(link, 360),
    b = await page(link, 390);
  for (const [p, name] of [
    [a, "Алма"],
    [b, "Азат"],
  ]) {
    await p.locator("input").fill(name);
    await click(p, "Присоединиться");
    await wait(p, "Вы в игре");
  }
  await wait(host, "На связи 2 из 2");
  await b.goto("about:blank");
  await wait(host, "На связи 1 из 2");
  await b.goto(link);
  await wait(b, "Вы в игре");
  await wait(host, "На связи 2 из 2");
  await click(host, "Начать игру");
  await click(host, "Пауза");
  await a.getByText(/Пауза/).waitFor();
  assert(await a.locator(".choices button").first().isDisabled());
  await click(host, "Продолжить");
  await a.locator(".choices button").first().click();
  await wait(a, "Ответ принят");
  await a.reload();
  await wait(a, "Ответ принят");
  await b.locator(".choices button").last().click();
  await wait(host, "Ответили 2 из 2");
  await click(host, "Завершить ответы");
  await wait(a, "Верно! +1000 · Баллы 1000");
  await wait(b, "Неверно · Баллы 0");
  await click(host, "Итоги");
  for (const p of [host, stage, a, b]) {
    await wait(p, "Игра завершена");
    assert(
      await p.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    );
  }
  await wait(stage, "Алма");
  await wait(a, "1000");
  await wait(host, "Итоги сохранены в истории игр");
  await Promise.all([host, stage, a, b].map((p) => p.close()));
  await stop();
  server = start();
  const next = await page(await hostURL());
  await click(next, "Библиотека");
  await click(next, /История/);
  await click(next, "Отчёт");
  await wait(next, "Алма");
  await wait(next, "Верно 1 из 2");
  await click(next, "К списку игр");
  await click(next, /Викторины/);
  await next.getByRole("searchbox").fill("Тест");
  await click(next, "Запустить");
  await wait(next, "Тест");
  assert.notEqual(await next.locator(".link").innerText(), link);
  assert.deepEqual(errors, []);
  console.log(
    "Host / Stage / two players / reload / results / restart / history / replay OK",
  );
} finally {
  await browser?.close();
  await stop();
  rmSync(home, { recursive: true });
}
