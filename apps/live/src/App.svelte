<script lang="ts">
  import {
    ArrowRight,
    Check,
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
  import Atmosphere from "./Atmosphere.svelte";
  import Internet from "./Internet.svelte";
  import "./arena.css";
  import Formula from "./Formula.svelte";
  const creative = host ? import("./Creative.svelte") : undefined;
  const { ui, send, project, preview } = connect();
  let v = $derived(ui.view);
  let arena = $derived(v && v.phase !== "empty");
  const remote = player && location.protocol === "https:";
  let remaining = $derived(
    v?.clock.remainingMs == null
      ? null
      : Math.max(
          0,
          v.clock.remainingMs - (v.clock.paused ? 0 : ui.now - ui.received),
        ),
  );
  let progress = $derived(
    remaining == null || v?.clock.remainingMs == null
      ? null
      : remaining / Math.max(1, v.clock.remainingMs + v.clock.elapsedMs),
  );
  let name = $state("");

  let confirmClose = $state(false);

  let current = $derived(
    v?.networks?.find((n) => v?.link?.startsWith(n.address + "/")),
  );
  const phases = {
    question: "Приготовьтесь",
    answering: "Время отвечать",
    results: "Разбор",
    lobby: "Сбор участников",
    finished: "Итоги",
    empty: "",
  };
  let seconds = $derived(
    remaining === null ? null : Math.ceil(remaining / 1000),
  );
</script>

<div
  class:desk={host && v?.phase === "empty"}
  data-theme={arena ? v?.atmosphere.theme : undefined}
  class:still={arena && !v?.atmosphere.motion}
  class:stage
  class:player
  class="shell"
>
  {#if arena}<div aria-hidden="true" class="scenery"><div></div></div>{/if}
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
    {#if !player && v && arena}<Atmosphere view={v} {send} />{/if}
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
    {#if v?.rehearsal}<div class="eyebrow"><Orbit />Репетиция</div>{/if}
    {#if ui.error}<div role="alert">{ui.error}</div>{/if}
    {#if host && v?.warning}<div role="alert">{v.warning}</div>{/if}
    {#if host && v?.phase !== "lobby" && v?.internet?.state === "error"}<div
        role="alert"
      >
        {v.internet.message}. Локальная игра продолжается.
      </div>{/if}
    {#if confirmClose}
      <div class="panel center">
        <h2>Закрыть комнату?</h2>
        <p>
          {v?.rehearsal
            ? "Черновик останется в Studio. Итоги репетиции не сохраняются."
            : v?.saved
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
          {#if remote}Интернет-вход экспериментальный. Данные проходят через
            Cloudflare.{/if}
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
        {#await creative then module}
          {#if module}<module.default view={v} {send} online={ui.online} />{/if}
        {/await}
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
        <div class="split" class:dual={v.internet?.state === "online"}>
          <section class="panel center">
            {#if v.rehearsal}<h3>Виртуальная аудитория</h3>
              <p>
                Участники выбирают ответы автоматически. Вход по ссылке
                отключён.
              </p>{:else}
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
                  устройства в одной сети Wi-Fi. Выберите сеть аудитории в
                  списке. Если гостевая сеть изолирует устройства, попробуйте
                  общую точку доступа.
                </details>
              {/if}
            {/if}
          </section>
          {#if v.internet?.state === "online"}
            <section class="panel center remote">
              <img src={v.internet.qr} alt="QR-код через интернет" />
              <strong>Мобильный интернет</strong>
              <div class="link">{v.internet.link}</div>
            </section>
          {/if}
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
              {#if !v.rehearsal}
                <Internet view={v} {send} />
                <small>
                  {v.warning
                    ? "Проверьте статус сохранения."
                    : "Имена и баллы сохранятся на этом компьютере."}
                </small>
                <button class="preview" onclick={preview}>
                  Войти с этого компьютера
                </button>{/if}
              <button
                class="primary"
                disabled={!v.connected || !ui.online}
                onclick={() => send("start")}
              >
                <Play /> Начать игру
              </button>
            {:else if !v.rehearsal}<p>
                Наведите камеру телефона на QR-код и введите имя.
              </p>{/if}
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
          {#if stage && v.roster?.length}
            <div class="podium" aria-label="Призовые места">
              {#each v.roster.slice(0, 3) as row, i}
                <div class="place" style:--order={i}>
                  <strong>{row.name}</strong><span>{row.score}</span><small>
                    Верно {row.right} из {v.total}
                  </small>
                  <div>{i + 1}</div>
                </div>
              {/each}
            </div>
          {/if}
          {#if !stage || (v.roster?.length ?? 0) > 3}
            <div class="panel ranking">
              {#each v.roster?.slice(stage ? 3 : 0) ?? [] as p, i}
                <div>
                  <span>{i + (stage ? 4 : 1)}</span><strong>
                    {p.name}
                  </strong><small>
                    {p.right} из {v.total} верно
                  </small><b>{p.score}</b>
                </div>
              {/each}
            </div>
          {/if}
          {#if host}
            {#if v.rehearsal}<p class="note">
                Репетиция завершена. Черновик сохранён.
              </p>
            {:else if v.saved}<p class="note">Итоги сохранены в истории игр</p>
            {:else if v.canRetry}<button onclick={() => send("retry")}>
                Повторить сохранение
              </button>{/if}
            <button
              class="primary"
              onclick={() => {
                if (v?.saved || v?.rehearsal) void send("close");
                else confirmClose = true;
              }}
            >
              {v.rehearsal ? "К обзору" : "Новая игра"}
              <ArrowRight />
            </button>{/if}
        {/if}
      </section>
    {:else}
      {#key v.index + "-" + v.phase}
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
          {#if progress !== null}<div
              class="timebar"
              class:urgent={seconds != null && seconds <= 3}
            >
              <div style:transform={"scaleX(" + progress + ")"}></div>
            </div>{/if}
          <h2><Formula text={v.text ?? ""} /></h2>
          <div class="choices">
            {#each v.options ?? [] as opt, i}
              <button
                style:--sequence={i}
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
                  <Formula text={opt} />
                </span>
                {#if v.correct === i || (v.ownAnswer === i && v.correct == null)}<Check
                  />{:else if v.ownAnswer === i}<X />{/if}
                {#if v.counts}
                  <span
                    class="countbar"
                    aria-hidden="true"
                    style:width={(100 * (v.counts[i] ?? 0)) /
                      Math.max(1, v.players) +
                      "%"}
                  ></span>
                  <b>{v.counts[i]}</b>
                {/if}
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
        </section>{/key}
    {/if}
  </main>
</div>
