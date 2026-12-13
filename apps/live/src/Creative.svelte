<script lang="ts">
  import {
    Library,
    LayoutGrid,
    History,
    FilePenLine,
    ArrowRight,
    FolderOpen,
    Plus,
    WandSparkles,
    Orbit,
    Trash2,
    Play,
    HardDrive,
    ChevronRight,
  } from "@lucide/svelte";
  import Workspace from "./Workspace.svelte";
  import Studio from "./Studio.svelte";
  import Art from "./Orbit.svelte";
  import { edit, type View, type Entry } from "./connection.svelte";
  import { fresh, type DocumentData } from "./studio";
  import demo from "./demo.json";
  let {
    view,
    send,
    online,
  }: {
    view: View;
    send: (type: string, extra?: Record<string, unknown>) => Promise<void>;
    online: boolean;
  } = $props();
  let page = $state("home"),
    error = $state(""),
    confirm = $state("");
  let documentData = $state<DocumentData>();
  let input = $state<HTMLInputElement>();
  const pages = [
    { id: "home", title: "Обзор", icon: LayoutGrid },
    { id: "quizzes", title: "Библиотека", icon: Library },
    { id: "drafts", title: "Черновики", icon: FilePenLine },
    { id: "games", title: "История", icon: History },
  ];
  let drafts = $derived(view.catalog?.drafts ?? []);
  let quizzes = $derived(view.catalog?.quizzes ?? []);
  function change(next: string) {
    page = next;
    confirm = "";
    error = "";
    void send("library");
  }
  async function open(action: "source" | "read", id: string) {
    error = "";
    try {
      documentData = await edit(action, id);
    } catch (e) {
      error = String(e);
    }
  }
  async function discard(entry: Entry) {
    try {
      await edit("discard", entry.id, entry.version);
      change("drafts");
    } catch (e) {
      error = String(e);
    }
  }
  function finish(action: string, id?: string) {
    documentData = undefined;
    if (action === "launch") {
      void send("replay", { id });
      return;
    }
    change(action === "publish" ? "quizzes" : "drafts");
  }
  async function loadFile() {
    if (!input) return;
    const file = input.files?.[0];
    if (!file) return;
    input.value = "";
    error = "";
    if (file.size > 2097152) {
      error = "Размер файла превышает 2 МБ";
      return;
    }
    try {
      await send("open", { quiz: JSON.parse(await file.text()) });
    } catch {
      error = "Проверьте формат файла JSON";
    }
  }
</script>

{#if documentData}
  <Studio initial={documentData} sources={quizzes} {finish} />
{:else}
  <div class="desk-grid">
    <aside>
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
        </svg> Quiz Nexus
      </div>
      <small>МОЁ ПРОСТРАНСТВО</small>
      {#each pages as item}
        <button
          aria-current={page === item.id ? "page" : undefined}
          onclick={() => change(item.id)}
        >
          <item.icon />{item.title}
          {#if item.id === "drafts" && drafts.length}<span>
              {drafts.length}
            </span>{/if}
        </button>
      {/each}
      <div class="local">
        <HardDrive size={18} />{online ? "На компьютере" : "Нет связи"}
      </div>
    </aside>
    <section>
      <div class="top">
        <strong>{pages.find((item) => item.id === page)?.title}</strong>
        <input
          hidden
          type="file"
          accept=".json,application/json"
          bind:this={input}
          onchange={loadFile}
        />
        <button disabled={!online} onclick={() => input?.click()}>
          <FolderOpen />Открыть JSON
        </button>
        <button
          class="primary"
          disabled={!view.catalog || !online}
          onclick={() => {
            const d = fresh();
            if (page === "home") d.body.composer = "";
            documentData = d;
          }}
        >
          {#if page === "home"}<WandSparkles />Быстрый ввод{:else}<Plus
            />Создать{/if}
        </button>
      </div>
      {#if error}<div role="alert">{error}</div>{/if}
      {#key page}
        <div class="fade">
          {#if page === "home"}
            <div class="banner">
              <div class="art"><Art /></div>
              <div class="lead">
                <div class="eyebrow"><FilePenLine size={17} /> Quiz Studio</div>
                <h1>С чего начнём?</h1>
                <p>
                  Соберите викторину по одному вопросу или вставьте готовый
                  список.
                </p>
                <button
                  class="primary"
                  disabled={!view.catalog || !online}
                  onclick={() => (documentData = fresh())}
                >
                  Создать викторину <ArrowRight />
                </button>
              </div>
            </div>
            {#if drafts.length}
              <div class="bar">
                <h3>Продолжить работу</h3>
                <button onclick={() => change("drafts")}>
                  Все черновики <ChevronRight />
                </button>
              </div>
              {#each drafts.slice(0, 2) as d}
                <button class="recent" onclick={() => open("read", d.id)}>
                  <FilePenLine /><span>
                    {d.title}<small>Черновик · Вопросов {d.total}</small>
                  </span><ArrowRight />
                </button>
              {/each}
            {/if}
            <div class="bar">
              <h3>Быстрый запуск</h3>
              <button onclick={() => change("quizzes")}>
                Все викторины <ChevronRight />
              </button>
            </div>
            {#each quizzes.slice(0, 3) as e}
              <button
                class="recent"
                onclick={() => send("replay", { id: e.id })}
              >
                <Play /><span>
                  {e.title}<small>
                    Вопросов {e.total} · {new Date(e.time).toLocaleDateString(
                      "ru",
                    )}
                  </small>
                </span><ArrowRight />
              </button>
            {/each}
            {#if !quizzes.some((e) => e.title === demo.title)}
              <button
                class="recent"
                disabled={!online}
                onclick={() => send("open", { quiz: demo })}
              >
                <Orbit /><span>
                  {demo.title}<small>Пробная игра · 3 вопроса</small>
                </span><ArrowRight />
              </button>
            {/if}
          {:else if page === "drafts"}
            <h2>Черновики</h2>
            {#each drafts as d (d.id)}
              <article>
                <div>
                  {d.title}<small>
                    {new Date(d.time).toLocaleString("ru")} · Вопросов {d.total}
                  </small>
                </div>
                {#if confirm === d.id}
                  Удалить черновик?
                  <button onclick={() => (confirm = "")}>Отмена</button><button
                    onclick={() => discard(d)}
                  >
                    Удалить
                  </button>
                {:else}
                  <button onclick={() => open("read", d.id)}>Продолжить</button>
                  <button
                    title="Удалить черновик"
                    onclick={() => (confirm = d.id)}
                  >
                    <Trash2 />
                  </button>
                {/if}
              </article>
            {:else}<p>
                Начните новую викторину, и Studio сохранит её здесь.
              </p>{/each}
          {:else}
            <Workspace
              {view}
              {send}
              {online}
              games={page === "games"}
              repeat={(draft) => (documentData = draft)}
              copy={(id) => open("source", id)}
            />
          {/if}
        </div>
      {/key}
    </section>
  </div>
{/if}

<style>
  .desk-grid {
    display: grid;
    grid-template-columns: clamp(192px, 20vw, 254px) minmax(0, 1fr);
    min-height: 100vh;
    background: #11121d;
  }
  aside {
    display: flex;
    flex-direction: column;
    gap: 6px;
    background: #181926;
    padding: 26px 14px;
    border-right: 1px solid var(--line);
  }
  .brand {
    padding: 0 8px;
    font-size: 20px;
  }
  aside small {
    font-size: 10px;
    letter-spacing: 0.12em;
    color: #9998b6;
    margin: 40px 12px 10px;
  }
  aside button {
    justify-content: start;
    color: #b5b5cc;
    background: none;
    border-color: transparent;
    font-size: 15px;
    border-radius: 12px;
    padding: 13px;
  }
  aside button[aria-current] {
    background: #322b50;
    color: #d0bcff;
  }
  aside button span {
    margin-left: auto;
    color: var(--purple);
  }
  .local {
    margin-top: auto;
    display: flex;
    gap: 10px;
    color: var(--muted);
    align-items: center;
    padding: 24px 12px 0;
    font-size: 13px;
  }
  section {
    width: min(91%, 1150px);
    margin: 0 auto 50px;
    min-width: 0;
  }
  .top,
  .bar,
  article {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .top {
    height: 88px;
    border-bottom: 1px solid var(--line);
    margin-bottom: 30px;
  }
  .top strong,
  .bar h3,
  article div {
    margin-right: auto;
    color: inherit;
    font-size: 20px;
    letter-spacing: -0.4px;
  }
  .top button,
  article button {
    padding: 11px 16px;
    font-size: 14px;
    border-radius: 12px;
  }
  .banner {
    position: relative;
    isolation: isolate;
    overflow: hidden;
    border-radius: 24px;
    border: 1px solid #7460ab70;
    background:
      radial-gradient(ellipse at 78% 60%, #574395, transparent 50%),
      linear-gradient(116deg, #211e38, #382c66);
  }
  .art {
    width: 46%;
    position: absolute;
    top: 50%;
    right: 0;
    transform: translateY(-50%);
    z-index: -1;
  }
  .lead {
    padding: clamp(28px, 4vw, 56px);
    width: 63%;
  }
  h1 {
    font-size: clamp(30px, 4vw, 54px);
    margin: 17px 0;
  }
  .lead p {
    font-size: 16px;
    color: #d0cbe1;
    max-width: 390px;
  }
  .lead button {
    margin-top: 26px;
    padding: 14px 20px;
  }
  .bar {
    margin-top: 18px;
  }
  .bar button {
    font-size: 14px;
    color: var(--purple);
    background: none;
    border: 0;
    padding: 6px 0;
  }
  .recent,
  article {
    margin: 0 0 10px;
    border-radius: 16px;
    background: #1c1d2c;
    border: 1px solid var(--line);
    padding: 18px 22px;
    width: 100%;
    text-align: left;
    gap: 17px;
  }
  .recent span {
    margin-right: auto;
  }
  .recent :global(svg:first-child) {
    color: var(--mint);
    background: #90edce12;
    width: 42px;
    height: 42px;
    border-radius: 14px;
    padding: 10px;
  }
  small {
    margin: 5px 0 0;
    font-weight: 400;
    font-size: 13px;
    letter-spacing: normal;
  }
  article div {
    font-size: 17px;
  }
  @media (prefers-reduced-motion: no-preference) {
    .fade {
      animation: show 0.22s ease-out;
    }
    .art {
      animation: float 11s ease-in-out infinite alternate;
    }
  }
  @keyframes float {
    to {
      transform: translateY(-47%) rotate(-4deg);
    }
  }
  @keyframes show {
    from {
      opacity: 0.3;
      transform: translateY(6px);
    }
  }
</style>
