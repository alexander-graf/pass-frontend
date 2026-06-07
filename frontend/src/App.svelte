<script>
  import { onMount } from 'svelte';
  import { GetEntries, GetEntry } from '../wailsjs/go/main/App.js';
  import Sidebar from './lib/Sidebar.svelte';
  import EntryView from './lib/EntryView.svelte';

  let entries = [];
  let selected = null;
  let detail = null;
  let loading = false;

  onMount(async () => {
    entries = await GetEntries();
  });

  async function selectEntry(entry) {
    if (selected?.path === entry.path && detail) return;
    selected = entry;
    detail = null;
    loading = true;
    detail = await GetEntry(entry.path);
    loading = false;
  }
</script>

<Sidebar {entries} {selected} onSelect={selectEntry} />
<EntryView {detail} {loading} />

<style>
  :global(#app) {
    display: flex;
    flex-direction: row;
    height: 100vh;
    overflow: hidden;
  }
</style>
