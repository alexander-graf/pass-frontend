<script>
  import { onMount } from 'svelte';
  import { GetEntries, GetEntry, GetFolders, DeleteEntry } from '../wailsjs/go/main/App.js';
  import Sidebar from './lib/Sidebar.svelte';
  import EntryView from './lib/EntryView.svelte';
  import EntryForm from './lib/EntryForm.svelte';
  import Generator from './lib/Generator.svelte';
  import VaultwardenPanel from './lib/VaultwardenPanel.svelte';
  import Settings from './lib/Settings.svelte';

  let entries = [];
  let folders = [];
  let selected = null;
  let detail = null;
  let loading = false;
  let formMode = null; // null | 'create' | 'edit' | 'generator' | 'settings'

  // Vaultwarden lives as a persistent side panel: mounted once on first open,
  // then only toggled visible/hidden so it never reloads when switching back.
  let vwOpened = false;
  let vwVisible = false;

  onMount(async () => {
    [entries, folders] = await Promise.all([GetEntries(), GetFolders()]);
  });

  async function selectEntry(entry) {
    if (selected?.path === entry.path && detail && !formMode) return;
    formMode = null;
    selected = entry;
    detail = null;
    loading = true;
    detail = await GetEntry(entry.path);
    loading = false;
  }

  async function handleSave({ detail: { path } }) {
    [entries, folders] = await Promise.all([GetEntries(), GetFolders()]);
    formMode = null;
    detail = null;
    const saved = entries.find(e => e.path === path);
    if (saved) selectEntry(saved);
  }

  async function handleDelete({ detail: { path } }) {
    await DeleteEntry(path);
    [entries, folders] = await Promise.all([GetEntries(), GetFolders()]);
    formMode = null;
    selected = null;
    detail = null;
  }

  function openCreate() {
    formMode = 'create';
    selected = null;
    detail = null;
  }

  function openEdit() {
    formMode = 'edit';
  }

  function openGenerator() {
    formMode = 'generator';
    selected = null;
    detail = null;
  }

  function openSettings() {
    formMode = 'settings';
    selected = null;
    detail = null;
  }

  async function handleSettingsSaved() {
    [entries, folders] = await Promise.all([GetEntries(), GetFolders()]);
    formMode = null;
  }

  function toggleVaultwarden() {
    if (!vwOpened) {
      vwOpened = true;
      vwVisible = true;
    } else {
      vwVisible = !vwVisible;
    }
  }

  async function handleImportedToPass() {
    [entries, folders] = await Promise.all([GetEntries(), GetFolders()]);
  }
</script>

<Sidebar
  {entries}
  {selected}
  onSelect={selectEntry}
  onCreateClick={openCreate}
  onGeneratorClick={openGenerator}
  onVaultwardenClick={toggleVaultwarden}
  onSettingsClick={openSettings}
  vaultwardenActive={vwVisible}
/>

<div class="main-col">
  {#if formMode === 'settings'}
    <Settings on:save={handleSettingsSaved} on:cancel={() => formMode = null} />
  {:else if formMode === 'generator'}
    <Generator on:close={() => formMode = null} />
  {:else if formMode === 'create' || formMode === 'edit'}
    <EntryForm
      mode={formMode}
      editPath={selected?.path ?? ''}
      {detail}
      {folders}
      existingPaths={entries.map(e => e.path)}
      on:save={handleSave}
      on:delete={handleDelete}
      on:cancel={() => formMode = null}
    />
  {:else}
    <EntryView {detail} {loading} onEdit={openEdit} selectedPath={selected?.path ?? ''} />
  {/if}
</div>

{#if vwOpened}
  <div class="vw-host" class:hidden={!vwVisible}>
    <VaultwardenPanel
      on:close={() => vwVisible = false}
      on:importedToPass={handleImportedToPass}
    />
  </div>
{/if}

<style>
  :global(#app) {
    display: flex;
    flex-direction: row;
    height: 100vh;
    overflow: hidden;
  }

  /* pass content column (entry view / form / generator) */
  .main-col {
    flex: 1 1 0;
    display: flex;
    min-width: 0;
  }

  /* Vaultwarden side panel. The 220px flex-basis matches the bw list column,
     so the bw *content* area ends up exactly as wide as the pass content. */
  .vw-host {
    flex: 1 1 220px;
    display: flex;
    min-width: 0;
    border-left: 1px solid var(--border);
  }

  .vw-host.hidden { display: none; }
</style>
