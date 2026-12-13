<script lang="ts">
  import { onMount } from "svelte";
  import Formula from "./Formula.svelte";
  import { ListRestart } from "@lucide/svelte";
  import { fresh, type DocumentData } from "./studio";
  import { edit, type Entry, type View } from "./connection.svelte";
  let {
    report,
    entry,
    repeat,
  }: {
    report: NonNullable<View["report"]>;
    entry: Entry;
    repeat: (d: DocumentData) => void;
  } = $props();
  let threshold = $state(60);
  let selected = $state<number[]>([]);
  let busy = $state(false),
    error = $state("");
  let prior = $derived(report.previous);
  let rows = $derived(
    report.questions.map((q, i) => {
      const pct =
        (100 * (q.counts[q.correct] ?? 0)) / Math.max(1, entry.players);
      const previous = prior
        ? (100 * (prior.right[i] ?? 0)) / prior.players
        : undefined;
      return { q, i, pct, previous };
    }),
  );
  let average = $derived(rows.reduce((n, r) => n + r.pct, 0) / rows.length);
  let before = $derived(
    rows.reduce((n, r) => n + (r.previous ?? 0), 0) / rows.length,
  );
  const delta = (x: number) =>
    (Math.round(x) > 0 ? "+" : "") + Math.round(x) + " п. п.";
  function selectBelow(value: number) {
    threshold = value;
    selected = rows.filter((r) => r.pct < value).map((r) => r.i);
  }
  onMount(() => selectBelow(60));
  async function create() {
    const { body } = fresh();
    body.quiz.title = Array.from("Повторение · " + entry.title)
      .slice(0, 80)
      .join("");
    body.quiz.questions = rows
      .filter((r) => selected.includes(r.i))
      .map(({ q }) => ({
        question: q.text,
        options: [...q.options],
        correct: q.correct,
      }));
    busy = true;
    try {
      const saved = await edit("save", "", 0, body);
      repeat({ ...saved, body });
    } catch (e) {
      error = String(e);
      busy = false;
    }
  }
</script>

<div class="insights panel">
  <div class="row">
    <div>
      <small>Правильные ответы</small><strong>{Math.round(average)}%</strong>
    </div>
    {#if prior}<div>
        <small>
          Предыдущая игра · {new Date(prior.time).toLocaleDateString("ru")} · Участников
          {prior.players}
        </small><strong>{Math.round(before)}% → {Math.round(average)}%</strong>
        {delta(average - before)}
      </div>{/if}
    <label>
      Выбрать ниже <select
        value={threshold}
        onchange={(e) => selectBelow(Number(e.currentTarget.value))}
      >
        {#each [40, 50, 60, 75, 90, 100] as value}<option {value}>
            {value}%
          </option>{/each}
      </select>
    </label>
  </div>
  <p>
    Отметьте вопросы для повторения. Доля верных ответов учитывает всех
    участников, включая пропустивших вопрос.
  </p>
  <div class="rows">
    {#each rows as row}
      <label class="item">
        <input type="checkbox" value={row.i} bind:group={selected} />
        <span>{row.i + 1}. <Formula text={row.q.text} /></span>
        <span class="track" aria-hidden="true">
          <span style:width={row.pct + "%"}></span>{#if row.previous != null}<em
              style:left={row.previous + "%"}
            ></em>{/if}
        </span>
        <b>{Math.round(row.pct)}%</b>
        {#if row.previous != null}<span>
            {delta(row.pct - row.previous)}
          </span>{/if}
      </label>
    {/each}
  </div>
  {#if prior}<small>
      Белая отметка — предыдущая игра по той же версии викторины. Сравниваются
      группы, состав участников может отличаться.
    </small>{/if}
  <small>
    Новый черновик получит выбранные вопросы и стандартные правила Studio.
  </small>
  <button class="primary" disabled={!selected.length || busy} onclick={create}>
    <ListRestart />Создать повторение · {selected.length}
  </button>
  {#if error}<div role="alert">{error}</div>{/if}
</div>

<style>
  .insights {
    margin: 26px 0;
    padding: 24px;
  }
  .row {
    flex-wrap: wrap;
  }
  strong {
    font-size: 28px;
    color: var(--mint);
  }
  p,
  .item,
  label {
    font-size: 14px;
  }
  p {
    margin: 16px 0;
    color: var(--muted);
  }
  .rows {
    max-height: 300px;
    overflow: auto;
    margin-bottom: 16px;
  }
  .item {
    display: flex;
    align-items: center;
    gap: 12px;
    cursor: pointer;
    border-top: 1px solid var(--line);
    padding: 14px 0;
  }
  input {
    margin: 0;
    accent-color: var(--purple);
    width: 18px;
    height: 18px;
    flex: none;
  }
  .item span:first-of-type {
    flex: 1;
  }
  .track {
    position: relative;
    width: 24%;
    height: 9px;
    border-radius: 6px;
    background: #39384a;
  }
  .track span {
    display: block;
    border-radius: inherit;
    background: linear-gradient(90deg, #9e7ef0, #8cead7);
    height: 100%;
  }
  em {
    position: absolute;
    top: -3px;
    width: 2px;
    height: 15px;
    background: white;
  }
  b {
    min-width: 42px;
    text-align: right;
  }
  button {
    margin-top: 12px;
  }
</style>
