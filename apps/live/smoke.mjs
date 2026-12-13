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
    p.on("pageerror", (e) => {
      console.log(e.message);
      errors.push(e.message);
    });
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
  await wait(host, "Открыть JSON");
  const shot = async (file) => {
    if (process.env.PREVIEW)
      await host.screenshot({
        path: "../../bin/" + file + ".png",
        fullPage: true,
        animations: "disabled",
      });
  };
  await shot("creative");
  await host.locator("input[type=file]").setInputFiles({
    name: "demo.json",
    mimeType: "application/json",
    buffer: Buffer.from(
      JSON.stringify({
        title: "Импорт",
        questions: [{ question: "Q", options: ["a", "b"], correct: 0 }],
      }),
    ),
  });
  await wait(stage, "Импорт");
  await click(host, "Закрыть комнату");
  await host
    .locator("main")
    .getByText("Закрыть комнату", { exact: true })
    .click();
  await wait(host, "Открыть JSON");

  await click(host, "Создать викторину");
  await host.getByLabel("Название викторины").fill("Математика");
  await click(host, "Быстрый ввод");
  await host.locator("textarea").fill("Чему равно $2^2$?\n+ 4\n- 5");
  await wait(host, "Черновик сохранён");
  await host.reload();
  await host
    .locator("aside")
    .getByText(/Черновики/)
    .click();
  await click(host, "Продолжить");
  await click(host, /Добавить вопросы/);
  await host.locator(".katex").first().waitFor();
  await host.getByTitle("Дублировать").click();
  await click(host, "Отменить");
  await click(host, "Повторить");
  await click(host, "Удалить вопрос");
  await wait(host, "Черновик сохранён");
  await shot("editor");
  await click(host, "Просмотр");
  await host.locator(".display .katex").first().waitFor();
  await shot("phone");
  await host.locator(".variants button").first().click();
  await wait(host, "Попробовать ещё");
  await click(host, "Проектор");
  await shot("projector");
  await click(host, "Правила");
  await host.getByLabel("Чтение вопроса").fill("0");
  await host.getByLabel("Бонус за скорость").uncheck();
  await host.getByLabel("Время ответа, с").fill("2");
  await click(host, "Просмотр");
  await click(host, "Репетиция");
  await wait(host, "Виртуальная аудитория");
  await click(host, "Начать игру");
  await wait(host, "Ответили 6 из 6");
  await click(host, "Итоги");
  await click(host, "К обзору");
  await host
    .locator("aside")
    .getByText(/Черновики/)
    .click();
  await click(host, "Продолжить");
  await click(host, "Правила");
  await host.getByLabel("Время ответа, с").fill("60");
  await click(host, "Провести");
  await wait(stage, "Математика");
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
  await a.locator(".katex").first().waitFor();
  await stage.locator(".katex").first().waitFor();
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
  await click(next, "Библиотека");
  await next.getByRole("searchbox").fill("Математика");
  await click(next, "Редактировать");
  await next.getByLabel("Название викторины").fill("Материал 2");
  await click(next, "Банк");
  await next.getByLabel("Источник").selectOption({ index: 1 });
  await next.locator(".pick").first().click();
  await click(next, "В библиотеку");
  await wait(next, "Материал 2");
  await next.getByRole("searchbox").fill("Математика");
  await click(next, "Запустить");
  await wait(next, "Математика");
  assert.notEqual(await next.locator(".link").innerText(), link);
  assert.deepEqual(errors, []);
  console.log(
    "Studio / draft / rehearsal / two players / results / restart / bank / replay OK",
  );
} finally {
  await browser?.close();
  await stop();
  rmSync(home, { recursive: true });
}
