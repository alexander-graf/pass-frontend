<script>
  import { onMount, createEventDispatcher, tick } from 'svelte';
  import Icon from './Icon.svelte';
  import {
    BwGetStatus, BwLogin, BwUnlock, BwLock,
    BwSync, BwListItems, BwCopyToPass, BwSuggestPath, BwGetFolders
  } from '../../wailsjs/go/main/App.js';
  import BwItemForm from './BwItemForm.svelte';
  import { CopyToClipboard, OpenURL } from '../../wailsjs/go/main/App.js';

  const dispatch = createEventDispatcher();

  // ── State machine ─────────────────────────────────────────
  // 'checking' | 'unauthenticated' | 'locked' | 'unlocked' | 'error'
  let statusState  = 'checking';
  let userEmail    = '';
  let serverUrl    = '';
  let statusError  = '';
  let lastSync     = '';

  // ── Auth forms ────────────────────────────────────────────
  let loginServer    = '';
  let loginEmail     = '';
  let loginPassword  = '';
  let unlockPassword = '';
  let authLoading    = false;
  let authError      = '';
  let pwInput; // bind for focus()

  // ── Item list ─────────────────────────────────────────────
  let items      = [];
  let listError  = '';
  let search     = '';
  let typeFilter = 0;    // 0=all, 1=login, 2=note
  let selected   = null;
  let listLoading = false;

  // ── Copy form ─────────────────────────────────────────────
  let copyPath   = '';
  let copyLoading = false;
  let copyOk     = false;
  let copyError  = '';

  // ── CRUD form ─────────────────────────────────────────────
  let formMode  = null;   // null | 'create' | 'edit'
  let folders   = [];

  // ── Misc ──────────────────────────────────────────────────
  let copiedKey  = '';
  let showPassword = false;
  let syncLoading  = false;

  // ── Init ──────────────────────────────────────────────────
  onMount(checkStatus);

  async function focusPwInput() {
    await tick();
    pwInput?.focus();
  }

  async function checkStatus() {
    statusState = 'checking';
    const s = await BwGetStatus();
    statusError  = s.error ?? '';
    userEmail    = s.userEmail ?? '';
    serverUrl    = s.serverUrl ?? '';
    lastSync     = s.lastSync ? new Date(s.lastSync).toLocaleString('de-DE') : '';
    if (s.status === 'error') {
      statusState = 'error';
    } else if (s.status === 'unauthenticated') {
      statusState = 'unauthenticated';
      focusPwInput();
    } else if (s.status === 'locked') {
      statusState = 'locked';
      focusPwInput();
    } else {
      statusState = 'unlocked';
      await loadItems();
    }
  }

  async function doLogin() {
    authError = '';
    if (!loginEmail || !loginPassword) {
      authError = 'E-Mail und Passwort erforderlich.';
      return;
    }
    authLoading = true;
    const r = await BwLogin(loginServer.trim(), loginEmail.trim(), loginPassword);
    authLoading = false;
    loginPassword = '';
    if (!r.ok) { authError = r.error; return; }
    await checkStatus();
  }

  async function doUnlock() {
    authError = '';
    if (!unlockPassword) { authError = 'Passwort erforderlich.'; return; }
    authLoading = true;
    const r = await BwUnlock(unlockPassword);
    authLoading = false;
    unlockPassword = '';
    if (!r.ok) { authError = r.error; return; }
    statusState = 'unlocked';
    await loadItems();
  }

  async function doLock() {
    await BwLock();
    statusState = 'locked';
    items = [];
    selected = null;
  }

  async function doSync() {
    syncLoading = true;
    await BwSync();
    await loadItems();
    syncLoading = false;
  }

  async function loadItems() {
    listLoading = true;
    listError = '';
    const r = await BwListItems();
    items = r.items ?? [];
    listError = r.error ?? '';
    listLoading = false;
    folders = await BwGetFolders() ?? [];
  }

  function openCreate() {
    formMode = 'create';
    selected = null;
  }

  function openEdit() {
    formMode = 'edit';
  }

  async function handleFormSave() {
    formMode = null;
    await loadItems();
    // re-select updated item by name
    if (selected) {
      const refreshed = items.find(it => it.id === selected.id);
      if (refreshed) selected = refreshed;
    }
  }

  function handleFormDelete() {
    formMode = null;
    selected = null;
    loadItems(); // re-reads the (already updated) cache from Go
  }

  // ── Filtering ─────────────────────────────────────────────
  $: filtered = items.filter(it => {
    if (typeFilter && it.type !== typeFilter) return false;
    if (!search.trim()) return true;
    const q = search.toLowerCase();
    return it.name.toLowerCase().includes(q) ||
      (it.folder ?? '').toLowerCase().includes(q) ||
      (it.login?.username ?? '').toLowerCase().includes(q);
  });

  $: groups = buildGroups(filtered);

  function buildGroups(list) {
    const map = {};
    for (const it of list) {
      const k = it.folder || '';
      if (!map[k]) map[k] = [];
      map[k].push(it);
    }
    return Object.keys(map)
      .sort((a, b) => {
        if (a === '' && b !== '') return 1;
        if (b === '' && a !== '') return -1;
        return a.localeCompare(b);
      })
      .map(folder => ({ folder, items: map[folder] }));
  }

  // ── Select item ───────────────────────────────────────────
  async function selectItem(it) {
    selected = it;
    copyOk = false;
    copyError = '';
    showPassword = false;
    copyPath = await BwSuggestPath(it.name, it.folder ?? '');
  }

  // ── Copy to pass ──────────────────────────────────────────
  async function doCopyToPass() {
    if (!copyPath.trim()) { copyError = 'Pfad ist erforderlich.'; return; }
    copyLoading = true;
    copyError = '';
    const r = await BwCopyToPass(selected.id, copyPath.trim());
    copyLoading = false;
    if (!r.ok) { copyError = r.error; return; }
    copyOk = true;
    dispatch('importedToPass');
    setTimeout(() => copyOk = false, 3000);
  }

  // ── Clipboard ─────────────────────────────────────────────
  async function copy(text, key) {
    await CopyToClipboard(text);
    copiedKey = key;
    setTimeout(() => { if (copiedKey === key) copiedKey = ''; }, 1500);
  }

  function typeLabel(t) {
    return ['', 'Login', 'Notiz', 'Karte', 'Identität'][t] ?? '?';
  }

  function typeBadgeClass(t) {
    return ['', 'badge-login', 'badge-note', 'badge-card', 'badge-id'][t] ?? '';
  }
</script>

<div class="vw-panel">

  <!-- ── Header ── -->
  <div class="vw-header">
    <div class="vw-title">
      <span class="vw-icon"><Icon name="bitwarden" size={16} strokeWidth={1.5}/></span>
      <span>Vaultwarden</span>
      {#if statusState === 'unlocked'}
        <span class="vw-email">{userEmail}</span>
      {/if}
    </div>

    <div class="vw-header-actions">
      {#if statusState === 'unlocked'}
        <button class="hdr-btn accent" title="Neuer Eintrag" on:click={openCreate}>
          <Icon name="plus" size={14}/>
        </button>
        <button class="hdr-btn" title="Synchronisieren" disabled={syncLoading} on:click={doSync}>
          <Icon name="sync" size={13} strokeWidth={1.8}/>
        </button>
        <button class="hdr-btn danger" title="Sperren" on:click={doLock}>
          <Icon name="lock" size={13}/>
        </button>
      {/if}
      <button class="hdr-btn" title="Schließen" on:click={() => dispatch('close')}>
        <Icon name="x" size={14}/>
      </button>
    </div>
  </div>

  <!-- ── Main content ── -->
  {#if statusState === 'checking'}
    <div class="center-state"><span class="muted">Verbinde…</span></div>

  {:else if statusState === 'error'}
    <div class="center-state">
      <Icon name="shield" size={32} strokeWidth={1}/>
      <p class="error-text">{statusError}</p>
      <code class="hint-code">sudo pacman -S bitwarden-cli<br>bw login</code>
    </div>

  {:else if statusState === 'unauthenticated'}
    <!-- Login form -->
    <div class="auth-wrap">
      <Icon name="bitwarden" size={40} strokeWidth={1}/>
      <h2 class="auth-title">Anmelden</h2>

      <div class="auth-form">
        <div class="auth-group">
          <label>Server <span class="opt">(leer = bitwarden.com)</span></label>
          <input class="auth-input" type="url" bind:value={loginServer}
            placeholder="https://vaultwarden.example.com"
            spellcheck="false" autocomplete="off"/>
        </div>
        <div class="auth-group">
          <label>E-Mail</label>
          <input class="auth-input" type="email" bind:value={loginEmail}
            placeholder="user@example.com" autocomplete="username"/>
        </div>
        <div class="auth-group">
          <label>Master-Passwort</label>
          <input class="auth-input" type="password" bind:value={loginPassword}
            bind:this={pwInput}
            on:keydown={e => e.key === 'Enter' && doLogin()}
            autocomplete="off"/>
        </div>
        {#if authError}<div class="auth-error">{authError}</div>{/if}
        <button class="auth-btn" disabled={authLoading} on:click={doLogin}>
          {authLoading ? 'Anmelden…' : 'Anmelden'}
        </button>
      </div>
    </div>

  {:else if statusState === 'locked'}
    <!-- Unlock form -->
    <div class="auth-wrap">
      <Icon name="lock" size={36} strokeWidth={1}/>
      <h2 class="auth-title">Gesperrt</h2>
      <p class="auth-sub">{userEmail}</p>
      {#if serverUrl}<p class="auth-sub muted">{serverUrl}</p>{/if}

      <div class="auth-form">
        <div class="auth-group">
          <label>Master-Passwort</label>
          <input class="auth-input" type="password" bind:value={unlockPassword}
            bind:this={pwInput}
            on:keydown={e => e.key === 'Enter' && doUnlock()}
            autocomplete="off"/>
        </div>
        {#if authError}<div class="auth-error">{authError}</div>{/if}
        <button class="auth-btn" disabled={authLoading} on:click={doUnlock}>
          {authLoading ? 'Entsperren…' : 'Entsperren'}
        </button>
      </div>
    </div>

  {:else}
    <!-- Unlocked: two-column layout -->
    <div class="vw-body">

      <!-- Left: list -->
      <div class="vw-list-col">
        <div class="list-toolbar">
          <div class="search-wrap">
            <span class="search-icon-wrap"><Icon name="search" size={12}/></span>
            <input class="list-search" type="text" placeholder="Suchen…"
              bind:value={search} spellcheck="false" autocomplete="off"/>
            {#if search}
              <button class="clear-btn" on:click={() => search = ''}>
                <Icon name="x" size={10}/>
              </button>
            {/if}
          </div>
          <div class="type-filter">
            <button class:active={typeFilter === 0} on:click={() => typeFilter = 0}>Alle</button>
            <button class:active={typeFilter === 1} on:click={() => typeFilter = 1}>Login</button>
            <button class:active={typeFilter === 2} on:click={() => typeFilter = 2}>Notiz</button>
          </div>
        </div>

        <div class="list-scroll">
          {#if listLoading}
            <div class="list-empty muted">Lade…</div>
          {:else if listError}
            <div class="list-error">{listError}</div>
          {:else if filtered.length === 0}
            <div class="list-empty muted">Keine Einträge</div>
          {:else}
            {#each groups as group}
              {#if group.folder}
                <div class="list-folder">{group.folder}</div>
              {/if}
              {#each group.items as it}
                <button
                  class="list-item"
                  class:active={selected?.id === it.id}
                  title={it.name + (it.folder ? ' · ' + it.folder : '')}
                  on:click={() => selectItem(it)}
                >
                  <span class="list-name">{it.name}</span>
                  <span class="list-meta">{it.login?.username ?? ''}</span>
                </button>
              {/each}
            {/each}
          {/if}
        </div>

        {#if lastSync}
          <div class="sync-bar">Sync: {lastSync}</div>
        {/if}
      </div>

      <!-- Right: form or detail -->
      <div class="vw-detail-col">
        {#if formMode}
          <BwItemForm
            mode={formMode}
            item={formMode === 'edit' ? selected : null}
            {folders}
            on:save={handleFormSave}
            on:delete={handleFormDelete}
            on:cancel={() => formMode = null}
          />
        {:else if !selected}
          <div class="detail-empty">
            <Icon name="bitwarden" size={40} strokeWidth={1}/>
            <span class="muted">{items.length} Einträge · Eintrag auswählen</span>
          </div>
        {:else}
          <div class="detail-scroll">

            <!-- Title row -->
            <div class="detail-title-row">
              <h2 class="detail-title">{selected.name}</h2>
              <span class="badge {typeBadgeClass(selected.type)}">{typeLabel(selected.type)}</span>
              {#if selected.favorite}<span class="fav">★</span>{/if}
              <button class="edit-btn" title="Bearbeiten" on:click={openEdit}>
                <Icon name="pencil" size={13}/>
              </button>
            </div>

            {#if selected.folder}
              <div class="detail-folder">{selected.folder}</div>
            {/if}

            <div class="divider"></div>

            <!-- Login fields -->
            {#if selected.login}
              <!-- Password -->
              <div class="field-row">
                <span class="field-key">Passwort</span>
                <span class="field-val mono">
                  {showPassword ? selected.login.password : '••••••••••••'}
                </span>
                <button class="field-btn" title={showPassword ? 'Verbergen' : 'Anzeigen'} on:click={() => showPassword = !showPassword}>
                  <Icon name={showPassword ? 'eye-off' : 'eye'} size={12}/>
                </button>
                <button class="field-btn" title="Passwort kopieren" on:click={() => copy(selected.login.password, 'pw')}>
                  <Icon name={copiedKey === 'pw' ? 'check' : 'copy'} size={12}/>
                </button>
              </div>

              <!-- Username -->
              {#if selected.login.username}
                <div class="field-row">
                  <span class="field-key">Login</span>
                  <span class="field-val">{selected.login.username}</span>
                  <button class="field-btn" title="Login kopieren" on:click={() => copy(selected.login.username, 'user')}>
                    <Icon name={copiedKey === 'user' ? 'check' : 'copy'} size={12}/>
                  </button>
                </div>
              {/if}

              <!-- URLs -->
              {#each selected.login.uris ?? [] as u, i}
                {#if u.uri}
                  <div class="field-row">
                    <span class="field-key">{i === 0 ? 'URL' : 'URL ' + (i + 1)}</span>
                    <button class="url-link" title="Im Browser öffnen" on:click={() => OpenURL(u.uri)}>
                      {u.uri}
                      <Icon name="external-link" size={11}/>
                    </button>
                    <button class="field-btn" title="URL kopieren" on:click={() => copy(u.uri, `url${i}`)}>
                      <Icon name={copiedKey === `url${i}` ? 'check' : 'copy'} size={12}/>
                    </button>
                  </div>
                {/if}
              {/each}

              <!-- TOTP -->
              {#if selected.login.totp}
                <div class="field-row">
                  <span class="field-key">OTP-Secret</span>
                  <span class="field-val mono">••••••••</span>
                  <button class="field-btn" title="OTP-Secret kopieren" on:click={() => copy(selected.login.totp, 'otp')}>
                    <Icon name={copiedKey === 'otp' ? 'check' : 'copy'} size={12}/>
                  </button>
                </div>
              {/if}
            {/if}

            <!-- Custom fields -->
            {#each selected.fields ?? [] as f}
              {#if f.name && f.value}
                <div class="field-row">
                  <span class="field-key">{f.name}</span>
                  <span class="field-val" class:mono={f.type === 1}>{f.type === 1 ? '••••••' : f.value}</span>
                  <button class="field-btn" title="{f.name} kopieren" on:click={() => copy(f.value, 'cf_' + f.name)}>
                    <Icon name={copiedKey === 'cf_' + f.name ? 'check' : 'copy'} size={12}/>
                  </button>
                </div>
              {/if}
            {/each}

            <!-- Notes -->
            {#if selected.notes}
              <div class="divider"></div>
              <div class="notes-block">
                <div class="notes-header">
                  <span class="field-key">Notizen</span>
                  <button class="field-btn" title="Notizen kopieren" on:click={() => copy(selected.notes, 'notes')}>
                    <Icon name={copiedKey === 'notes' ? 'check' : 'copy'} size={12}/>
                  </button>
                </div>
                <pre class="notes-content">{selected.notes}</pre>
              </div>
            {/if}

            <!-- Copy to pass -->
            <div class="divider"></div>
            <div class="copy-section">
              <div class="copy-title">
                <Icon name="lock" size={13}/>
                Nach pass kopieren
              </div>

              <div class="copy-path-row">
                <span class="copy-path-label">Pfad</span>
                <input
                  class="copy-path-input"
                  type="text"
                  bind:value={copyPath}
                  spellcheck="false"
                  autocomplete="off"
                  on:keydown={e => e.key === 'Enter' && doCopyToPass()}
                />
              </div>

              {#if copyError}
                <div class="copy-error">{copyError}</div>
              {/if}

              <button
                class="copy-btn"
                class:ok={copyOk}
                disabled={copyLoading}
                on:click={doCopyToPass}
              >
                {#if copyOk}
                  <Icon name="check" size={13}/> Gespeichert in pass
                {:else}
                  <Icon name="lock" size={13}/>
                  {copyLoading ? 'Kopiere…' : 'In pass speichern'}
                {/if}
              </button>

              <p class="copy-hint">
                Speichert Passwort, Login, alle URLs und Felder als pass-Eintrag.
                GPG-Verschlüsselung via pinentry.
              </p>
            </div>

          </div>
        {/if}
      </div>

    </div>
  {/if}

</div>

<style>
  .vw-panel {
    flex: 1;
    background: var(--bg-main);
    display: flex;
    flex-direction: column;
    min-height: 0;
    min-width: 0;
  }

  /* ── Header ── */
  .vw-header {
    display: flex;
    align-items: center;
    padding: 13px 20px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
    gap: 12px;
  }

  .vw-title {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 15px;
    font-weight: 700;
    color: var(--text-1);
  }

  .vw-icon { color: #6492b8; }

  .vw-email {
    font-size: 12px;
    font-weight: 400;
    color: var(--text-3);
    margin-left: 4px;
  }

  .vw-header-actions {
    display: flex;
    gap: 4px;
  }

  .hdr-btn {
    width: 28px;
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 5px;
    color: var(--text-3);
    transition: background 0.1s, color 0.1s;
  }

  .hdr-btn:hover { background: var(--bg-hover); color: var(--text-1); }
  .hdr-btn:disabled { opacity: 0.4; }
  .hdr-btn.danger:hover { background: rgba(248,81,73,0.12); color: var(--red); }
  .hdr-btn.accent { color: #6492b8; }
  .hdr-btn.accent:hover { background: rgba(100,146,184,0.15); }

  .edit-btn {
    width: 28px; height: 28px;
    display: flex; align-items: center; justify-content: center;
    border-radius: 4px; color: var(--text-3);
    transition: background 0.1s, color 0.1s;
    flex-shrink: 0;
  }
  .edit-btn:hover { background: var(--bg-hover); color: var(--text-1); }

  /* ── Auth screens ── */
  .center-state {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 14px;
    color: var(--text-3);
  }

  .error-text {
    font-size: 13px;
    color: var(--red);
    text-align: center;
    max-width: 360px;
  }

  .hint-code {
    font-family: var(--font-mono);
    font-size: 12px;
    color: var(--text-3);
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 8px 14px;
    line-height: 1.7;
  }

  .auth-wrap {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 10px;
    color: #6492b8;
    padding: 40px;
  }

  .auth-title {
    font-size: 18px;
    font-weight: 700;
    color: var(--text-1);
    margin: 0;
  }

  .auth-sub {
    font-size: 13px;
    color: var(--text-2);
    margin: 0;
  }

  .auth-form {
    display: flex;
    flex-direction: column;
    gap: 14px;
    width: 320px;
    margin-top: 12px;
  }

  .auth-group {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .auth-group label {
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--text-2);
  }

  .opt {
    font-weight: 400;
    text-transform: none;
    letter-spacing: 0;
    color: var(--text-3);
  }

  .auth-input {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 8px 12px;
    font-size: 13px;
    outline: none;
    width: 100%;
    box-sizing: border-box;
  }

  .auth-input:focus { border-color: var(--accent-dim); }

  .auth-error {
    font-size: 12px;
    color: var(--red);
    background: rgba(248,81,73,0.08);
    border: 1px solid rgba(248,81,73,0.25);
    border-radius: var(--radius);
    padding: 8px 12px;
  }

  .auth-btn {
    background: #6492b8;
    color: #fff;
    font-size: 13px;
    font-weight: 600;
    padding: 9px 0;
    border-radius: var(--radius);
    transition: opacity 0.15s;
    width: 100%;
  }

  .auth-btn:hover:not(:disabled) { opacity: 0.85; }
  .auth-btn:disabled { opacity: 0.5; }

  /* ── Two-column layout ── */
  .vw-body {
    flex: 1;
    display: flex;
    min-height: 0;
  }

  /* ── Left list column ── */
  .vw-list-col {
    width: 220px;
    flex-shrink: 0;
    border-right: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .list-toolbar {
    padding: 8px 10px;
    border-bottom: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    gap: 6px;
    flex-shrink: 0;
  }

  .search-wrap {
    position: relative;
    display: flex;
    align-items: center;
  }

  .search-icon-wrap {
    position: absolute;
    left: 8px;
    color: var(--text-3);
    pointer-events: none;
    display: flex;
  }

  .list-search {
    width: 100%;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 5px 24px 5px 24px;
    font-size: 12px;
    outline: none;
  }

  .list-search:focus { border-color: var(--accent-dim); }
  .list-search::placeholder { color: var(--text-3); }

  .clear-btn {
    position: absolute;
    right: 6px;
    width: 16px;
    height: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
    color: var(--text-3);
    background: var(--bg-hover);
  }

  .clear-btn:hover { color: var(--text-1); }

  .type-filter {
    display: flex;
    gap: 3px;
  }

  .type-filter button {
    flex: 1;
    font-size: 11px;
    padding: 3px 0;
    border-radius: 4px;
    color: var(--text-3);
    transition: background 0.1s, color 0.1s;
  }

  .type-filter button.active {
    background: var(--bg-hover);
    color: var(--text-1);
  }

  .list-scroll {
    flex: 1;
    overflow-y: auto;
    padding: 4px 0;
  }

  .list-empty {
    padding: 20px 14px;
    font-size: 12px;
  }

  .list-error {
    padding: 12px 12px;
    font-size: 11px;
    color: var(--red);
    line-height: 1.5;
    word-break: break-word;
  }

  .list-folder {
    padding: 5px 12px 2px;
    font-size: 10px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--text-3);
  }

  .list-item {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    width: 100%;
    padding: 5px 12px;
    text-align: left;
    border-left: 2px solid transparent;
    transition: background 0.1s, color 0.1s;
  }

  .list-item:hover { background: var(--bg-hover); }

  .list-item.active {
    background: var(--bg-active);
    border-left-color: #6492b8;
  }

  .list-name {
    font-size: 12px;
    color: var(--text-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    width: 100%;
  }

  .list-item.active .list-name { color: #6492b8; }

  .list-meta {
    font-size: 10px;
    color: var(--text-3);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    width: 100%;
  }

  .sync-bar {
    padding: 5px 12px;
    font-size: 10px;
    color: var(--text-3);
    border-top: 1px solid var(--border);
    flex-shrink: 0;
  }

  /* ── Right detail column ── */
  .vw-detail-col {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .detail-empty {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 14px;
    color: var(--text-3);
    font-size: 13px;
  }

  .detail-scroll {
    flex: 1;
    overflow-y: auto;
    padding: 28px 32px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .detail-title-row {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 4px;
  }

  .detail-title {
    font-size: 20px;
    font-weight: 700;
    color: var(--text-1);
    margin: 0;
    flex: 1;
  }

  .badge {
    font-size: 10px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    border-radius: 4px;
    padding: 2px 7px;
    flex-shrink: 0;
  }

  .badge-login { background: rgba(74,144,226,0.15); color: var(--accent); }
  .badge-note  { background: rgba(72,187,120,0.15); color: var(--green); }
  .badge-card  { background: rgba(237,137,54,0.15); color: #ed8936; }
  .badge-id    { background: rgba(159,122,234,0.15); color: #9f7aea; }

  .fav { color: #ecc94b; font-size: 14px; }

  .detail-folder {
    font-size: 11px;
    color: var(--text-3);
    margin-bottom: 4px;
    font-family: var(--font-mono);
  }

  .divider {
    height: 1px;
    background: var(--border);
    margin: 14px 0;
  }

  /* ── Fields ── */
  .field-row {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 0;
    border-bottom: 1px solid rgba(255,255,255,0.04);
  }

  .field-key {
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    color: var(--text-3);
    width: 72px;
    flex-shrink: 0;
  }

  .field-val {
    flex: 1;
    font-size: 13px;
    color: var(--text-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .field-val.mono { font-family: var(--font-mono); font-size: 12px; }

  .field-btn {
    width: 26px;
    height: 26px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 4px;
    color: var(--text-3);
    transition: background 0.1s, color 0.1s;
    flex-shrink: 0;
  }

  .field-btn:hover { background: var(--bg-hover); color: var(--text-1); }

  .url-link {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 13px;
    color: var(--accent);
    text-decoration: underline;
    text-underline-offset: 2px;
    text-align: left;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    transition: opacity 0.1s;
  }

  .url-link:hover { opacity: 0.75; }

  /* ── Notes ── */
  .notes-block {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .notes-header {
    display: flex;
    align-items: center;
  }

  .notes-content {
    font-family: var(--font-mono);
    font-size: 12px;
    color: var(--text-2);
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 10px 12px;
    margin: 0;
    white-space: pre-wrap;
    word-break: break-word;
    line-height: 1.5;
    max-height: 180px;
    overflow-y: auto;
  }

  /* ── Copy to pass ── */
  .copy-section {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 16px 18px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .copy-title {
    display: flex;
    align-items: center;
    gap: 7px;
    font-size: 13px;
    font-weight: 600;
    color: var(--text-1);
  }

  .copy-path-row {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .copy-path-label {
    font-size: 12px;
    font-weight: 600;
    color: var(--text-3);
    text-transform: uppercase;
    letter-spacing: 0.06em;
    width: 34px;
    flex-shrink: 0;
  }

  .copy-path-input {
    flex: 1;
    background: var(--bg-main);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 6px 10px;
    font-size: 13px;
    font-family: var(--font-mono);
    outline: none;
  }

  .copy-path-input:focus { border-color: var(--accent-dim); }

  .copy-error {
    font-size: 12px;
    color: var(--red);
  }

  .copy-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    align-self: flex-start;
    background: var(--accent);
    color: #fff;
    font-size: 13px;
    font-weight: 600;
    padding: 7px 16px;
    border-radius: var(--radius);
    transition: opacity 0.15s, background 0.2s;
  }

  .copy-btn:hover:not(:disabled) { opacity: 0.85; }
  .copy-btn:disabled { opacity: 0.5; }
  .copy-btn.ok { background: var(--green); }

  .copy-hint {
    font-size: 11px;
    color: var(--text-3);
    margin: 0;
    line-height: 1.5;
  }

  /* ── Utils ── */
  .muted { color: var(--text-3); }
</style>
