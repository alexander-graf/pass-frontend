<script>
  import { onMount } from 'svelte';
  import { GetEntries, GetEntry, GetFolders, DeleteEntry } from '../wailsjs/go/main/App.js';
  import Sidebar from './lib/Sidebar.svelte';
  import EntryView from './lib/EntryView.svelte';
  import EntryForm from './lib/EntryForm.svelte';
  import Generator from './lib/Generator.svelte';

  let entries = [];
  let folders = [];
  let selected = null;
  let detail = null;
  let loading = false;
  let formMode = null; // null | 'create' | 'edit' | 'generator'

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
</script>

<Sidebar
  {entries}
  {selected}
  onSelect={selectEntry}
  onCreateClick={openCreate}
  onGeneratorClick={openGenerator}
/>

{#if formMode === 'generator'}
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

<style>
  :global(#app) {
    display: flex;
    flex-direction: row;
    height: 100vh;
    overflow: hidden;
  }
</style>
