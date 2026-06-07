<script>
  import { tick } from 'svelte';
  import Icon from './Icon.svelte';

  export let entries = [];
  export let selected = null;
  export let onSelect;
  export let onCreateClick;
  export let onGeneratorClick;
  export let onVaultwardenClick;
  export let onSettingsClick;
  export let vaultwardenActive = false;

  let search = '';
  let viewMode = 'flat'; // 'flat' | 'tree' | 'compact'
  let collapsed = {};    // { [folder]: boolean }
  let focusedIndex = -1;

  let searchEl;
  let navEl;

  // ── derived ──────────────────────────────────────────────

  $: filtered = search.trim()
    ? entries.filter(e => e.path.toLowerCase().includes(search.toLowerCase()))
    : entries;

  $: groups = buildGroups(filtered);

  $: visibleEntries = groups.flatMap(g =>
    viewMode === 'tree' && g.folder && collapsed[g.folder] ? [] : g.entries
  );

  $: isTreeMode = viewMode === 'tree';
  $: isCompactMode = viewMode === 'compact';

  // keep focusedIndex in sync when selection changes externally
  $: if (selected) {
    const idx = visibleEntries.findIndex(e => e.path === selected.path);
    if (idx >= 0) focusedIndex = idx;
  }

  // when search changes, clamp focusedIndex
  $: if (focusedIndex >= visibleEntries.length) focusedIndex = visibleEntries.length - 1;

  // ── helpers ───────────────────────────────────────────────

  function buildGroups(list) {
    const map = {};
    for (const e of list) {
      const key = e.folder || '';
      if (!map[key]) map[key] = [];
      map[key].push(e);
    }
    return Object.keys(map)
      .sort((a, b) => {
        if (a === '' && b !== '') return 1;
        if (b === '' && a !== '') return -1;
        return a.localeCompare(b);
      })
      .map(folder => ({ folder, entries: map[folder] }));
  }

  function select(entry, idx) {
    focusedIndex = idx;
    onSelect(entry);
  }

  function toggleFolder(folder) {
    collapsed = { ...collapsed, [folder]: !collapsed[folder] };
  }

  function clearSearch() {
    search = '';
    searchEl?.focus();
  }

  // ── keyboard ──────────────────────────────────────────────

  function handleKeydown(e) {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      focusedIndex = Math.min(focusedIndex + 1, visibleEntries.length - 1);
      scrollFocused();
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      focusedIndex = Math.max(focusedIndex - 1, 0);
      scrollFocused();
    } else if (e.key === 'Enter') {
      if (focusedIndex >= 0 && visibleEntries[focusedIndex]) {
        onSelect(visibleEntries[focusedIndex]);
      }
    } else if (e.key === 'Escape') {
      search = '';
    }
  }

  async function scrollFocused() {
    await tick();
    navEl?.querySelector(`[data-idx="${focusedIndex}"]`)
          ?.scrollIntoView({ block: 'nearest' });
  }
</script>

<!-- svelte-ignore a11y-no-noninteractive-element-interactions -->
<aside on:keydown={handleKeydown}>

  <div class="header">
    <div class="logo">
      <Icon name="lock" size={18} strokeWidth={1.5}/>
      <span class="logo-text">pass</span>
    </div>
    <div class="header-right">
      <button class="icon-header-btn bw-btn" class:active={vaultwardenActive}
        title={vaultwardenActive ? 'Vaultwarden ausblenden' : 'Vaultwarden einblenden'}
        on:click={onVaultwardenClick}>
        <Icon name="bitwarden" size={15}/>
      </button>
      <button class="icon-header-btn" title="Generator" on:click={onGeneratorClick}>
        <Icon name="dice" size={15}/>
      </button>
      <button class="icon-header-btn" title="Neuer Eintrag" on:click={onCreateClick}>
        <Icon name="plus" size={15}/>
      </button>
      <button class="icon-header-btn" title="Einstellungen" on:click={onSettingsClick}>
        <Icon name="settings" size={15}/>
      </button>
      <div class="view-toggle">
        <button class:active={viewMode === 'flat'} title="Listenansicht"
          on:click={() => viewMode = 'flat'}>
          <Icon name="list" size={14}/>
        </button>
        <button class:active={viewMode === 'tree'} title="Baumansicht"
          on:click={() => viewMode = 'tree'}>
          <Icon name="tree" size={14}/>
        </button>
        <button class:active={viewMode === 'compact'} title="Kompaktansicht"
          on:click={() => viewMode = 'compact'}>
          <Icon name="compact" size={14}/>
        </button>
      </div>
    </div>
  </div>

  <div class="search-wrap">
    <span class="search-icon"><Icon name="search" size={13}/></span>
    <input
      bind:this={searchEl}
      class="search"
      type="text"
      placeholder="Suchen…"
      bind:value={search}
      spellcheck="false"
      autocomplete="off"
      autofocus
    />
    {#if search}
      <button class="clear-btn" on:click={clearSearch} title="Leeren">
        <Icon name="x" size={10}/>
      </button>
    {/if}
  </div>

  <nav class="entry-list" bind:this={navEl}>
    {#each groups as group}
      <div class="group">

        {#if group.folder && viewMode !== 'compact'}
          <button
            class="folder-label"
            class:collapsible={viewMode === 'tree'}
            on:click={() => viewMode === 'tree' && toggleFolder(group.folder)}
            tabindex="-1"
          >
            {#if viewMode === 'tree'}
              <span class="chevron" class:open={!collapsed[group.folder]}>
                <Icon name="chevron-right" size={11} strokeWidth={2}/>
              </span>
            {/if}
            <span class="folder-name">{group.folder}</span>
            <span class="folder-count">{group.entries.length}</span>
          </button>
        {/if}

        {#if viewMode === 'flat' || viewMode === 'compact' || !group.folder || !collapsed[group.folder]}
          {#each group.entries as entry}
            {@const idx = visibleEntries.findIndex(e => e.path === entry.path)}
            <button
              class="entry-item"
              class:active={selected?.path === entry.path}
              class:focused={focusedIndex === idx && selected?.path !== entry.path}
              class:indented={viewMode === 'tree' && !!group.folder}
              class:compact={viewMode === 'compact'}
              data-idx={idx}
              tabindex="-1"
              title={entry.path}
              on:click={() => select(entry, idx)}
            >
              <span class="entry-name">{entry.name}</span>
              {#if viewMode === 'compact' && entry.folder}
                <span class="entry-folder-hint">{entry.folder}</span>
              {/if}
            </button>
          {/each}
        {/if}

      </div>
    {/each}

    {#if filtered.length === 0}
      <div class="empty">Keine Einträge</div>
    {/if}
  </nav>

</aside>

<style>
  aside {
    width: 260px;
    min-width: 220px;
    display: flex;
    flex-direction: column;
    background: var(--bg-sidebar);
    border-right: 1px solid var(--border);
    overflow: hidden;
    flex-shrink: 0;
    outline: none;
  }

  /* ── Header ── */
  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 14px 12px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .logo {
    display: flex;
    align-items: center;
    gap: 7px;
    color: var(--accent);
  }

  .logo-text {
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.04em;
    color: var(--text-1);
  }

  .icon-header-btn {
    width: 26px;
    height: 26px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 5px;
    color: var(--accent);
    transition: background 0.1s;
  }

  .icon-header-btn:hover { background: var(--bg-active); }
  .icon-header-btn.bw-btn { color: #6492b8; }
  .icon-header-btn.bw-btn:hover { background: rgba(100, 146, 184, 0.15); }
  .icon-header-btn.bw-btn.active { background: rgba(100, 146, 184, 0.22); color: #8fb6d6; }

  .header-right {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .view-toggle {
    display: flex;
    gap: 2px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: 5px;
    padding: 2px;
  }

  .view-toggle button {
    width: 26px;
    height: 22px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 3px;
    font-size: 14px;
    color: var(--text-3);
    transition: background 0.1s, color 0.1s;
  }

  .view-toggle button:hover {
    color: var(--text-2);
  }

  .view-toggle button.active {
    background: var(--bg-hover);
    color: var(--text-1);
  }

  /* ── Search ── */
  .search-wrap {
    position: relative;
    display: flex;
    align-items: center;
    padding: 10px 12px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .search-icon {
    position: absolute;
    left: 20px;
    color: var(--text-3);
    pointer-events: none;
    display: flex;
    align-items: center;
  }

  .search {
    width: 100%;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 6px 28px 6px 26px;
    outline: none;
    transition: border-color 0.15s;
  }

  .search:focus {
    border-color: var(--accent-dim);
  }

  .search::placeholder {
    color: var(--text-3);
  }

  .clear-btn {
    position: absolute;
    right: 18px;
    width: 18px;
    height: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
    font-size: 10px;
    color: var(--text-3);
    background: var(--bg-hover);
    transition: color 0.1s, background 0.1s;
  }

  .clear-btn:hover {
    color: var(--text-1);
    background: var(--border);
  }

  /* ── Entry list ── */
  .entry-list {
    flex: 1;
    overflow-y: auto;
    padding: 4px 0 8px;
  }

  .group {
    margin-bottom: 2px;
  }

  .folder-label {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    padding: 5px 14px 3px;
    text-align: left;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.09em;
    text-transform: uppercase;
    color: var(--text-3);
    transition: color 0.1s;
    user-select: none;
  }

  .folder-label.collapsible {
    cursor: pointer;
    color: var(--text-2);
  }

  .folder-label.collapsible:hover {
    color: var(--text-1);
  }

  .chevron {
    font-size: 13px;
    line-height: 1;
    display: inline-block;
    transform: rotate(0deg);
    transition: transform 0.15s;
    color: var(--text-3);
  }

  .chevron.open {
    transform: rotate(90deg);
  }

  .folder-name {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .folder-count {
    font-size: 10px;
    color: var(--text-3);
    background: var(--bg-card);
    border-radius: 8px;
    padding: 0 5px;
    min-width: 16px;
    text-align: center;
  }

  .entry-item {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    padding: 7px 14px;
    text-align: left;
    color: var(--text-2);
    font-size: 13px;
    transition: background 0.1s, color 0.1s;
    border-left: 2px solid transparent;
    overflow: hidden;
  }

  .entry-item.indented {
    padding-left: 28px;
  }

  .entry-item.compact {
    padding: 3px 12px;
    font-size: 12px;
  }

  .entry-folder-hint {
    font-size: 10px;
    color: var(--text-3);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    margin-left: auto;
    flex-shrink: 0;
    max-width: 80px;
  }

  .entry-item:hover {
    background: var(--bg-hover);
    color: var(--text-1);
  }

  .entry-item.focused {
    background: var(--bg-hover);
    color: var(--text-1);
    border-left-color: var(--border);
  }

  .entry-item.active {
    background: var(--bg-active);
    color: var(--accent);
    border-left-color: var(--accent);
  }

  .entry-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .empty {
    padding: 24px 14px;
    font-size: 13px;
    color: var(--text-3);
  }
</style>
