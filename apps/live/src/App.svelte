<script lang="ts">
  import {
    ArrowRight,
    Check,
    FolderOpen,
    Library,
    House,
    Maximize2,
    Pause,
    Play,
    Projector,
    Users,
    Orbit,
    Trophy,
    X,
    Radio,
    Wifi,
  } from "@lucide/svelte";
  import { connect, player, host, stage } from "./connection.svelte";
  import Workspace from "./Workspace.svelte";
  import demo from "./demo.json";
  const { ui, send, project, preview } = connect();
  let v = $derived(ui.view);
  let name = $state("");
  let input = $state<HTMLInputElement>();
  let confirmClose = $state(false);
  let library = $state(false);
  let current = $derived(
    v?.networks?.find((n) => v?.link?.startsWith(n.address + "/")),
  );
  $effect(() => {
    if (v?.phase !== "empty") library = false;
  });

  const phases = {
    question: "Приготовьтесь",
    answering: "Время отвечать",
    results: "Разбор",
    lobby: "Сбор участников",
    finished: "Итоги",
    empty: "",
  };
  let seconds = $derived(
    v?.clock.remainingMs == null
      ? null
      : Math.max(
          0,
          Math.ceil(
            (v.clock.remainingMs -
              (v.clock.paused ? 0 : ui.now - ui.received)) /
              1000,
          ),
        ),
  );
  async function loadFile() {
    if (!input) return;
    const file = input.files?.[0];
    if (!file) return;
    input.value = "";
    if (file.size > 2097152) {
      ui.error = "Размер файла превышает 2 МБ";
      return;
    }
    try {
      const quiz = JSON.parse(await file.text());
      await send("open", { quiz });
    } catch {
      ui.error = "Не удалось прочитать JSON. Проверьте формат файла.";
    }
  }
</script>

<div class:stage class:player class="shell">
  <header>
    <div class="brand">
      <svg width="36" height="36" viewBox="0 0 36 36" aria-hidden="true">
        <rect width="36" height="36" rx="11" fill="#ae97ff" /><path
          d="M10 25V11l16 14V11"
          fill="none"
          stroke="#141126"
          stroke-width="4"
          stroke-linecap="round"
          stroke-linejoin="round"
        /><circle cx="26" cy="11" r="3.5" fill="white" />
      </svg>Quiz Nexus
    </div>
    <div class="status">
      <i class:off={!ui.online}></i>{ui.online
        ? host
          ? "Ведущий"
          : stage
            ? "Проектор"
            : v?.name || "На связи"
        : "Подключение…"}
    </div>
    {#if stage}<button
        class="icon"
        title="На весь экран"
        onclick={() =>
          document.fullscreenElement
            ? document.exitFullscreen()
            : document.documentElement.requestFullscreen()}
      >
        <Maximize2 />
      </button>{/if}
    {#if host && v?.phase === "empty" && v.catalog}
      <button
        onclick={() => {
          library = !library;
          void send("library");
        }}
      >
        {#if library}<House /> Главная{:else}<Library /> Библиотека{/if}
      </button>
    {/if}
    {#if host && v && v.phase !== "empty"}
      <button onclick={project}><Projector /> Проектор</button>
      <button
        class="icon"
        title="Закрыть комнату"
        onclick={() => (confirmClose = true)}
      >
        <X />
      </button>
    {/if}
  </header>
  <main>
    {#if ui.error}<div role="alert">{ui.error}</div>{/if}
    {#if host && v?.warning}<div role="alert">{v.warning}</div>{/if}
    {#if confirmClose}
      <div class="panel center">
        <h2>Закрыть комнату?</h2>
        <p>
          {v?.saved
            ? "Итоги останутся в истории игр."
            : v?.phase === "lobby"
              ? "Участники отключатся, приглашение перестанет действовать."
              : "Итоги не сохранены. При закрытии комнаты они будут потеряны."}
        </p>
        <div class="row">
          <button onclick={() => (confirmClose = false)}>Отмена</button><button
            class="primary"
            disabled={!ui.online}
            onclick={() => {
              confirmClose = false;
              void send("close");
            }}
          >
            Закрыть комнату
          </button>
        </div>
      </div>
    {:else if player && !v}
      <form
        class="panel"
        onsubmit={(e) => {
          e.preventDefault();
          void send("join", { name: name.trim() });
        }}
      >
        <div class="eyebrow"><Radio /> Живая викторина</div>
        <h1>Войти в игру</h1>
        <small>
          Ведущий может сохранить имя и баллы. Имя будет видно на общем экране.
          Можно использовать псевдоним.
        </small>
        <label for="name">Ваше имя</label>
        <input
          id="name"
          placeholder="Имя или псевдоним"
          autocomplete="off"
          maxlength="20"
          required
          bind:value={name}
        />
        <button
          class="primary"
          disabled={!name.trim() || !ui.online || ui.pending}
        >
          Присоединиться <ArrowRight />
        </button>
      </form>
    {:else if !v}
      <h2>Подключение…</h2>
    {:else if v.phase === "empty"}
      {#if host}
        {#if library}<Workspace view={v} {send} online={ui.online} />{:else}
          <section class="hero">
            <div class="intro">
              <div class="eyebrow"><Radio /> Живая викторина</div>
              <h1>Соберите всех<br /><em>в одной игре.</em></h1>
              <p>
                Откройте викторину и покажите QR-код.<br />Участники смогут
                ответить с телефонов.
              </p>
              <input
                hidden
                type="file"
                accept=".json,application/json"
                bind:this={input}
                onchange={loadFile}
              />
              <button
                class="primary"
                disabled={!ui.online}
                onclick={() => input?.click()}
              >
                <FolderOpen /> Открыть JSON
              </button>
            </div>
            <svg class="orbit" viewBox="0 0 460 400" aria-hidden="true">
              <defs>
                <radialGradient id="sphere" cx=".29" cy=".18" r=".83">
                  <stop stop-color="#ffdcfa" /><stop
                    offset=".28"
                    stop-color="#c49eff"
                  /><stop offset=".66" stop-color="#7953ef" /><stop
                    offset="1"
                    stop-color="#261b56"
                  />
                </radialGradient>
                <linearGradient id="ring">
                  <stop stop-color="#9a80ff" /><stop
                    offset=".5"
                    stop-color="#f6d7ff"
                  /><stop offset="1" stop-color="#9cefe7" />
                </linearGradient>
              </defs>
              <g transform="rotate(-29 230 200)">
                {#each [0, 1, 2, 3, 4, 5] as i}<ellipse
                    cx="230"
                    cy="200"
                    rx={155 + i * 14}
                    ry={46 + i * 11}
                    fill="none"
                    stroke="#bbadff"
                    opacity=".26"
                  />{/each}
                <circle cx="230" cy="200" r="120" fill="url(#sphere)" />
                <path
                  d="M33 200a197 79 0 0 0 394 0"
                  stroke="url(#ring)"
                  stroke-width="5"
                  fill="none"
                />
                <circle cx="92" cy="256" r="13" fill="#91eed4" /><circle
                  cx="391"
                  cy="152"
                  r="9"
                  fill="#ffd38d"
                />
              </g>
              <path
                d="M360 270q0 23 22 23-22 0-22 23 0-23-22-23 22 0 22-23M95 60q0 13 13 13-13 0-13 13 0-13-13-13 13 0 13-13"
                fill="white"
              />
            </svg>
          </section>
          <button
            class="demo"
            disabled={!ui.online}
            onclick={() => send("open", { quiz: demo })}
          >
            <span class="badge"><Orbit /></span><span>
              <small>Пробная игра · 3 вопроса</small>{demo.title}
            </span><ArrowRight />
          </button>
        {/if}
      {:else}<section class="center">
          <Orbit size={56} />
          <h2>{player ? "Комната закрыта" : "Ожидаем начала игры"}</h2>
          {#if player}<p>Для новой игры отсканируйте новый QR-код.</p>{/if}
        </section>{/if}
    {:else if v.phase === "lobby"}
      {#if player}
        <section class="panel center">
          <div class="eyebrow"><Check /> Вы в игре</div>
          <h2>{v.title}</h2>
          <p>Ждём старта · Участников {v.players}</p>
        </section>
      {:else}
        <div class="eyebrow"><Radio /> Сбор участников</div>
        <h2>{v.title}</h2>
        <div class="split">
          <section class="panel center">
            {#if v.link?.startsWith("http://127.")}<p>
                {host && v.networks?.some((n) => n.kind !== "local")
                  ? "Для входа с телефона выберите сеть аудитории в списке."
                  : "Для входа с телефона подключите компьютер к общей сети и выберите её у ведущего."}
              </p>
            {:else if v.qr}<img src={v.qr} alt="QR-код комнаты" />{/if}
            <strong>
              {v.link?.startsWith("http://127.")
                ? "Эта ссылка работает только на компьютере ведущего"
                : "Подключитесь к той же сети"}
            </strong>
            <div class="link">{v.link}</div>
            {#if host && v.networks && v.networks.length > 1}
              <label class="network">
                <Wifi /> Сеть
                <select
                  value={v.link?.split("/?")[0]}
                  onchange={(e) =>
                    send("address", { address: e.currentTarget.value })}
                >
                  {#each v.networks as n}<option value={n.address}>
                      {n.label}
                    </option>{/each}
                </select>
              </label>
            {/if}
            {#if host}
              {#if v.networkChanged && current?.kind !== "local"}<p
                  class="note"
                >
                  Сеть изменилась. Покажите новый QR-код.
                </p>{/if}
              {#if current?.kind === "virtual"}<p class="note">
                  Похоже на виртуальную сеть. С телефона этот адрес может быть
                  недоступен.
                </p>{/if}
              <details class="help">
                <summary>Телефон не подключается?</summary>Проверьте, что оба
                устройства в одной сети Wi-Fi. Выберите сеть аудитории в списке.
                Если гостевая сеть изолирует устройства, попробуйте общую точку
                доступа.
              </details>
            {/if}
          </section>
          <section class="panel roster">
            <div class="eyebrow"><Users /> Участники</div>
            <div class="number">{v.connected}</div>
            {#if host}<small>На связи {v.connected} из {v.players}</small>{/if}
            {#if host}
              <div class="chips">
                {#each v.roster ?? [] as p}<span>{p.name}</span>{:else}<p>
                    Здесь появятся имена участников.
                  </p>{/each}
              </div>
              <small>
                {v.warning
                  ? "Проверьте статус сохранения."
                  : "Имена и баллы сохранятся на этом компьютере."}
              </small>
              <button class="preview" onclick={preview}>
                Войти с этого компьютера
              </button>
              <button
                class="primary"
                disabled={!v.connected || !ui.online}
                onclick={() => send("start")}
              >
                <Play /> Начать игру
              </button>
            {:else}<p>Наведите камеру телефона на QR-код и введите имя.</p>{/if}
          </section>
        </div>
      {/if}
    {:else if v.phase === "finished"}
      <section class="center">
        <Trophy size={52} color="#ffd38d" />
        <h2>Игра завершена</h2>
        <p>{v.title}</p>
        {#if player}<div class="number">{v.score}</div>
          Ваши баллы
        {:else}
          <div class="panel ranking">
            {#each v.roster ?? [] as p, i}
              <div>
                <span>{i + 1}</span><strong>{p.name}</strong><small>
                  {p.right} из {v.total} верно
                </small><b>{p.score}</b>
              </div>
            {/each}
          </div>
          {#if host}
            {#if v.saved}<p class="note">Итоги сохранены в истории игр</p>
            {:else if v.canRetry}<button onclick={() => send("retry")}>
                Повторить сохранение
              </button>{/if}
            <button
              class="primary"
              onclick={() => {
                if (v?.saved) void send("close");
                else confirmClose = true;
              }}
            >
              Новая игра <ArrowRight />
            </button>{/if}
        {/if}
      </section>
    {:else}
      <section class="game">
        <div class="row">
          <div class="eyebrow">
            {v.index + 1} / {v.total} · {v.clock.paused
              ? "Пауза"
              : phases[v.phase]}
          </div>
          <strong class="timer">
            {seconds == null ? "∞" : seconds + " с"}
          </strong>
        </div>
        <h2>{v.text}</h2>
        <div class="choices">
          {#each v.options ?? [] as opt, i}
            <button
              class:chosen={v.ownAnswer === i}
              class:right={v.correct === i}
              class:wrong={v.ownAnswer === i &&
                v.correct != null &&
                i !== v.correct}
              disabled={!player ||
                v.phase !== "answering" ||
                v.clock.paused ||
                v.ownAnswer != null ||
                !ui.online ||
                ui.pending ||
                seconds === 0}
              onclick={() => send("answer", { choice: i })}
            >
              <span class="letter">{String.fromCharCode(65 + i)}</span><span>
                {opt}
              </span>
              {#if v.correct === i || v.ownAnswer === i}<Check />{/if}
              {#if v.counts}<b>{v.counts[i]}</b>{/if}
            </button>
          {/each}
        </div>
        {#if player}
          <h3 aria-live="polite">
            {#if v.phase === "results"}{v.ownResult?.correct
                ? "Верно! +" + v.ownResult.points
                : v.ownResult
                  ? "Неверно"
                  : "Без ответа"} · Баллы {v.score}
            {:else if v.ownAnswer != null}Ответ принят
            {:else if ui.pending}Отправляем…
            {:else if v.phase === "question"}Скоро появятся варианты{/if}
          </h3>
        {:else}
          <div class="controls">
            <strong>Ответили {v.answered} из {v.players}</strong>
            {#if host && v.connected < v.players}<small>
                На связи {v.connected} из {v.players}
              </small>{/if}
            {#if host}
              <button
                disabled={!ui.online}
                onclick={() => send(v?.clock.paused ? "resume" : "pause")}
              >
                {#if v.clock.paused}<Play /> Продолжить{:else}<Pause /> Пауза{/if}
              </button>
              <button
                class="primary"
                disabled={v.clock.paused || !ui.online}
                onclick={() => send("skip")}
              >
                {v.phase === "answering"
                  ? "Завершить ответы"
                  : v.phase === "question"
                    ? "Показать варианты"
                    : v.index + 1 === v.total
                      ? "Итоги"
                      : "Дальше"}<ArrowRight />
              </button>
            {/if}
          </div>
        {/if}
      </section>
    {/if}
  </main>
</div>
