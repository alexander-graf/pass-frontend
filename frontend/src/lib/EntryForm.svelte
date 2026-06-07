<script>
  import { createEventDispatcher, tick } from 'svelte';
  import { SaveEntry } from '../../wailsjs/go/main/App.js';
  import Icon from './Icon.svelte';

  export let mode = 'create';   // 'create' | 'edit'
  export let editPath = '';     // full path when editing
  export let detail = null;     // EntryDetail when editing
  export let folders = [];      // existing folders for autocomplete
  export let existingPaths = []; // for duplicate check on create

  const dispatch = createEventDispatcher();

  const FIELD_SUGGESTIONS = [
    'type', 'login', 'username', 'url', 'email', 'otp',
    'host', 'port', 'user', 'notes', 'comment',
    'private-key', 'public-key', 'fingerprint', 'algorithm',
    'scopes', 'region', 'account', 'expires',
    'relying-party', 'credential-id',
  ];

  // ── form state ───────────────────────────────────────────
  let entryName = '';
  let entryFolder = '';
  let password = '';
  let showPassword = false;
  let fields = [];
  let saving = false;
  let confirmDelete = false;
  let error = '';

  // Populate from detail when editing
  $: {
    if (mode === 'edit' && detail) {
      const parts = editPath.split('/');
      entryName   = parts.pop();
      entryFolder = parts.join('/');
      password    = detail.password ?? '';
      fields      = detail.fields ? detail.fields.map(f => ({ ...f })) : [];
    } else if (mode === 'create') {
      entryName   = '';
      entryFolder = '';
      password    = '';
      fields      = [];
      confirmDelete = false;
    }
  }

  // ── computed path ─────────────────────────────────────────
  $: computedPath = entryFolder.trim()
    ? `${entryFolder.trim()}/${entryName.trim()}`
    : entryName.trim();

  $: pathExists = mode === 'create' && existingPaths.includes(computedPath);

  // ── actions ───────────────────────────────────────────────
  function addField() {
    fields = [...fields, { key: '', value: '' }];
    tick().then(() => {
      const inputs = document.querySelectorAll('.field-key-input');
      inputs[inputs.length - 1]?.focus();
    });
  }

  function removeField(i) {
    fields = fields.filter((_, idx) => idx !== i);
  }

  function updateField(i, prop, value) {
    fields = fields.map((f, idx) => idx === i ? { ...f, [prop]: value } : f);
  }

  async function save() {
    error = '';
    if (!entryName.trim()) { error = 'Name ist erforderlich.'; return; }
    if (!password)          { error = 'Passwort / Secret ist erforderlich.'; return; }
    if (pathExists)         { error = `Eintrag "${computedPath}" existiert bereits.`; return; }

    saving = true;
    try {
      await SaveEntry(computedPath, password, fields.filter(f => f.key.trim()));
      dispatch('save', { path: computedPath });
    } catch (e) {
      error = String(e);
    } finally {
      saving = false;
    }
  }

  function cancel() { dispatch('cancel'); }

  function handleDelete() {
    if (!confirmDelete) { confirmDelete = true; return; }
    dispatch('delete', { path: editPath });
  }
</script>

<div class="form-panel">

  <!-- Header -->
  <div class="form-header">
    <button class="ghost-btn" on:click={cancel}>
      <Icon name="chevron-right" size={13} strokeWidth={2}/> Abbrechen
    </button>
    <span class="form-title">{mode === 'edit' ? 'Eintrag bearbeiten' : 'Neuer Eintrag'}</span>
    <div class="header-actions">
      {#if mode === 'edit'}
        <button
          class="delete-btn"
          class:confirm={confirmDelete}
          on:click={handleDelete}
          on:blur={() => confirmDelete = false}
        >
          {#if confirmDelete}
            ⚠ Sicher?
          {:else}
            <Icon name="trash" size={13}/> Löschen
          {/if}
        </button>
      {/if}
      <button class="save-btn" on:click={save} disabled={saving}>
        {#if saving}Speichern…{:else}<Icon name="check" size={13}/> Speichern{/if}
      </button>
    </div>
  </div>

  <div class="form-body">

    <!-- Path -->
    <div class="section">
      <div class="field-row-2col">
        <div class="form-group">
          <label for="entry-name">Name</label>
          <input
            id="entry-name"
            class="form-input"
            type="text"
            placeholder="github-deploy"
            bind:value={entryName}
            spellcheck="false"
            autocomplete="off"
          />
        </div>
        <div class="form-group">
          <label for="entry-folder">Ordner <span class="optional">(optional)</span></label>
          <input
            id="entry-folder"
            class="form-input"
            type="text"
            placeholder="work/ssh"
            bind:value={entryFolder}
            spellcheck="false"
            autocomplete="off"
            list="folder-suggestions"
          />
          <datalist id="folder-suggestions">
            {#each folders as f}<option value={f} />{/each}
          </datalist>
        </div>
      </div>
      {#if computedPath}
        <div class="path-preview" class:conflict={pathExists}>
          {pathExists ? '⚠' : '→'} {computedPath}
        </div>
      {/if}
    </div>

    <div class="divider"></div>

    <!-- Password -->
    <div class="section">
      <div class="section-label"><Icon name="key" size={13}/> Passwort / Hauptgeheimnis</div>
      <div class="password-wrap">
        {#if showPassword}
          <input
            class="form-input mono"
            type="text"
            placeholder="Passwort, Token, Passphrase…"
            bind:value={password}
            spellcheck="false"
            autocomplete="off"
          />
        {:else}
          <input
            class="form-input mono"
            type="password"
            placeholder="Passwort, Token, Passphrase…"
            bind:value={password}
            spellcheck="false"
            autocomplete="off"
          />
        {/if}
        <button class="toggle-btn" on:click={() => showPassword = !showPassword}>
          <Icon name={showPassword ? 'eye-off' : 'eye'} size={13}/>
        </button>
      </div>
    </div>

    <div class="divider"></div>

    <!-- Fields -->
    <div class="section">
      <div class="section-label">Felder</div>

      {#each fields as field, i}
        <div class="field-row">
          <input
            class="form-input field-key-input"
            type="text"
            placeholder="Feldname"
            value={field.key}
            on:input={e => updateField(i, 'key', e.target.value)}
            list="key-suggestions"
            spellcheck="false"
            autocomplete="off"
          />
          <!-- Textarea for multi-line (private keys etc.), input otherwise -->
          {#if field.value.includes('\n')}
            <textarea
              class="form-input field-value-input mono"
              placeholder="Wert"
              value={field.value}
              on:input={e => updateField(i, 'value', e.target.value)}
              rows="4"
              spellcheck="false"
            ></textarea>
          {:else}
            <input
              class="form-input field-value-input"
              class:mono={field.key === 'private-key' || field.key === 'public-key' || field.key === 'fingerprint'}
              type="text"
              placeholder="Wert  (Enter für Mehrzeilig)"
              value={field.value}
              on:input={e => updateField(i, 'value', e.target.value)}
              on:keydown={e => {
                if (e.key === 'Enter') {
                  e.preventDefault();
                  updateField(i, 'value', field.value + '\n');
                }
              }}
              spellcheck="false"
              autocomplete="off"
            />
          {/if}
          <button class="remove-field-btn" title="Feld entfernen" on:click={() => removeField(i)}>
            <Icon name="x" size={11}/>
          </button>
        </div>
      {/each}

      <datalist id="key-suggestions">
        {#each FIELD_SUGGESTIONS as s}<option value={s} />{/each}
      </datalist>

      <button class="add-field-btn" on:click={addField}>
        <Icon name="plus" size={13}/> Feld hinzufügen
      </button>
    </div>

    {#if error}
      <div class="error-msg">{error}</div>
    {/if}

  </div>
</div>

<style>
  .form-panel {
    flex: 1;
    background: var(--bg-main);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  /* ── Header ── */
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

  .header-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .ghost-btn {
    font-size: 13px;
    color: var(--text-2);
    padding: 5px 10px;
    border-radius: var(--radius);
    transition: background 0.1s, color 0.1s;
  }

  .ghost-btn:hover {
    background: var(--bg-hover);
    color: var(--text-1);
  }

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

  .delete-btn {
    font-size: 13px;
    color: var(--text-3);
    padding: 5px 10px;
    border-radius: var(--radius);
    transition: background 0.1s, color 0.1s;
  }

  .delete-btn:hover, .delete-btn.confirm {
    background: rgba(248, 81, 73, 0.15);
    color: var(--red);
  }

  /* ── Body ── */
  .form-body {
    flex: 1;
    overflow-y: auto;
    padding: 24px 32px;
    display: flex;
    flex-direction: column;
    gap: 0;
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 4px 0 20px;
  }

  .section-label {
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    color: var(--text-2);
    margin-bottom: 2px;
  }

  .divider {
    height: 1px;
    background: var(--border);
    margin-bottom: 20px;
  }

  /* ── Inputs ── */
  .form-group {
    display: flex;
    flex-direction: column;
    gap: 5px;
    flex: 1;
  }

  label {
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--text-2);
  }

  .optional {
    font-weight: 400;
    text-transform: none;
    letter-spacing: 0;
    color: var(--text-3);
  }

  .form-input {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 8px 11px;
    font-size: 13px;
    font-family: var(--font);
    outline: none;
    transition: border-color 0.15s;
    width: 100%;
    box-sizing: border-box;
  }

  .form-input:focus {
    border-color: var(--accent-dim);
  }

  .form-input::placeholder {
    color: var(--text-3);
  }

  .form-input.mono {
    font-family: var(--font-mono);
    font-size: 12px;
  }

  textarea.form-input {
    resize: vertical;
    line-height: 1.5;
    min-height: 80px;
  }

  .field-row-2col {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }

  /* ── Path preview ── */
  .path-preview {
    font-size: 12px;
    color: var(--text-3);
    font-family: var(--font-mono);
    padding: 3px 0 0 2px;
  }

  .path-preview.conflict {
    color: var(--red);
  }

  /* ── Password ── */
  .password-wrap {
    position: relative;
    display: flex;
  }

  .password-wrap .form-input {
    padding-right: 40px;
  }

  .toggle-btn {
    position: absolute;
    right: 8px;
    top: 50%;
    transform: translateY(-50%);
    width: 28px;
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    border-radius: 4px;
    color: var(--text-2);
    transition: background 0.1s;
  }

  .toggle-btn:hover {
    background: var(--bg-hover);
  }

  /* ── Dynamic fields ── */
  .field-row {
    display: grid;
    grid-template-columns: 160px 1fr 28px;
    gap: 8px;
    align-items: start;
  }

  .field-key-input {
    font-size: 12px;
  }

  .field-value-input {
    width: 100%;
  }

  .remove-field-btn {
    width: 28px;
    height: 34px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 11px;
    color: var(--text-3);
    border-radius: 4px;
    transition: background 0.1s, color 0.1s;
    flex-shrink: 0;
    margin-top: 1px;
  }

  .remove-field-btn:hover {
    background: rgba(248, 81, 73, 0.15);
    color: var(--red);
  }

  .add-field-btn {
    align-self: flex-start;
    font-size: 13px;
    color: var(--accent);
    padding: 6px 0;
    transition: opacity 0.15s;
    margin-top: 4px;
  }

  .add-field-btn:hover { opacity: 0.75; }

  /* ── Error ── */
  .error-msg {
    color: var(--red);
    font-size: 13px;
    background: rgba(248, 81, 73, 0.08);
    border: 1px solid rgba(248, 81, 73, 0.3);
    border-radius: var(--radius);
    padding: 10px 14px;
    margin-top: 8px;
  }
</style>
