<script lang="ts">
  import { Smartphone, Monitor, Check, RotateCcw } from "@lucide/svelte";
  import Formula from "./Formula.svelte";
  import type { Question, Settings } from "./studio";
  let {
    q,
    settings,
    index,
    total,
  }: { q: Question; settings: Settings; index: number; total: number } =
    $props();
  let phone = $state(true);
  let choice = $state<number>();
  let duration = $derived(
    settings.progress_mode === "manual" ||
      (q.unlimited_time ?? settings.unlimited_time)
      ? "∞"
      : (q.answer_time ?? settings.answer_time) + " с",
  );
</script>

<div class="devices">
  <button
    aria-pressed={phone}
    onclick={() => {
      phone = true;
      choice = undefined;
    }}
  >
    <Smartphone />Телефон
  </button>
  <button
    aria-pressed={!phone}
    onclick={() => {
      phone = false;
      choice = undefined;
    }}
  >
    <Monitor />Проектор
  </button>
</div>
<div class="display" class:phone>
  <div class="row"><strong>Quiz Nexus</strong><span>{duration}</span></div>
  <small>Вопрос {index + 1} из {total}</small>
  <h2><Formula text={q.question || "Текст вопроса"} /></h2>
  <div class="variants">
    {#each q.options as opt, i}
      <button
        class:hit={choice != null && q.correct === i}
        class:miss={choice === i && q.correct !== i}
        disabled={!phone || choice != null || q.correct == null}
        onclick={() => (choice = i)}
      >
        <b>{String.fromCharCode(65 + i)}</b><span>
          <Formula text={opt || "Вариант " + (i + 1)} />
        </span>
        {#if choice != null && q.correct === i}<Check />{/if}
      </button>
    {/each}
  </div>
  {#if choice != null}<button
      class="again"
      onclick={() => (choice = undefined)}
    >
      <RotateCcw /> Попробовать ещё
    </button>{/if}
</div>
<p>
  Предпросмотр без таймера и перемешивания. {phone
    ? "Выберите ответ для проверки."
    : ""}
</p>

<style>
  .devices,
  .again {
    display: flex;
    justify-content: center;
    gap: 8px;
    margin: 0 auto 20px;
  }
  .devices button[aria-pressed="true"] {
    border-color: var(--purple);
    color: var(--purple);
  }
  .display {
    background:
      radial-gradient(ellipse at top right, #30234c, transparent 70%), #10111c;
    padding: 32px;
    border: 6px solid #39384e;
    border-radius: 22px;
    min-height: 340px;
    margin: auto;
  }
  .phone {
    max-width: 355px;
    border-radius: 34px;
    min-height: 460px;
    padding: 22px;
  }
  .row {
    margin: 0 0 34px;
    color: var(--mint);
  }
  h2 {
    font-size: 32px;
  }
  .phone h2 {
    font-size: 23px;
  }
  .variants {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 9px;
  }
  .phone .variants {
    grid-template-columns: 1fr;
  }
  .variants button {
    justify-content: start;
    text-align: left;
    opacity: 1;
    background: #252538;
    min-width: 0;
  }
  b {
    color: var(--purple);
  }
  .variants .hit {
    border-color: var(--mint);
    background: #143731;
  }
  .variants .miss {
    border-color: #ff8da4;
    background: #46263a;
  }
  p {
    font-size: 14px;
    margin: 18px auto;
    text-align: center;
  }
  .again {
    margin: 16px auto;
  }
</style>
