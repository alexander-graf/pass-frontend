<script>
  import { createEventDispatcher, onDestroy } from 'svelte';
  import Icon from './Icon.svelte';

  export let x = 0;
  export let y = 0;
  export let items = []; // [{ label, icon, action, danger }]

  const dispatch = createEventDispatcher();

  function pick(action) { dispatch('action', action); }
  function close()       { dispatch('close'); }

  function onKey(e) {
    if (e.key === 'Escape') close();
  }

  // Clamp to viewport
  let menuEl;
  $: if (menuEl) {
    const rect = menuEl.getBoundingClientRect();
    const vw = window.innerWidth, vh = window.innerHeight;
    if (x + rect.width  > vw) x = vw - rect.width  - 4;
    if (y + rect.height > vh) y = vh - rect.height - 4;
  }
</script>

<svelte:window on:mousedown={close} on:keydown={onKey}/>

<!-- svelte-ignore a11y-no-static-element-interactions -->
<div
  bind:this={menuEl}
  class="ctx"
  style="left:{x}px;top:{y}px"
  on:mousedown|stopPropagation
>
  {#each items as item}
    {#if item === 'separator'}
      <div class="sep"></div>
    {:else}
      <button
        class="ctx-item"
        class:danger={item.danger}
        on:click={() => pick(item.action)}
      >
        {#if item.icon}<Icon name={item.icon} size={13}/>{/if}
        <span>{item.label}</span>
      </button>
    {/if}
  {/each}
</div>

<style>
  .ctx {
    position: fixed;
    z-index: 1000;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: 0 8px 24px rgba(0,0,0,0.4);
    padding: 4px;
    min-width: 160px;
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .ctx-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 10px;
    border-radius: 4px;
    font-size: 13px;
    color: var(--text-1);
    text-align: left;
    transition: background 0.1s;
    width: 100%;
  }

  .ctx-item:hover { background: var(--bg-hover); }
  .ctx-item.danger { color: var(--red); }
  .ctx-item.danger:hover { background: rgba(248,81,73,0.12); }

  .sep {
    height: 1px;
    background: var(--border);
    margin: 2px 4px;
  }
</style>
