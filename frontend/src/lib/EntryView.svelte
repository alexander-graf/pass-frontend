<script>
  import { CopyToClipboard, OpenURL, SaveEntry } from '../../wailsjs/go/main/App.js';
  import Icon from './Icon.svelte';
  import ContextMenu from './ContextMenu.svelte';

  export let detail = null;
  export let loading = false;
  export let onEdit = null;
  export let selectedPath = '';

  let showPassword = false;
  let copiedKey = null;
  let expandedFields = {};
  let editingIndex = null;  // index in otherFields being inline-edited
  let editingValue = '';

  // Context menu state
  let ctxVisible = false;
  let ctxX = 0, ctxY = 0;
  let ctxItems = [];

  $: if (detail) { showPassword = false; expandedFields = {}; editingIndex = null; }

  $: typeField   = detail?.fields?.find(f => f.key.toLowerCase() === 'type');
  $: otherFields = detail?.fields?.filter(f => f.key.toLowerCase() !== 'type') ?? [];

  // ── Copy ─────────────────────────────────────────────────
  function copy(value, key) {
    CopyToClipboard(value);
    copiedKey = key;
    setTimeout(() => copiedKey = null, 1500);
  }

  // ── Expand ───────────────────────────────────────────────
  function toggleExpand(key) {
    expandedFields = { ...expandedFields, [key]: !expandedFields[key] };
  }

  // ── Inline edit (double-click) ────────────────────────────
  function startEdit(i) {
    editingIndex = i;
    editingValue = otherFields[i].value;
  }

  async function commitEdit(i) {
    if (editingIndex === null) return;
    editingIndex = null;
    const field = otherFields[i];
    if (editingValue === field.value) return;

    // Patch field in detail.fields (type field may be at different index)
    const globalIdx = detail.fields.findIndex(
      (f, fi) => f === otherFields[i]
    );
    if (globalIdx < 0) return;
    detail.fields[globalIdx].value = editingValue;
    detail = { ...detail }; // trigger reactivity

    await SaveEntry(selectedPath, detail.password, detail.fields);
  }

  function onEditKeydown(e, i) {
    if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); commitEdit(i); }
    if (e.key === 'Escape') { editingIndex = null; }
  }

  // ── Right-click context menu ──────────────────────────────
  function showCtx(e, field, i, isPassword = false) {
    e.preventDefault();
    ctxX = e.clientX;
    ctxY = e.clientY;

    const key = isPassword ? 'password' : `field-${i}`;
    const value = isPassword ? detail.password : field.value;
    const isNote = !isPassword && (field.key === 'note' || field.key === 'notes');
    const isUrl  = !isPassword && isURL(field.value);

    ctxItems = [
      { label: 'Kopieren',              icon: 'copy',          action: { type: 'copy', value, key } },
      isUrl  && { label: 'Im Browser öffnen', icon: 'external-link', action: { type: 'open', value } },
      isNote && { label: 'Bearbeiten',        icon: 'pencil',        action: { type: 'edit', i } },
      'separator',
      { label: 'Eintrag bearbeiten', icon: 'pencil', action: { type: 'editEntry' } },
    ].filter(Boolean);

    ctxVisible = true;
  }

  function handleCtxAction({ detail: action }) {
    ctxVisible = false;
    if (action.type === 'copy')       copy(action.value, action.key);
    else if (action.type === 'open')  OpenURL(action.value);
    else if (action.type === 'edit')  startEdit(action.i);
    else if (action.type === 'editEntry' && onEdit) onEdit();
  }

  // ── Helpers ───────────────────────────────────────────────
  const LONG_THRESHOLD = 72;

  function isURL(v)       { return /^https?:\/\//i.test(v?.trim()); }
  function isMultiline(v) { return v?.includes('\n'); }

  function isMono(key) {
    const k = key.toLowerCase();
    return k === 'otp' || k === 'totp'
      || k === 'public-key' || k === 'pubkey'
      || k === 'fingerprint' || k === 'credential-id';
  }

  function fieldIcon(key) {
    const k = key.toLowerCase();
    if (k === 'login' || k === 'username' || k === 'user') return 'user';
    if (k === 'url' || k === 'website' || k === 'link')    return 'external-link';
    if (k === 'otp' || k === 'totp')                        return 'timer';
    if (k === 'public-key' || k === 'pubkey')               return 'key';
    if (k === 'private-key')                                return 'lock';
    return null; // no icon
  }
</script>

{#if ctxVisible}
  <ContextMenu
    x={ctxX} y={ctxY}
    items={ctxItems}
    on:action={handleCtxAction}
    on:close={() => ctxVisible = false}
  />
{/if}

<main>
  {#if loading}
    <div class="center-msg"><div class="spinner"></div></div>

  {:else if !detail}
    <div class="center-msg">
      <div class="empty-lock"><Icon name="lock" size={40} strokeWidth={1}/></div>
      <div class="empty-text">Eintrag auswählen</div>
    </div>

  {:else if detail.error}
    <div class="center-msg">
      <div class="empty-text error">{detail.error}</div>
    </div>

  {:else}
    <div class="entry-header">
      <div class="entry-title-row">
        <h1 class="entry-title">{detail.name}</h1>
        {#if typeField}
          <span class="type-badge">{typeField.value}</span>
        {/if}
        <div class="entry-header-actions">
          {#if onEdit}
            <button class="header-action-btn" on:click={onEdit} title="Bearbeiten">
              <Icon name="pencil" size={13}/> Bearbeiten
            </button>
          {/if}
        </div>
      </div>
    </div>

    <div class="fields">

      <!-- Password row -->
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="field-row password-row"
        on:contextmenu={e => showCtx(e, null, -1, true)}
      >
        <span class="field-icon-wrap"><Icon name="key" size={13} strokeWidth={1.5}/></span>
        <span class="field-key">Passwort</span>
        <span class="field-value mono">
          {showPassword ? detail.password : '•'.repeat(Math.min(detail.password.length, 24))}
        </span>
        <div class="field-actions">
          <button class="icon-btn" title={showPassword ? 'Verbergen' : 'Anzeigen'}
            on:click={() => showPassword = !showPassword}>
            <Icon name={showPassword ? 'eye-off' : 'eye'} size={13}/>
          </button>
          <button class="icon-btn copy-btn" class:copied={copiedKey === 'password'}
            title="Kopieren" on:click={() => copy(detail.password, 'password')}>
            <Icon name={copiedKey === 'password' ? 'check' : 'copy'} size={13}/>
          </button>
        </div>
      </div>

      {#if otherFields.length > 0}
        <div class="divider"></div>

        {#each otherFields as field, i}
          {@const multi = isMultiline(field.value)}
          {@const isLong = !multi && field.value.length > LONG_THRESHOLD}
          {@const expanded = !!expandedFields[`f${i}`]}
          {@const isNote = field.key === 'note' || field.key === 'notes'}
          {@const ficon = fieldIcon(field.key)}

          {#if multi}
            <!-- Multi-line block (private key, certificate, …) -->
            <!-- svelte-ignore a11y-no-static-element-interactions -->
            <div class="field-block" on:contextmenu={e => showCtx(e, field, i)}>
              <div class="field-block-header">
                <span class="field-icon-wrap">
                  {#if ficon}<Icon name={ficon} size={13}/>{:else}<span class="field-dot">·</span>{/if}
                </span>
                <span class="field-key">{field.key}</span>
                <button class="icon-btn copy-btn" class:copied={copiedKey === `f${i}`}
                  title="Kopieren" on:click={() => copy(field.value, `f${i}`)}>
                  <Icon name={copiedKey === `f${i}` ? 'check' : 'copy'} size={13}/>
                </button>
              </div>
              <pre class="field-code">{field.value}</pre>
            </div>

          {:else}
            <!-- Single-line field row -->
            <!-- svelte-ignore a11y-no-static-element-interactions -->
            <div class="field-row" class:long={isLong}
              on:contextmenu={e => showCtx(e, field, i)}
              on:dblclick={() => isNote && startEdit(i)}
            >
              <span class="field-icon-wrap">
                {#if ficon}<Icon name={ficon} size={13}/>{:else}<span class="field-dot">·</span>{/if}
              </span>
              <span class="field-key">{field.key}</span>

              {#if editingIndex === i}
                <!-- Inline textarea for notes -->
                <textarea
                  class="inline-edit"
                  bind:value={editingValue}
                  on:blur={() => commitEdit(i)}
                  on:keydown={e => onEditKeydown(e, i)}
                  rows="3"
                  autofocus
                ></textarea>
              {:else if isURL(field.value)}
                <button class="field-value url-value"
                  on:click={() => OpenURL(field.value)} title="Im Browser öffnen">
                  {field.value}
                </button>
              {:else}
                <span class="field-value"
                  class:mono={isMono(field.key)}
                  class:wrapped={isLong}
                  class:collapsed={isLong && !expanded}
                  title={isNote ? 'Doppelklick zum Bearbeiten' : ''}
                >
                  {field.value}
                </span>
              {/if}

              {#if editingIndex !== i}
                <div class="field-actions">
                  {#if isLong}
                    <button class="icon-btn" on:click={() => toggleExpand(`f${i}`)}>
                      <Icon name={expanded ? 'chevron-up' : 'chevron-down'} size={12}/>
                    </button>
                  {/if}
                  <button class="icon-btn copy-btn"
                    class:copied={copiedKey === `f${i}`}
                    title="Kopieren"
                    on:click={() => copy(field.value, `f${i}`)}>
                    <Icon name={copiedKey === `f${i}` ? 'check' : 'copy'} size={13}/>
                  </button>
                </div>
              {/if}
            </div>
          {/if}
        {/each}
      {/if}

    </div>
  {/if}
</main>

<style>
  main {
    flex: 1;
    background: var(--bg-main);
    overflow-y: auto;
    display: flex;
    flex-direction: column;
  }

  .center-msg {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 12px;
  }

  .empty-lock { color: var(--text-3); opacity: 0.5; }
  .empty-text { font-size: 14px; color: var(--text-3); }
  .empty-text.error {
    color: var(--red); max-width: 420px; text-align: center;
    font-family: var(--font-mono); font-size: 12px;
  }

  /* ── Header ── */
  .entry-header {
    padding: 28px 36px 0;
    border-bottom: 1px solid var(--border);
  }

  .entry-title-row {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 20px;
    flex-wrap: wrap;
  }

  .entry-title {
    margin: 0;
    font-size: 22px;
    font-weight: 600;
    color: var(--text-1);
    letter-spacing: -0.01em;
  }

  .type-badge {
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--accent);
    background: var(--bg-active);
    border: 1px solid var(--accent-dim);
    border-radius: 20px;
    padding: 2px 10px;
  }

  .entry-header-actions { margin-left: auto; }

  .header-action-btn {
    display: flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    color: var(--text-3);
    padding: 4px 10px;
    border-radius: var(--radius);
    border: 1px solid var(--border);
    transition: color 0.1s, border-color 0.1s, background 0.1s;
  }

  .header-action-btn:hover {
    color: var(--text-1);
    border-color: var(--text-2);
    background: var(--bg-card);
  }

  /* ── Fields ── */
  .fields {
    padding: 20px 36px 36px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .divider { height: 1px; background: var(--border); margin: 8px 0; }

  .field-row {
    display: grid;
    grid-template-columns: 22px 140px 1fr auto;
    align-items: center;
    gap: 12px;
    padding: 9px 14px;
    border-radius: var(--radius);
    transition: background 0.1s;
    cursor: default;
  }

  .field-row.long { align-items: start; }
  .field-row.long .field-icon-wrap,
  .field-row.long .field-key { padding-top: 2px; }

  .field-row:hover { background: var(--bg-card); }

  .password-row {
    background: var(--bg-card);
    border: 1px solid var(--border);
  }
  .password-row:hover { background: var(--bg-hover); }

  .field-icon-wrap {
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-3);
  }

  .field-dot {
    font-size: 18px;
    color: var(--text-3);
    line-height: 1;
  }

  .field-key {
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--text-2);
    white-space: nowrap;
  }

  .field-value {
    color: var(--text-1);
    font-size: 14px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .field-value.mono   { font-family: var(--font-mono); font-size: 12px; letter-spacing: 0.03em; }
  .field-value.wrapped { white-space: pre-wrap; word-break: break-all; font-size: 13px; }
  .field-value.collapsed {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    white-space: normal;
  }

  .url-value {
    color: var(--accent);
    font-size: 14px;
    text-align: left;
    text-decoration: underline;
    text-underline-offset: 2px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    background: none;
    border: none;
    padding: 0;
    font-family: var(--font);
    cursor: pointer;
  }
  .url-value:hover { opacity: 0.8; }

  /* ── Inline edit ── */
  .inline-edit {
    font-family: var(--font);
    font-size: 13px;
    background: var(--bg-app);
    border: 1px solid var(--accent-dim);
    border-radius: 4px;
    color: var(--text-1);
    padding: 5px 8px;
    resize: vertical;
    outline: none;
    line-height: 1.5;
    grid-column: 3 / 5;
  }

  /* ── Field actions ── */
  .field-actions {
    display: flex;
    gap: 2px;
    opacity: 0;
    transition: opacity 0.15s;
    align-self: start;
    padding-top: 1px;
  }

  .field-row:hover .field-actions { opacity: 1; }

  .icon-btn {
    width: 28px;
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 4px;
    color: var(--text-2);
    transition: background 0.1s, color 0.1s;
  }

  .icon-btn:hover { background: var(--bg-hover); color: var(--text-1); }
  .copy-btn.copied { color: var(--green); }

  /* ── Multi-line block ── */
  .field-block {
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
    margin: 4px 0;
  }

  .field-block-header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 14px;
    background: var(--bg-card);
    border-bottom: 1px solid var(--border);
  }

  .field-block-header .field-key { flex: 1; }
  .field-block-header .copy-btn { opacity: 0; transition: opacity 0.15s; }
  .field-block:hover .copy-btn { opacity: 1; }

  .field-code {
    margin: 0;
    padding: 12px 14px;
    font-family: var(--font-mono);
    font-size: 11px;
    line-height: 1.6;
    color: var(--text-2);
    background: var(--bg-app);
    overflow-x: auto;
    white-space: pre;
    max-height: 180px;
    overflow-y: auto;
  }

  /* ── Spinner ── */
  .spinner {
    width: 24px; height: 24px;
    border: 2px solid var(--border);
    border-top-color: var(--accent);
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
  }

  @keyframes spin { to { transform: rotate(360deg); } }
</style>
