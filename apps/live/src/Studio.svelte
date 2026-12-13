<script lang="ts">
  import { onDestroy, onMount, untrack } from "svelte";
  import {
    ArrowLeft,
    ArrowUp,
    ArrowDown,
    Check,
    CheckCircle2,
    Circle,
    Copy,
    Eye,
    FilePenLine,
    Library,
    Play,
    Plus,
    Redo2,
    Save,
    Settings2,
    Trash2,
    Undo2,
    WandSparkles,
    X,
  } from "@lucide/svelte";
  import {
    blank,
    parse,
    problem,
    settingsProblem,
    type Question,
    type DocumentData,
    type Draft,
  } from "./studio";
  import { edit, protectClose, type Entry } from "./connection.svelte";
  import Preview from "./Preview.svelte";
  import Formula from "./Formula.svelte";
  let {
    initial,
    sources,
    finish,
  }: {
    initial: DocumentData;
    sources: Entry[];
    finish: (action: "back" | "publish" | "launch", id?: string) => void;
  } = $props();
  const seed = untrack(() => initial);
  let doc = $state<Draft>(seed.body);
  let quiz = $derived(doc.quiz);
  let s = $derived(quiz.settings);
  let index = $state(0);
  let q = $derived(quiz.questions[index]!);
  let mode = $state(
    seed.body.composer != null && (!seed.id || seed.body.composer)
      ? "quick"
      : "edit",
  );
  let busy = $state(false),
    notice = $state(""),
    error = $state("");
  let id = seed.id,
    version = seed.version;
  let stored = $state(seed.id ? JSON.stringify(seed.body) : "");
  let current = $derived(JSON.stringify(doc));
  let pending = $state(false);
  let timer: number;
  let queue = Promise.resolve();
  let history = $state([JSON.stringify(seed.body)]),
    cursor = $state(0);
  let lastInput = 0;
  let ready = $derived(quiz.questions.filter((v) => !problem(v)).length);
  let bank = $state<Question[]>([]),
    search = $state(""),
    source = $state("");
  const modes = [
    { id: "edit", label: "Редактор", icon: FilePenLine },
    { id: "quick", label: "Быстрый ввод", icon: WandSparkles },
    { id: "bank", label: "Банк", icon: Library },
    { id: "settings", label: "Правила", icon: Settings2 },
    { id: "preview", label: "Просмотр", icon: Eye },
  ];
  function store() {
    const task = queue.then(async () => {
      const snapshot = current;
      if (snapshot === stored) return;
      pending = true;
      try {
        const saved = await edit("save", id, version, JSON.parse(snapshot));
        id = saved.id;
        version = saved.version;
        stored = snapshot;
        error = "";
      } finally {
        pending = false;
      }
    });
    queue = task.catch((e) => {
      error = "Не сохранено. " + String(e);
    });
    return task;
  }
  $effect(() => {
    const snapshot = current;
    untrack(() => {
      if (history[cursor] !== snapshot) {
        history.splice(cursor + 1);
        const time = Date.now();
        if (cursor > 0 && time - lastInput < 450) history[cursor] = snapshot;
        else {
          history.push(snapshot);
          if (history.length > 40) history.shift();
          cursor = history.length - 1;
        }
        lastInput = time;
      }
      clearTimeout(timer);
      if (snapshot !== stored || pending)
        timer = window.setTimeout(() => {
          void store();
        }, 450);
    });
  });
  onMount(() =>
    protectClose(async () => {
      if (busy) return false;
      busy = true;
      clearTimeout(timer);
      try {
        await store();
        return true;
      } catch {
        busy = false;
        return false;
      }
    }),
  );
  onDestroy(() => clearTimeout(timer));
  function rewind(delta: number) {
    cursor += delta;
    doc = JSON.parse(history[cursor]!);
    index = Math.min(index, doc.quiz.questions.length - 1);
    lastInput = 0;
    notice = "";
  }
  function action(e: KeyboardEvent) {
    if (busy || !(e.ctrlKey || e.metaKey)) return;
    if (e.key.toLowerCase() === "s") {
      e.preventDefault();
      void store();
    }
    if (e.key.toLowerCase() === "z") {
      e.preventDefault();
      if (e.shiftKey ? cursor < history.length - 1 : cursor > 0)
        rewind(e.shiftKey ? 1 : -1);
    }
  }
  function insert(questions: Question[]) {
    const replace =
      quiz.questions.length === 1 &&
      !q.question &&
      !q.options.some(Boolean) &&
      q.correct == null;
    if (quiz.questions.length + questions.length - Number(replace) > 500) {
      notice = "Можно добавить до 500 вопросов";
      return false;
    }
    lastInput = 0;
    const at = replace ? 0 : quiz.questions.length;
    quiz.questions.splice(at, Number(replace), ...questions);
    index = at;
    mode = "edit";
    notice = "";
    return true;
  }
  function move(delta: number) {
    lastInput = 0;
    const entry = quiz.questions.splice(index, 1)[0]!;
    index += delta;
    quiz.questions.splice(index, 0, entry);
  }
  function removeOption(i: number) {
    lastInput = 0;
    q.options.splice(i, 1);
    if (q.correct !== null && q.correct >= i)
      q.correct = q.correct === i ? null : q.correct - 1;
  }
  let parsed = $derived.by(() => {
    try {
      return { items: parse(doc.composer ?? ""), error: "" };
    } catch (e) {
      return { items: [], error: (e as Error).message };
    }
  });
  async function loadSource(value: string) {
    source = value;
    bank = [];
    notice = "";
    if (!value) return;
    try {
      const data = await edit("source", value);
      if (source === value) bank = data.body.quiz.questions;
    } catch (e) {
      notice = String(e);
    }
  }
  function validate() {
    if (!quiz.title.trim()) {
      mode = "edit";
      return "Дайте викторине название";
    }
    if (doc.composer?.trim()) {
      mode = "quick";
      return "Добавьте вопросы из быстрого ввода или очистите текст";
    }
    const bad = quiz.questions.findIndex((question) => problem(question));
    if (bad >= 0) {
      index = bad;
      mode = "edit";
      return "Вопрос " + (bad + 1) + " · " + problem(quiz.questions[bad]!);
    }
    const issue = settingsProblem(s);
    if (
      issue ||
      [s.answer_time, s.question_time, s.results_time, s.points_correct].some(
        (n) => n == null,
      )
    ) {
      mode = "settings";
      return issue || "Заполните обязательные поля";
    }
    return "";
  }
  async function leave(action: "back" | "publish" | "launch" | "rehearse") {
    if (busy) return;
    notice = action === "back" ? "" : validate();
    if (notice) return;
    busy = true;
    clearTimeout(timer);
    try {
      await store();
      if (action === "rehearse") {
        await edit("rehearse", id, version, JSON.parse(current));
        return;
      }
      if (action === "back") finish(action);
      else {
        const result = await edit("publish", id, version, JSON.parse(current));
        finish(action, result.id);
      }
    } catch (e) {
      notice = String(e);
      busy = false;
    }
  }
</script>

<svelte:window
  onkeydown={action}
  onbeforeunload={(e) => {
    if (current !== stored) e.preventDefault();
  }}
/>
<div class="studio">
  <div class="toolbar">
    <button title="К черновикам" disabled={busy} onclick={() => leave("back")}>
      <ArrowLeft />
    </button>
    <strong>Quiz Studio</strong>
    <span class="sync" role="status">
      {error
        ? "Ошибка записи"
        : pending || current !== stored
          ? "Сохранение…"
          : "Черновик сохранён"}
    </span>
    <button
      title="Отменить"
      disabled={!cursor || busy}
      onclick={() => rewind(-1)}
    >
      <Undo2 />
    </button>
    <button
      title="Повторить"
      disabled={cursor === history.length - 1 || busy}
      onclick={() => rewind(1)}
    >
      <Redo2 />
    </button>
    <button disabled={busy} onclick={() => leave("publish")}>
      <Save />В библиотеку
    </button>
    <button class="primary" disabled={busy} onclick={() => leave("launch")}>
      <Play />Провести
    </button>
  </div>
  {#if error}<div role="alert">
      {error}
      <button
        onclick={async () => {
          await queue;
          id = "";
          version = 0;
          stored = "";
          void store();
        }}
      >
        Сохранить копию
      </button>
      <button onclick={() => finish("back")}>Выйти без сохранения</button>
    </div>{/if}
  <fieldset disabled={busy}>
    <aside>
      <div class="row">
        <strong>Вопросы</strong><small>{ready} / {quiz.questions.length}</small>
      </div>
      <progress value={ready} max={quiz.questions.length}></progress>
      <div class="list">
        {#each quiz.questions as item, i}
          <button
            class:active={i === index}
            onclick={() => {
              index = i;
              lastInput = 0;
              notice = "";
              if (mode !== "preview") mode = "edit";
            }}
          >
            <span>{String(i + 1).padStart(2, "0")}</span><span>
              {item.question || "Новый вопрос"}
            </span>
            {#if problem(item)}<Circle size={14} />{:else}<CheckCircle2
                color="var(--mint)"
              />{/if}
          </button>
        {/each}
      </div>
      <button
        class="add"
        disabled={quiz.questions.length >= 500}
        onclick={() => {
          lastInput = 0;
          index = quiz.questions.push(blank()) - 1;
          mode = "edit";
          notice = "";
        }}
      >
        <Plus /> Вопрос
      </button>
    </aside>
    <section>
      <input
        class="title"
        aria-label="Название викторины"
        placeholder="Название викторины"
        maxlength="80"
        bind:value={quiz.title}
      />
      <nav>
        {#each modes as tab}
          <button
            aria-pressed={mode === tab.id}
            onclick={() => {
              mode = tab.id;
              notice = "";
              lastInput = 0;
            }}
          >
            <tab.icon />{tab.label}
          </button>
        {/each}
      </nav>
      {#if notice}<div role="alert">{notice}</div>{/if}
      {#key mode}
        <div class="surface">
          {#if mode === "edit"}
            <div class="row tools">
              <strong>Вопрос {index + 1}</strong>
              <button
                title="Выше"
                disabled={index === 0}
                onclick={() => move(-1)}
              >
                <ArrowUp />
              </button>
              <button
                title="Ниже"
                disabled={index === quiz.questions.length - 1}
                onclick={() => move(1)}
              >
                <ArrowDown />
              </button>
              <button
                title="Дублировать"
                disabled={quiz.questions.length >= 500}
                onclick={() => {
                  lastInput = 0;
                  quiz.questions.splice(index + 1, 0, $state.snapshot(q));
                  index++;
                }}
              >
                <Copy />
              </button>
              <button
                title="Удалить вопрос"
                disabled={quiz.questions.length === 1}
                onclick={() => {
                  lastInput = 0;
                  quiz.questions.splice(index, 1);
                  index = Math.min(index, quiz.questions.length - 1);
                }}
              >
                <Trash2 />
              </button>
            </div>
            <textarea
              aria-label="Текст вопроса"
              rows="2"
              placeholder="Введите текст вопроса…"
              maxlength="500"
              bind:value={q.question}></textarea>
            {#if q.question.includes("$")}<div class="mathline">
                <Formula text={q.question} />
              </div>{:else}<small>
                Для формулы используйте LaTeX между знаками $ · Например, $x^2$
              </small>{/if}
            <h4>
              Варианты ответа <small>Отметьте один правильный вариант</small>
            </h4>
            <div class="options">
              {#each q.options as _, i}
                <div class="option" class:correct={q.correct === i}>
                  <button
                    title={"Правильный ответ " + (i + 1)}
                    aria-pressed={q.correct === i}
                    onclick={() => {
                      lastInput = 0;
                      q.correct = i;
                    }}
                  >
                    {#if q.correct === i}<Check />{:else}{String.fromCharCode(
                        i + 65,
                      )}{/if}
                  </button>
                  <input
                    aria-label={"Вариант " + (i + 1)}
                    placeholder={"Вариант " + (i + 1)}
                    maxlength="500"
                    bind:value={q.options[i]}
                  />
                  <button
                    title={"Удалить вариант " + (i + 1)}
                    disabled={q.options.length === 2}
                    onclick={() => removeOption(i)}
                  >
                    <X />
                  </button>
                </div>
              {/each}
            </div>
            <button
              class="more"
              disabled={q.options.length >= 12}
              onclick={() => {
                lastInput = 0;
                q.options.push("");
              }}
            >
              <Plus /> Ещё вариант
            </button>
            <details>
              <summary>Свои настройки вопроса</summary>
              <div class="fields">
                <label>
                  Время ответа, с<input
                    type="number"
                    min="1"
                    max="86400"
                    placeholder={String(s.answer_time)}
                    bind:value={q.answer_time}
                  />
                </label>
                <label>
                  Баллы<input
                    type="number"
                    min="0"
                    max="100000"
                    placeholder={String(s.points_correct)}
                    bind:value={q.points_correct}
                  />
                </label>
                <label>
                  Перемешивание<select bind:value={q.shuffle}>
                    <option value={undefined}>По правилам игры</option><option
                      value={true}
                    >
                      Включить
                    </option><option value={false}>Выключить</option>
                  </select>
                </label>
                <label>
                  Ограничение времени<select bind:value={q.unlimited_time}>
                    <option value={undefined}>По правилам игры</option><option
                      value={false}
                    >
                      С таймером
                    </option><option value={true}>Без таймера</option>
                  </select>
                </label>
              </div>
              <small>
                Пустые поля наследуют правила игры. В ручном режиме таймер
                отключён.
              </small>
            </details>
          {:else if mode === "quick"}
            <h3>Быстрый ввод</h3>
            <p>
              Вопрос на первой строке. Начните правильный вариант с +, остальные
              с дефиса. Между вопросами оставьте пустую строку.
            </p>
            <textarea
              class="quick"
              aria-label="Быстрый ввод"
              rows="10"
              placeholder={"Столица Кыргызстана?\n- Ош\n+ Бишкек\n- Нарын"}
              bind:value={doc.composer}></textarea>
            {#if parsed.error}<p class="issue">{parsed.error}</p>{/if}
            <button
              class="primary"
              disabled={!parsed.items.length}
              onclick={() => {
                if (insert(parsed.items)) doc.composer = "";
              }}
            >
              Добавить вопросы · {parsed.items.length}
            </button>
          {:else if mode === "bank"}
            <h3>Банк вопросов</h3>
            <p>
              Выберите викторину, чтобы скопировать вопрос вместе с его
              настройками.
            </p>
            <select
              aria-label="Источник"
              value={source}
              onchange={(e) => loadSource(e.currentTarget.value)}
            >
              <option value="">
                Выберите викторину
              </option>{#each sources as entry}<option value={entry.id}>
                  {entry.title} · {new Date(entry.time).toLocaleString("ru")}
                </option>{/each}
            </select>
            {#if !sources.length}<small>
                Сохраните первую викторину в библиотеке, чтобы использовать её
                вопросы.
              </small>{/if}
            {#if bank.length}<input
                placeholder="Найти вопрос"
                bind:value={search}
              />{/if}
            {#each bank.filter((item) => item.question
                .toLowerCase()
                .includes(search.toLowerCase())) as item}
              <button
                class="pick"
                onclick={() => insert([$state.snapshot(item)])}
              >
                <Plus />{item.question}
              </button>
            {/each}
          {:else if mode === "settings"}
            <h3>Правила игры</h3>
            <div class="fields">
              <label>
                Переходы<select bind:value={s.progress_mode}>
                  <option value="automatic">Автоматически</option><option
                    value="hybrid"
                  >
                    Обсуждение после ответа
                  </option><option value="manual">Вручную</option>
                </select>
              </label>
              <label>
                Лимит участников<input
                  type="number"
                  min="1"
                  max="1000"
                  placeholder="До 1000"
                  bind:value={s.max_players}
                />
              </label>
              <label>
                Чтение вопроса, с<input
                  type="number"
                  min="0"
                  max="3600"
                  disabled={s.progress_mode === "manual"}
                  bind:value={s.question_time}
                />
              </label>
              <label>
                Время ответа, с<input
                  type="number"
                  min="1"
                  max="86400"
                  disabled={s.unlimited_time || s.progress_mode === "manual"}
                  bind:value={s.answer_time}
                />
              </label>
              <label>
                Показ результатов, с<input
                  type="number"
                  min="0"
                  max="3600"
                  disabled={s.progress_mode !== "automatic"}
                  bind:value={s.results_time}
                />
              </label>
              <label>
                Баллы за ответ<input
                  type="number"
                  min="0"
                  max="100000"
                  bind:value={s.points_correct}
                />
              </label>
            </div>
            <label>
              <input type="checkbox" bind:checked={s.shuffle_options} /> Перемешивать
              варианты, если их больше двух
            </label>
            <label>
              <input
                type="checkbox"
                disabled={s.progress_mode === "manual"}
                bind:checked={s.unlimited_time}
              /> Без ограничения времени ответа
            </label>
            <label>
              <input
                type="checkbox"
                disabled={s.unlimited_time || s.progress_mode === "manual"}
                bind:checked={s.speed_bonus}
              /> Бонус за скорость
            </label>
            <small>
              При ручном управлении и без таймера за правильный ответ
              начисляются полные баллы.
            </small>
          {:else}
            <div class="practice">
              <span>
                Проверьте темп игры с виртуальными участниками. Черновик
                сохранится, результаты останутся вне истории.
              </span><button onclick={() => leave("rehearse")}>
                <Play />Репетиция
              </button>
            </div>
            {#key index}<Preview
                {q}
                settings={s}
                {index}
                total={quiz.questions.length}
              />{/key}
          {/if}
        </div>
      {/key}
    </section>
  </fieldset>
</div>

<style>
  .studio {
    --line: #ffffff18;
    min-height: 100vh;
    background: #11121d;
    font-size: 14px;
  }
  .toolbar,
  nav,
  .tools,
  .option {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .toolbar {
    background: #191a29;
    padding: 15px 2%;
    border-bottom: 1px solid var(--line);
    flex-wrap: wrap;
  }
  .toolbar strong {
    font-size: 18px;
    letter-spacing: -0.6px;
  }
  .sync {
    color: var(--muted);
    font-size: 12px;
    margin-right: auto;
  }
  .studio button {
    font-size: 14px;
    border-radius: 10px;
    gap: 8px;
    padding: 10px 13px;
  }
  .studio :global(button svg) {
    width: 17px;
    height: 17px;
  }
  fieldset {
    border: 0;
    padding: 0;
    margin: 0;
    display: grid;
    grid-template-columns: clamp(208px, 22vw, 305px) minmax(0, 1fr);
    min-height: calc(100vh - 71px);
  }
  aside {
    padding: 27px 16px;
    background: #171825;
    border-right: 1px solid var(--line);
    min-width: 0;
  }
  progress {
    width: 100%;
    height: 7px;
    accent-color: var(--mint);
    margin: 14px 0;
  }
  .list {
    max-height: calc(100vh - 265px);
    overflow: auto;
  }
  .list button,
  .add,
  .pick {
    width: 100%;
    margin-bottom: 7px;
  }
  .list button {
    display: grid;
    grid-template-columns: 24px minmax(0, 1fr) 17px;
    min-height: 56px;
    text-align: left;
    background: none;
    border-color: transparent;
    color: #c0bfd4;
  }
  .list span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .list span:first-child {
    font: 12px monospace;
    color: var(--muted);
  }
  .list .active {
    background: #332c50;
    border-color: #665a95;
    color: white;
  }
  .add,
  .more {
    color: var(--purple);
    border-style: dashed;
    margin-top: 14px;
  }
  section {
    width: min(91%, 980px);
    margin: 20px auto 48px;
    min-width: 0;
  }
  input,
  textarea,
  select {
    display: block;
    border-radius: 10px;
    border: 1px solid var(--line);
    width: 100%;
    background: #131421;
    color: inherit;
    padding: 13px;
    margin: 8px 0;
    font: inherit;
    line-height: 1.4;
  }
  textarea {
    resize: vertical;
    font-size: 20px;
    margin: 18px 0 10px;
    min-height: 95px;
  }
  input.title {
    font-size: 28px;
    font-weight: 700;
    letter-spacing: -0.8px;
    background: transparent;
    border-color: transparent;
    padding: 8px 0;
    margin: 0 0 12px;
  }
  nav {
    gap: 4px;
    flex-wrap: wrap;
  }
  nav button,
  .tools button {
    border-color: transparent;
    color: var(--muted);
    background: none;
  }
  nav button[aria-pressed="true"] {
    color: #d7ccff;
    background: #b69cff20;
  }
  .surface {
    margin-top: 20px;
    border: 1px solid var(--line);
    border-radius: 20px;
    padding: clamp(18px, 2.4vw, 36px);
    background: #1b1c2c;
    overflow-wrap: anywhere;
  }
  .tools strong {
    margin-right: auto;
    font-size: 16px;
  }
  .tools button {
    padding: 7px;
  }
  h4 {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 12px;
    margin: 25px 0 12px;
    font-size: 15px;
  }
  small,
  h4 small {
    font-size: 13px;
    font-weight: 400;
    margin: 0;
  }
  .options,
  .fields {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  .option {
    border-radius: 14px;
    border: 1px solid var(--line);
    padding: 10px;
    background: #242538;
    gap: 4px;
  }
  .option input {
    background: none;
    border: none;
    margin: 0;
    padding: 9px 5px;
    min-width: 0;
    font-size: 16px;
  }
  .option button:first-child {
    height: 36px;
    width: 36px;
    color: var(--purple);
  }
  .option button:last-child {
    padding: 6px;
    background: none;
    border: 0;
    color: var(--muted);
  }
  .option.correct {
    background: #193432;
    border-color: #5bbda5;
  }
  .correct button:first-child {
    background: var(--mint);
    color: #152e29;
  }
  details {
    padding-top: 16px;
    margin-top: 22px;
    border-top: 1px solid var(--line);
  }
  summary {
    cursor: pointer;
    color: #cdc8e2;
  }
  .fields {
    margin: 18px 0;
  }
  label {
    display: block;
    margin: 8px 0;
  }
  input[type="checkbox"] {
    display: inline;
    width: auto;
    accent-color: var(--purple);
    margin-right: 6px;
  }
  select {
    background: #28293c;
  }
  .practice {
    display: flex;
    align-items: center;
    gap: 18px;
    font-size: 14px;
    color: var(--muted);
    margin-bottom: 24px;
  }
  .practice button {
    color: var(--mint);
  }
  .quick {
    font: 16px/1.6 monospace;
  }
  .issue {
    color: #ff94a7;
    margin-bottom: 12px;
  }
  p {
    font-size: 15px;
  }
  h3 {
    margin: 0 0 12px;
    font-size: 21px;
    color: inherit;
  }
  .pick {
    justify-content: flex-start;
    text-align: left;
  }
  .mathline {
    font-size: 19px;
    color: var(--mint);
  }
  @media (max-width: 940px) {
    .options {
      grid-template-columns: 1fr;
    }
    nav button {
      padding: 8px;
      font-size: 13px;
    }
    .sync {
      max-width: 88px;
    }
  }
  @media (prefers-reduced-motion: no-preference) {
    .surface {
      animation: enter 0.2s ease-out;
    }
    .option {
      transition:
        background 0.2s,
        border-color 0.2s;
    }
  }
  @keyframes enter {
    from {
      transform: translateY(6px);
      opacity: 0.4;
    }
  }
</style>
