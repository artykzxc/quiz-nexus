<script lang="ts">
  import { Volume2, VolumeX, Palette, Globe } from "@lucide/svelte";
  import { onDestroy } from "svelte";
  import { host, stage, type View } from "./connection.svelte";
  let {
    view,
    send,
  }: {
    view: View;
    send: (type: string, extra?: Record<string, unknown>) => Promise<void>;
  } = $props();
  let options = $state(false);
  let audio = $state<AudioContext>();
  let failed = $state(false);
  let last = "";
  const themes = [
    ["cosmic", "Cosmic"],
    ["cyber", "Cyber"],
    ["academic", "Academic"],
    ["festival", "Festival"],
  ] as const;
  function play(notes: number[]) {
    const ctx = audio;
    if (!ctx || ctx.state !== "running") return;
    notes.forEach((frequency, i) => {
      const o = ctx.createOscillator(),
        g = ctx.createGain(),
        start = ctx.currentTime + i * 0.115;
      o.type = view.atmosphere.theme === "cyber" ? "triangle" : "sine";
      o.frequency.value = frequency;
      g.gain.setValueAtTime(0, start);
      g.gain.linearRampToValueAtTime(0.075, start + 0.016);
      g.gain.exponentialRampToValueAtTime(0.0001, start + 0.43);
      o.connect(g).connect(ctx.destination);
      o.start(start);
      o.stop(start + 0.45);
    });
  }
  async function sound() {
    failed = false;
    if (audio) {
      void audio.close();
      audio = undefined;
      return;
    }
    try {
      audio = new AudioContext();
      await audio.resume();
      play([440, 660]);
    } catch {
      failed = true;
      audio = undefined;
    }
  }
  onDestroy(() => {
    void audio?.close();
  });
  $effect(() => {
    const key = [view.room, view.phase, view.index].join("/");
    if (last && last !== key) {
      if (view.phase === "finished") play([392, 494, 587, 784]);
      if (view.phase === "answering") play([523, 659]);
      if (view.phase === "results") play([659, 523]);
    }
    last = key;
  });
</script>

<div class="deck">
  {#if host}
    <button
      title="Оформление"
      aria-expanded={options}
      onclick={() => (options = !options)}
    >
      <Palette />Оформление
    </button>
    {#if options}
      <div class="picker">
        <strong>Стиль игры</strong>
        <small>На всех экранах этой комнаты</small>
        {#each themes as theme}
          <button
            data-style={theme[0]}
            aria-pressed={view.atmosphere.theme === theme[0]}
            onclick={() =>
              send("atmosphere", {
                atmosphere: { ...view.atmosphere, theme: theme[0] },
              })}
          >
            <span></span>{theme[1]}
          </button>
        {/each}
        <label>
          <input
            type="checkbox"
            checked={view.atmosphere.motion}
            onchange={(e) =>
              send("atmosphere", {
                atmosphere: {
                  ...view.atmosphere,
                  motion: e.currentTarget.checked,
                },
              })}
          /> Анимация
        </label>
        <button onclick={() => (options = false)}>Готово</button>
      </div>
    {/if}
    {#if view.internet && view.phase !== "lobby" && view.internet.state !== "error"}
      <button
        title="Отключить интернет-вход"
        onclick={() => send("internetOff")}
      >
        <Globe />Отключить интернет-вход
      </button>
    {/if}
  {/if}
  {#if stage || host}
    <button
      class="icon"
      title={audio ? "Выключить звук" : "Включить звук на этом экране"}
      aria-pressed={!!audio}
      onclick={sound}
    >
      {#if audio}<Volume2 />{:else}<VolumeX />{/if}
    </button>
    {#if failed}<small>Звук недоступен</small>{/if}
  {/if}
</div>

<style>
  .deck {
    display: flex;
    gap: 8px;
    position: relative;
    align-items: center;
  }
  .picker {
    position: absolute;
    top: calc(100% + 10px);
    right: 0;
    width: 262px;
    z-index: 5;
    display: grid;
    gap: 8px;
    text-align: left;
    background: #1a1a29;
    color: #f5f4ff;
    padding: 20px;
    border: 1px solid #494260;
    border-radius: 18px;
    box-shadow: 0 18px 45px #07071880;
  }
  .picker button {
    justify-content: start;
    padding: 10px 16px;
  }
  .picker button[aria-pressed="true"] {
    border-color: #b89afa;
    background: #b89afa20;
  }
  .picker span {
    width: 40px;
    height: 20px;
    background: linear-gradient(120deg, #7548eb, #ffacee);
    border-radius: 6px;
  }
  [data-style="academic"] span {
    background: linear-gradient(110deg, #fff, #6493ba);
  }
  [data-style="cyber"] span {
    background: linear-gradient(110deg, #15eebe, #0a1325);
  }
  [data-style="festival"] span {
    background: linear-gradient(110deg, #fc738b, #ffce72);
  }
  .picker label {
    display: flex;
    align-items: center;
    gap: 12px;
    margin: 8px;
  }
  .picker input {
    width: auto;
    margin: 0;
  }
  @media (max-width: 960px) {
    button {
      font-size: 13px;
      padding: 11px 9px;
    }
  }
</style>
