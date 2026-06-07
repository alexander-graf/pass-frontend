<script>
  import { createEventDispatcher, tick, onMount } from 'svelte';
  import Icon from './Icon.svelte';
  import { BwCreateItem, BwUpdateItem, BwDeleteItem } from '../../wailsjs/go/main/App.js';

  export let mode = 'create';   // 'create' | 'edit'
  export let item = null;        // BwItem for edit mode
  export let folders = [];       // existing folder names for autocomplete

  const dispatch = createEventDispatcher();
  let nameInput;

  onMount(() => {
    // WebKit on Linux needs a small delay before focus works in dynamic components
    setTimeout(() => nameInput?.focus(), 80);
  });

  // ── form state ───────────────────────────────────────────
  let name        = '';
  let folderName  = '';
  let itemType    = 1;   // 1=login, 2=note
  let password    = '';
  let showPw      = false;
  let username    = '';
  let urls        = [''];
  let totp        = '';
  let fields      = [];  // [{name, value, type}]
  let notes       = '';
  let saving      = false;
  let confirmDel  = false;
  let error       = '';

  // Populate state from props exactly ONCE per item/mode. Guarding on a key
  // prevents the reactive block from re-running on every keystroke and wiping
  // what the user just typed.
  let syncedKey = null;
  $: syncFromProps(mode === 'edit' ? (item?.id ?? '__noitem__') : '__create__');

  function syncFromProps(key) {
    if (key === syncedKey) return;
    syncedKey = key;
    if (mode === 'edit' && item) {
      name       = item.name ?? '';
      folderName = item.folder ?? '';
      itemType   = item.type ?? 1;
      password   = item.login?.password ?? '';
      username   = item.login?.username ?? '';
      urls       = item.login?.uris?.map(u => u.uri).filter(Boolean) ?? [''];
      if (urls.length === 0) urls = [''];
      totp       = item.login?.totp ?? '';
      fields     = item.fields ? item.fields.map(f => ({ ...f })) : [];
      notes      = item.notes ?? '';
    } else {
      name = ''; folderName = ''; itemType = 1; password = '';
      username = ''; urls = ['']; totp = ''; fields = []; notes = '';
    }
    showPw = false; confirmDel = false; error = '';
  }

  function addUrl() { urls = [...urls, '']; }
  function removeUrl(i) { urls = urls.filter((_, idx) => idx !== i); if (!urls.length) urls = ['']; }
  function updateUrl(i, v) { urls = urls.map((u, idx) => idx === i ? v : u); }

  function addField() {
    fields = [...fields, { name: '', value: '', type: 0 }];
    tick().then(() => {
      const inputs = document.querySelectorAll('.bw-field-name');
      inputs[inputs.length - 1]?.focus();
    });
  }
  function removeField(i) { fields = fields.filter((_, idx) => idx !== i); }
  function updateField(i, key, val) { fields = fields.map((f, idx) => idx === i ? { ...f, [key]: val } : f); }

  async function save() {
    error = '';
    if (!name.trim()) { error = 'Name ist erforderlich.'; return; }
    if (itemType === 1 && !password) { error = 'Passwort ist erforderlich.'; return; }

    saving = true;
    const input = {
      name: name.trim(),
      folderName: folderName.trim(),
      password,
      username: username.trim(),
      urls: urls.filter(u => u.trim()),
      totp: totp.trim(),
      fields: fields.filter(f => f.name.trim()),
      notes: notes.trim(),
      type: itemType,
    };

    const r = mode === 'edit'
      ? await BwUpdateItem(item.id, input)
      : await BwCreateItem(input);

    saving = false;
    if (!r.ok) { error = r.error; return; }
    dispatch('save');
  }

  async function doDelete() {
    if (!confirmDel) { confirmDel = true; return; }
    saving = true;
    const r = await BwDeleteItem(item.id);
    saving = false;
    if (!r.ok) { error = r.error; confirmDel = false; return; }
    dispatch('delete');
  }
</script>

<div class="bw-form">

  <!-- Header -->
  <div class="form-header">
    <button class="ghost-btn" on:click={() => dispatch('cancel')}>
      <Icon name="chevron-right" size={13} strokeWidth={2}/> Abbrechen
    </button>
    <span class="form-title">{mode === 'edit' ? 'Eintrag bearbeiten' : 'Neuer Eintrag'}</span>
    <div class="header-actions">
      {#if mode === 'edit'}
        <button
          class="del-btn"
          class:confirm={confirmDel}
          on:click={doDelete}
          on:blur={() => confirmDel = false}
          disabled={saving}
        >
          {confirmDel ? '⚠ Sicher?' : ''}<Icon name="trash" size={13}/> {confirmDel ? '' : 'Löschen'}
        </button>
      {/if}
      <button class="save-btn" on:click={save} disabled={saving}>
        {#if saving}Speichern…{:else}<Icon name="check" size={13}/> Speichern{/if}
      </button>
    </div>
  </div>

  <div class="form-body">

    <!-- Name + Folder -->
    <div class="section">
      <div class="two-col">
        <div class="form-group">
          <label>Name</label>
          <input class="finput" type="text" bind:value={name}
            bind:this={nameInput}
            placeholder="GitHub" spellcheck="false" autocomplete="off"/>
        </div>
        <div class="form-group">
          <label>Ordner <span class="opt">(optional)</span></label>
          <input class="finput" type="text" bind:value={folderName}
            placeholder="work" spellcheck="false" autocomplete="off"
            list="bw-folder-list"/>
          <datalist id="bw-folder-list">
            {#each folders as f}<option value={f.name}/>{/each}
          </datalist>
        </div>
      </div>
    </div>

    <!-- Type -->
    <div class="section">
      <label class="section-label">Typ</label>
      <div class="type-row">
        <button class="type-pill" class:active={itemType === 1} on:click={() => itemType = 1}>
          <Icon name="key" size={13}/> Login
        </button>
        <button class="type-pill" class:active={itemType === 2} on:click={() => itemType = 2}>
          Notiz
        </button>
      </div>
    </div>

    <div class="divider"></div>

    {#if itemType === 1}
      <!-- Password -->
      <div class="section">
        <label class="section-label"><Icon name="key" size={12}/> Passwort</label>
        <div class="pw-wrap">
          {#if showPw}
            <input class="finput mono" type="text" bind:value={password}
              spellcheck="false" autocomplete="off" placeholder="Passwort / Secret"/>
          {:else}
            <input class="finput mono" type="password" bind:value={password}
              spellcheck="false" autocomplete="new-password" placeholder="Passwort / Secret"/>
          {/if}
          <button class="toggle-btn" on:click={() => showPw = !showPw}>
            <Icon name={showPw ? 'eye-off' : 'eye'} size={13}/>
          </button>
        </div>
      </div>

      <!-- Username -->
      <div class="section">
        <label class="section-label">Benutzername</label>
        <input class="finput" type="text" bind:value={username}
          placeholder="user@example.com" spellcheck="false" autocomplete="off"/>
      </div>

      <!-- URLs -->
      <div class="section">
        <label class="section-label">URLs</label>
        {#each urls as url, i}
          <div class="url-row">
            <input class="finput" type="url" value={url}
              placeholder="https://example.com"
              on:input={e => updateUrl(i, e.target.value)}
              spellcheck="false" autocomplete="off"/>
            {#if urls.length > 1}
              <button class="remove-btn" on:click={() => removeUrl(i)}>
                <Icon name="x" size={11}/>
              </button>
            {/if}
          </div>
        {/each}
        <button class="add-link" on:click={addUrl}>
          <Icon name="plus" size={12}/> URL hinzufügen
        </button>
      </div>

      <!-- TOTP -->
      <div class="section">
        <label class="section-label">TOTP-Secret <span class="opt">(optional)</span></label>
        <input class="finput mono" type="text" bind:value={totp}
          placeholder="JBSWY3DPEHPK3PXP" spellcheck="false" autocomplete="off"/>
      </div>

      <div class="divider"></div>
    {/if}

    <!-- Custom fields -->
    <div class="section">
      <label class="section-label">Felder</label>
      {#each fields as field, i}
        <div class="field-row">
          <input class="finput bw-field-name" type="text"
            placeholder="Feldname" value={field.name}
            on:input={e => updateField(i, 'name', e.target.value)}
            spellcheck="false" autocomplete="off"/>
          <input class="finput" type="text"
            placeholder="Wert" value={field.value}
            on:input={e => updateField(i, 'value', e.target.value)}
            spellcheck="false" autocomplete="off"/>
          <button class="remove-btn" on:click={() => removeField(i)}>
            <Icon name="x" size={11}/>
          </button>
        </div>
      {/each}
      <button class="add-link" on:click={addField}>
        <Icon name="plus" size={12}/> Feld hinzufügen
      </button>
    </div>

    <div class="divider"></div>

    <!-- Notes -->
    <div class="section">
      <label class="section-label">Notizen</label>
      <textarea class="finput" rows="4" bind:value={notes}
        placeholder="Notizen…" spellcheck="false"></textarea>
    </div>

    {#if error}
      <div class="error-box">{error}</div>
    {/if}

  </div>
</div>

<style>
  .bw-form {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .form-header {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 20px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .form-title {
    flex: 1;
    font-size: 14px;
    font-weight: 600;
    color: var(--text-2);
  }

  .header-actions { display: flex; gap: 8px; }

  .ghost-btn {
    font-size: 13px;
    color: var(--text-2);
    padding: 5px 10px;
    border-radius: var(--radius);
    transition: background 0.1s, color 0.1s;
  }
  .ghost-btn:hover { background: var(--bg-hover); color: var(--text-1); }

  .save-btn {
    background: #6492b8;
    color: #fff;
    font-size: 13px;
    font-weight: 600;
    padding: 6px 16px;
    border-radius: var(--radius);
    transition: opacity 0.15s;
  }
  .save-btn:hover:not(:disabled) { opacity: 0.85; }
  .save-btn:disabled { opacity: 0.5; }

  .del-btn {
    font-size: 13px;
    color: var(--text-3);
    padding: 5px 10px;
    border-radius: var(--radius);
    transition: background 0.1s, color 0.1s;
  }
  .del-btn:hover, .del-btn.confirm {
    background: rgba(248,81,73,0.12);
    color: var(--red);
  }

  .form-body {
    flex: 1;
    overflow-y: auto;
    padding: 20px 28px;
    display: flex;
    flex-direction: column;
    gap: 0;
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding-bottom: 16px;
  }

  .section-label {
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--text-3);
  }

  .divider {
    height: 1px;
    background: var(--border);
    margin-bottom: 16px;
  }

  .two-col {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .form-group label {
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    color: var(--text-3);
  }

  .opt {
    font-weight: 400;
    text-transform: none;
    letter-spacing: 0;
    color: var(--text-3);
  }

  .finput {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 7px 10px;
    font-size: 13px;
    font-family: var(--font);
    outline: none;
    width: 100%;
    box-sizing: border-box;
    transition: border-color 0.15s;
  }
  .finput:focus { border-color: var(--accent-dim); }
  .finput::placeholder { color: var(--text-3); }
  .finput.mono { font-family: var(--font-mono); font-size: 12px; }
  textarea.finput { resize: vertical; line-height: 1.5; min-height: 72px; }

  .type-row { display: flex; gap: 8px; }

  .type-pill {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 5px 14px;
    border-radius: 20px;
    font-size: 12px;
    color: var(--text-2);
    background: var(--bg-card);
    border: 1px solid var(--border);
    transition: all 0.1s;
  }
  .type-pill.active {
    background: #6492b8;
    color: #fff;
    border-color: #6492b8;
  }

  .pw-wrap { position: relative; }
  .pw-wrap .finput { padding-right: 38px; }
  .toggle-btn {
    position: absolute; right: 8px; top: 50%;
    transform: translateY(-50%);
    width: 26px; height: 26px;
    display: flex; align-items: center; justify-content: center;
    border-radius: 4px; color: var(--text-2);
    transition: background 0.1s;
  }
  .toggle-btn:hover { background: var(--bg-hover); }

  .url-row {
    display: flex;
    gap: 6px;
    align-items: center;
  }

  .remove-btn {
    width: 28px; height: 28px; flex-shrink: 0;
    display: flex; align-items: center; justify-content: center;
    border-radius: 4px; color: var(--text-3);
    transition: background 0.1s, color 0.1s;
  }
  .remove-btn:hover { background: rgba(248,81,73,0.12); color: var(--red); }

  .add-link {
    align-self: flex-start;
    font-size: 12px;
    color: #6492b8;
    padding: 4px 0;
    transition: opacity 0.15s;
  }
  .add-link:hover { opacity: 0.75; }

  .field-row {
    display: grid;
    grid-template-columns: 140px 1fr 28px;
    gap: 6px;
    align-items: center;
  }

  .error-box {
    font-size: 13px;
    color: var(--red);
    background: rgba(248,81,73,0.08);
    border: 1px solid rgba(248,81,73,0.25);
    border-radius: var(--radius);
    padding: 10px 14px;
    margin-top: 4px;
  }
</style>
