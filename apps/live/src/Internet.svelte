<script lang="ts">
  import { Globe } from "@lucide/svelte";
  import type { View } from "./connection.svelte";
  let { view, send }: { view: View; send: (type: string) => Promise<void> } =
    $props();
</script>

<details open={!!view.internet}>
  <summary><Globe size={16} /> Интернет-вход · эксперимент</summary>
  {#if view.internet?.state === "online"}
    <p>
      Работает через Cloudflare. Отключение прервёт связь у удалённых
      участников.
    </p>
    <button onclick={() => send("internetOff")}>Отключить интернет-вход</button>
  {:else if view.internet?.state === "starting"}
    <p>Проверяем HTTPS и WebSocket… До 45 секунд.</p>
    <button onclick={() => send("internetOff")}>Отменить подключение</button>
  {:else}
    {#if view.internet?.message}<p role="alert">{view.internet.message}</p>{/if}
    <p>
      Временная ссылка открывает игру через Cloudflare всем, у кого она есть.
      Данные участников проходят через этот сервис. Для тестов используйте
      псевдонимы. Нужен cloudflared.
    </p>
    <button onclick={() => send("internetOn")}>
      Включить через Cloudflare
    </button>
  {/if}
</details>

<style>
  details {
    margin: 10px 0 18px;
    font-size: 14px;
  }
  summary {
    cursor: pointer;
    color: var(--purple);
    font-weight: 600;
  }
  summary :global(svg) {
    vertical-align: middle;
  }
  p {
    font-size: 14px;
    margin: 10px 0;
  }
  button {
    font-size: 14px;
    padding: 10px 15px;
  }
</style>
