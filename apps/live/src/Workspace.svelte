<script lang="ts">
  import {
    BookOpen,
    History,
    Play,
    Trash2,
    ArrowLeft,
    ChartColumn,
  } from "@lucide/svelte";
  import type { View, Entry } from "./connection.svelte";
  let {
    view,
    send,
    online,
  }: {
    view: View;
    send: (type: string, extra?: Record<string, unknown>) => Promise<void>;
    online: boolean;
  } = $props();
  let games = $state(false);
  let removing = $state<Entry>();
  let filter = $state("");
  let entries = $derived(
    (games ? view.catalog?.games : view.catalog?.quizzes) ?? [],
  );
  let current = $derived(
    view.catalog?.games.find((item) => item.id === view.reportID),
  );
  let items = $derived(
    entries.filter((item) =>
      item.title.toLowerCase().includes(filter.trim().toLowerCase()),
    ),
  );
  const date = new Intl.DateTimeFormat("ru", {
    dateStyle: "medium",
    timeStyle: "short",
  });
  function tab(history: boolean) {
    games = history;
    filter = "";
    removing = undefined;
  }
</script>

{#if view.report && current}
  <button onclick={() => send("library")}><ArrowLeft /> К списку игр</button>
  <h2>{current.title}</h2>
  <p>
    {date.format(current.time)} · Участников {current.players} · Вопросов {current.total}
  </p>
  <div class="panel ranking">
    {#each view.report.roster as p, i}
      <div>
        <span>{i + 1}</span><strong>{p.name}</strong><small>
          {p.right} из {current.total} верно
        </small><b>{p.score}</b>
      </div>
    {/each}
  </div>
  <h3>Ответы по вопросам</h3>
  {#each view.report.questions as q, i}
    <details class="panel">
      <summary>
        {i + 1}. {q.text}
        <b>Верно {q.counts[q.correct]} из {current.players}</b>
      </summary>
      {#each q.options as opt, j}
        <div class="answer" class:correct={j === q.correct}>
          <span>{opt}{j === q.correct ? " ✓" : ""}</span>
          <meter
            min="0"
            max={current.players}
            value={q.counts[j]}
            aria-label={opt}
          ></meter>
          <strong>{q.counts[j]}</strong>
        </div>
      {/each}
      <small>Без ответа · {q.skipped}</small>
    </details>
  {/each}
{:else}
  <div class="row tabs">
    <button aria-pressed={!games} onclick={() => tab(false)}>
      <BookOpen /> Викторины · {view.catalog?.quizzes.length ?? 0}
    </button>
    <button aria-pressed={games} onclick={() => tab(true)}>
      <History /> История · {view.catalog?.games.length ?? 0}
    </button>
  </div>
  <h2>{games ? "История игр" : "Мои викторины"}</h2>
  <p>
    {games
      ? "Итоги завершённых игр хранятся на этом компьютере."
      : "Здесь сохраняются открытые викторины. Их можно запускать без исходного файла."}
  </p>
  {#if entries.length > 0}<input
      type="search"
      aria-label="Поиск"
      placeholder="Найти по названию"
      bind:value={filter}
    />{/if}
  {#each items as e (e.id)}
    <article class="panel">
      <div>
        <h3>{e.title}</h3>
        <small>
          {date.format(e.time)} · Вопросов {e.total}{games
            ? " · Участников " + e.players
            : ""}
        </small>
      </div>
      {#if removing?.id === e.id}
        <span>{games ? "Удалить отчёт?" : "Удалить из библиотеки?"}</span>
        <button onclick={() => (removing = undefined)}>Отмена</button>
        <button
          disabled={!online}
          class="danger"
          onclick={() => {
            removing = undefined;
            void send(games ? "deleteGame" : "deleteQuiz", { id: e.id });
          }}
        >
          Удалить
        </button>
      {:else}
        <button
          disabled={!online}
          onclick={() => send(games ? "inspect" : "replay", { id: e.id })}
        >
          {#if games}<ChartColumn /> Отчёт{:else}<Play /> Запустить{/if}
        </button>
        <button
          class="icon"
          title="Удалить запись"
          disabled={!online}
          onclick={() => (removing = e)}
        >
          <Trash2 />
        </button>
      {/if}
    </article>
  {:else}
    <div class="panel center">
      {filter
        ? "Совпадений нет"
        : games
          ? "Завершите первую игру, чтобы увидеть отчёт."
          : "Откройте викторину на главном экране."}
    </div>
  {/each}
{/if}

<style>
  .tabs {
    justify-content: flex-start;
    flex-wrap: wrap;
  }
  [aria-pressed="true"] {
    color: var(--purple);
    border-color: var(--purple);
  }
  article,
  .answer {
    display: flex;
    align-items: center;
    gap: 14px;
    flex-wrap: wrap;
  }
  article,
  details,
  .center {
    margin: 16px 0;
    padding: 22px;
  }
  article div {
    margin-right: auto;
    flex: 1;
    min-width: 180px;
  }
  article h3 {
    margin: 0 0 8px;
    color: inherit;
  }
  input {
    margin-top: 22px;
  }
  .danger {
    color: #ffacbb;
  }
  summary {
    cursor: pointer;
    font-weight: 640;
  }
  summary b {
    display: block;
    color: var(--purple);
    font-size: 0.9rem;
    margin-top: 6px;
  }
  .answer {
    margin: 16px 0;
  }
  .answer span {
    flex: 1;
  }
  .correct {
    color: var(--mint);
  }
  meter {
    width: 25%;
  }
</style>
