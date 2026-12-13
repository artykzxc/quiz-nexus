<script lang="ts">
  let { text }: { text: string } = $props();
  function math(node: HTMLElement, source: string) {
    let disposed = false;
    Promise.all([import("katex"), import("katex/dist/katex.min.css")])
      .then(([{ default: katex }]) => {
        if (!disposed)
          katex.render(source, node, {
            throwOnError: false,
            trust: false,
            maxSize: 12,
            maxExpand: 300,
          });
      })
      .catch(() => {
        if (!disposed) node.textContent = source;
      });
    return {
      destroy() {
        disposed = true;
      },
    };
  }
</script>

{#if text.includes("$")}
  {#each text.split(/(\$[^$\n]+\$)/g) as piece, i}
    {#if i % 2}{#key piece}<span class="math" use:math={piece.slice(1, -1)}
        ></span>{/key}{:else}{piece}{/if}
  {/each}
{:else}{text}{/if}

<style>
  .math {
    display: inline-block;
    vertical-align: middle;
    max-width: 100%;
    overflow: auto;
    padding: 0.1em;
  }
</style>
