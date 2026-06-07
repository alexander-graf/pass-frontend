<script>
  import { createEventDispatcher, onMount } from 'svelte';
  import Icon from './Icon.svelte';
  import { GetAllFolders, GetSettings, SetIgnoredFolders } from '../../wailsjs/go/main/App.js';

  const dispatch = createEventDispatcher();

  let allFolders = [];
  let ignored = new Set();   // folders currently hidden
  let loading = true;
  let saving = false;
  let error = '';
  let search = '';

  onMount(async () => {
    try {
      const [folders, settings] = await Promise.all([GetAllFolders(), GetSettings()]);
      allFolders = folders ?? [];
      ignored = new Set((settings?.ignoredFolders) ?? []);
    } catch (e) {
      error = String(e);
    } finally {
      loading = false;
    }
  });

  $: filtered = search.trim()
    ? allFolders.filter(f => f.toLowerCase().includes(search.toLowerCase()))
    : allFolders;

  function toggle(folder) {
    if (ignored.has(folder)) ignored.delete(folder);
    else ignored.add(folder);
    ignored = new Set(ignored); // trigger reactivity
  }

  async function save() {
    saving = true;
    error = '';
    try {
      await SetIgnoredFolders([...ignored]);
      dispatch('save');
    } catch (e) {
      error = String(e);
    } finally {
      saving = false;
    }
  }
</script>

<div class="settings-panel">

  <div class="form-header">
    <button class="ghost-btn" on:click={() => dispatch('cancel')}>
      <Icon name="chevron-right" size={13} strokeWidth={2}/> Schließen
    </button>
    <span class="form-title">Einstellungen</span>
    <button class="save-btn" on:click={save} disabled={saving || loading}>
      {#if saving}Speichern…{:else}<Icon name="check" size={13}/> Speichern{/if}
    </button>
  </div>

  <div class="form-body">
    <div class="section">
      <div class="section-label">Ordner ausblenden</div>
      <p class="section-hint">
        Ausgeblendete Ordner verschwinden dauerhaft aus der Seitenleiste — die
        Einträge bleiben in pass erhalten. Ein Ordner blendet auch seine Unterordner aus.
      </p>

      {#if loading}
        <div class="empty">Lade…</div>
      {:else if error}
        <div class="error-box">{error}</div>
      {:else if allFolders.length === 0}
        <div class="empty">Keine Ordner vorhanden.</div>
      {:else}
        {#if allFolders.length > 8}
          <div class="search-wrap">
            <span class="search-icon"><Icon name="search" size={12}/></span>
            <input class="search" type="text" placeholder="Ordner suchen…"
              bind:value={search} spellcheck="false" autocomplete="off"/>
          </div>
        {/if}

        <div class="folder-list">
          {#each filtered as folder}
            <button class="folder-row" class:hidden-folder={ignored.has(folder)}
              on:click={() => toggle(folder)}
              title={ignored.has(folder) ? 'Wieder einblenden' : 'Ausblenden'}>
              <span class="folder-name">{folder}</span>
              <span class="toggle-icon">
                <Icon name={ignored.has(folder) ? 'eye-slash' : 'eye'} size={14}/>
              </span>
            </button>
          {/each}
          {#if filtered.length === 0}
            <div class="empty">Kein Treffer.</div>
          {/if}
        </div>

        {#if ignored.size > 0}
          <div class="count-hint">{ignored.size} Ordner ausgeblendet</div>
        {/if}
      {/if}
    </div>
  </div>
</div>

<style>
  .settings-panel {
    flex: 1;
    background: var(--bg-main);
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .form-header {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 14px 24px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .form-title {
    flex: 1;
    font-weight: 600;
    font-size: 14px;
    color: var(--text-2);
  }

  .ghost-btn {
    font-size: 13px;
    color: var(--text-2);
    padding: 5px 10px;
    border-radius: var(--radius);
    transition: background 0.1s, color 0.1s;
  }
  .ghost-btn:hover { background: var(--bg-hover); color: var(--text-1); }

  .save-btn {
    background: var(--accent);
    color: #fff;
    font-size: 13px;
    font-weight: 600;
    padding: 6px 16px;
    border-radius: var(--radius);
    transition: opacity 0.15s;
  }
  .save-btn:hover:not(:disabled) { opacity: 0.85; }
  .save-btn:disabled { opacity: 0.5; cursor: default; }

  .form-body {
    flex: 1;
    overflow-y: auto;
    padding: 24px 32px;
  }

  .section { display: flex; flex-direction: column; gap: 10px; max-width: 560px; }

  .section-label {
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    color: var(--text-2);
  }

  .section-hint {
    font-size: 12px;
    color: var(--text-3);
    line-height: 1.5;
    margin: 0 0 6px;
  }

  .search-wrap { position: relative; display: flex; align-items: center; margin-bottom: 4px; }
  .search-icon { position: absolute; left: 9px; color: var(--text-3); pointer-events: none; display: flex; }
  .search {
    width: 100%;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 6px 10px 6px 26px;
    font-size: 13px;
    outline: none;
    box-sizing: border-box;
  }
  .search:focus { border-color: var(--accent-dim); }

  .folder-list {
    display: flex;
    flex-direction: column;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
  }

  .folder-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 14px;
    text-align: left;
    border-bottom: 1px solid var(--border);
    transition: background 0.1s;
  }
  .folder-row:last-child { border-bottom: none; }
  .folder-row:hover { background: var(--bg-hover); }

  .folder-name {
    flex: 1;
    font-size: 13px;
    font-family: var(--font-mono);
    color: var(--text-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .folder-row.hidden-folder .folder-name {
    color: var(--text-3);
    text-decoration: line-through;
  }

  .toggle-icon { color: var(--text-3); display: flex; flex-shrink: 0; }
  .folder-row.hidden-folder .toggle-icon { color: var(--red); }
  .folder-row:hover .toggle-icon { color: var(--text-1); }

  .count-hint {
    font-size: 12px;
    color: var(--text-3);
    margin-top: 4px;
  }

  .empty {
    padding: 16px;
    font-size: 13px;
    color: var(--text-3);
  }

  .error-box {
    font-size: 13px;
    color: var(--red);
    background: rgba(248,81,73,0.08);
    border: 1px solid rgba(248,81,73,0.25);
    border-radius: var(--radius);
    padding: 10px 14px;
  }
</style>
