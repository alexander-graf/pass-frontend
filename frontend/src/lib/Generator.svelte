<script>
  import { createEventDispatcher } from 'svelte';
  import Icon from './Icon.svelte';
  import {
    GenPassword, GenPassphrase, GenAPIKey,
    GenAES, GenSecret, GenTOTP, GenSSH
  } from '../../wailsjs/go/main/App.js';
  import { CopyToClipboard } from '../../wailsjs/go/main/App.js';

  const dispatch = createEventDispatcher();

  // ── category nav ─────────────────────────────────────────
  const categories = [
    { id: 'password',   label: 'Passwort',    icon: 'lock'     },
    { id: 'passphrase', label: 'Passphrase',  icon: 'list'     },
    { id: 'apikey',     label: 'API-Key',     icon: 'key'      },
    { id: 'aes',        label: 'AES-Key',     icon: 'shield'   },
    { id: 'jwt',        label: 'JWT-Secret',  icon: 'shield'   },
    { id: 'totp',       label: 'TOTP',        icon: 'clock'    },
    { id: 'ssh',        label: 'SSH-Keypair', icon: 'terminal' },
    { id: 'uuid',       label: 'UUID',        icon: 'dice'     },
  ];

  let active = 'password';

  // ── copy state ────────────────────────────────────────────
  let copiedKey = '';
  async function copy(text, key = 'main') {
    await CopyToClipboard(text);
    copiedKey = key;
    setTimeout(() => { if (copiedKey === key) copiedKey = ''; }, 1500);
  }

  // ── password ──────────────────────────────────────────────
  let pw_length   = 20;
  let pw_upper    = true;
  let pw_lower    = true;
  let pw_digits   = true;
  let pw_symbols  = true;
  let pw_noAmb    = false;
  let pw_bulk     = 1;
  let pw_results  = [];
  let pw_loading  = false;

  async function genPassword() {
    pw_loading = true;
    const out = [];
    for (let i = 0; i < pw_bulk; i++) {
      out.push(await GenPassword(pw_length, pw_upper, pw_lower, pw_digits, pw_symbols, pw_noAmb));
    }
    pw_results = out;
    pw_loading = false;
  }

  function passwordStrength(len, upper, lower, digits_, symbols_) {
    let sets = [upper, lower, digits_, symbols_].filter(Boolean).length;
    let score = 0;
    if (len >= 8)  score++;
    if (len >= 12) score++;
    if (len >= 16) score++;
    if (len >= 24) score++;
    if (sets >= 3) score++;
    if (sets === 4) score++;
    return Math.min(score, 5);
  }

  $: pw_strength = passwordStrength(pw_length, pw_upper, pw_lower, pw_digits, pw_symbols);
  $: pw_label = ['Sehr schwach','Schwach','Mittel','Gut','Stark','Sehr stark'][pw_strength];
  $: pw_color = ['#e53e3e','#dd6b20','#d69e2e','#38a169','#2b6cb0','#6b46c1'][pw_strength];

  // ── passphrase ────────────────────────────────────────────
  let pp_words  = 4;
  let pp_sep    = '-';
  let pp_result = '';

  async function genPassphrase() {
    pp_result = await GenPassphrase(pp_words, pp_sep);
  }

  // ── api key ───────────────────────────────────────────────
  let ak_format = 'uuid';
  let ak_prefix = '';
  let ak_result = '';

  async function genAPIKey() {
    ak_result = await GenAPIKey(ak_format, ak_prefix.trim());
  }

  // ── aes ───────────────────────────────────────────────────
  let aes_bits   = 256;
  let aes_result = '';

  async function genAES() {
    aes_result = await GenAES(aes_bits);
  }

  // ── jwt ───────────────────────────────────────────────────
  let jwt_bits   = 256;
  let jwt_result = '';

  async function genJWT() {
    jwt_result = await GenSecret(jwt_bits);
  }

  // ── totp ──────────────────────────────────────────────────
  let totp_result = '';

  async function genTOTP() {
    totp_result = await GenTOTP();
  }

  // ── ssh ───────────────────────────────────────────────────
  let ssh_type    = 'ed25519';
  let ssh_result  = null;
  let ssh_loading = false;

  async function genSSH() {
    ssh_loading = true;
    ssh_result  = null;
    ssh_result  = await GenSSH(ssh_type);
    ssh_loading = false;
  }

  // ── uuid ──────────────────────────────────────────────────
  let uuid_result = '';
  let uuid_bulk   = 1;
  let uuid_list   = [];

  async function genUUID() {
    const out = [];
    for (let i = 0; i < uuid_bulk; i++) {
      out.push(await GenAPIKey('uuid', ''));
    }
    uuid_list = out;
    uuid_result = uuid_list[0] ?? '';
  }

  // ── init on category switch ───────────────────────────────
  $: if (active) {
    pw_results  = [];
    pp_result   = '';
    ak_result   = '';
    aes_result  = '';
    jwt_result  = '';
    totp_result = '';
    ssh_result  = null;
    uuid_list   = [];
  }
</script>

<div class="gen-panel">

  <!-- Header -->
  <div class="gen-header">
    <div class="gen-title">
      <Icon name="dice" size={16} strokeWidth={1.5}/>
      <span>Generator</span>
    </div>
    <button class="close-btn" on:click={() => dispatch('close')} title="Schließen">
      <Icon name="x" size={14}/>
    </button>
  </div>

  <div class="gen-body">

    <!-- Category nav -->
    <nav class="cat-nav">
      {#each categories as cat}
        <button
          class="cat-item"
          class:active={active === cat.id}
          on:click={() => active = cat.id}
        >
          <Icon name={cat.icon} size={14} strokeWidth={1.5}/>
          <span>{cat.label}</span>
        </button>
      {/each}
    </nav>

    <!-- Content -->
    <div class="gen-content">

      <!-- ══ PASSWORD ══ -->
      {#if active === 'password'}
        <h2 class="cat-title">Passwort-Generator</h2>

        <div class="control-group">
          <label>Länge: <strong>{pw_length}</strong></label>
          <div class="slider-row">
            <input type="range" min="4" max="128" bind:value={pw_length} class="slider"/>
            <input type="number" min="4" max="128" bind:value={pw_length} class="num-input"/>
          </div>
        </div>

        <div class="toggles">
          <label class="toggle"><input type="checkbox" bind:checked={pw_upper}/> Großbuchstaben (A–Z)</label>
          <label class="toggle"><input type="checkbox" bind:checked={pw_lower}/> Kleinbuchstaben (a–z)</label>
          <label class="toggle"><input type="checkbox" bind:checked={pw_digits}/> Ziffern (0–9)</label>
          <label class="toggle"><input type="checkbox" bind:checked={pw_symbols}/> Sonderzeichen (!@#…)</label>
          <label class="toggle"><input type="checkbox" bind:checked={pw_noAmb}/> Mehrdeutige Zeichen ausschließen (Il1O0)</label>
        </div>

        <div class="strength-wrap">
          <div class="strength-bars">
            {#each Array(5) as _, i}
              <div class="strength-bar" class:filled={i < pw_strength} style="--bar-color:{pw_color}"></div>
            {/each}
          </div>
          <span class="strength-label" style="color:{pw_color}">{pw_label}</span>
        </div>

        <div class="bulk-row">
          <span class="field-label">Anzahl:</span>
          {#each [1,3,5,10] as n}
            <button class="pill" class:active={pw_bulk === n} on:click={() => pw_bulk = n}>{n}</button>
          {/each}
        </div>

        <button class="gen-btn" disabled={pw_loading} on:click={genPassword}>
          <Icon name="refresh" size={14}/>
          {pw_loading ? 'Generiere…' : 'Generieren'}
        </button>

        {#if pw_results.length > 0}
          <div class="results">
            {#each pw_results as r, i}
              <div class="result-row">
                <code class="result-code">{r}</code>
                <button class="copy-result-btn" on:click={() => copy(r, `pw${i}`)}>
                  <Icon name={copiedKey === `pw${i}` ? 'check' : 'copy'} size={13}/>
                </button>
              </div>
            {/each}
            {#if pw_results.length > 1}
              <button class="copy-all-btn" on:click={() => copy(pw_results.join('\n'), 'pw-all')}>
                <Icon name={copiedKey === 'pw-all' ? 'check' : 'copy'} size={12}/>
                Alle kopieren
              </button>
            {/if}
          </div>
        {/if}

      <!-- ══ PASSPHRASE ══ -->
      {:else if active === 'passphrase'}
        <h2 class="cat-title">Passphrase-Generator</h2>

        <div class="control-group">
          <label>Wörter: <strong>{pp_words}</strong></label>
          <input type="range" min="2" max="8" bind:value={pp_words} class="slider"/>
        </div>

        <div class="control-group">
          <label>Trennzeichen</label>
          <input type="text" class="short-input" bind:value={pp_sep} maxlength="3" spellcheck="false"/>
        </div>

        <button class="gen-btn" on:click={genPassphrase}>
          <Icon name="refresh" size={14}/> Generieren
        </button>

        {#if pp_result}
          <div class="results">
            <div class="result-row">
              <code class="result-code">{pp_result}</code>
              <button class="copy-result-btn" on:click={() => copy(pp_result)}>
                <Icon name={copiedKey === 'main' ? 'check' : 'copy'} size={13}/>
              </button>
            </div>
          </div>
        {/if}

      <!-- ══ API KEY ══ -->
      {:else if active === 'apikey'}
        <h2 class="cat-title">API-Key-Generator</h2>

        <div class="control-group">
          <label>Format</label>
          <div class="radio-group">
            <label class="radio"><input type="radio" bind:group={ak_format} value="uuid"/> UUID v4</label>
            <label class="radio"><input type="radio" bind:group={ak_format} value="base64url"/> Base64url (32 Byte)</label>
            <label class="radio"><input type="radio" bind:group={ak_format} value="hex"/> Hex (32 Byte)</label>
            <label class="radio"><input type="radio" bind:group={ak_format} value="base62"/> Base62 (43 Zeichen)</label>
          </div>
        </div>

        <div class="control-group">
          <label>Präfix <span class="hint">(optional, z.B. sk_live)</span></label>
          <input type="text" class="text-input" bind:value={ak_prefix}
            placeholder="sk_live" spellcheck="false" autocomplete="off"/>
        </div>

        <button class="gen-btn" on:click={genAPIKey}>
          <Icon name="refresh" size={14}/> Generieren
        </button>

        {#if ak_result}
          <div class="results">
            <div class="result-row">
              <code class="result-code">{ak_result}</code>
              <button class="copy-result-btn" on:click={() => copy(ak_result)}>
                <Icon name={copiedKey === 'main' ? 'check' : 'copy'} size={13}/>
              </button>
            </div>
          </div>
        {/if}

      <!-- ══ AES ══ -->
      {:else if active === 'aes'}
        <h2 class="cat-title">AES-Schlüssel</h2>

        <div class="control-group">
          <label>Schlüssellänge</label>
          <div class="radio-group">
            <label class="radio"><input type="radio" bind:group={aes_bits} value={128}/> AES-128 (16 Byte)</label>
            <label class="radio"><input type="radio" bind:group={aes_bits} value={192}/> AES-192 (24 Byte)</label>
            <label class="radio"><input type="radio" bind:group={aes_bits} value={256}/> AES-256 (32 Byte)</label>
          </div>
        </div>

        <div class="info-box">
          Ausgabe als Hex-String. Für Fernet-kompatible Schlüssel: AES-128 + HMAC-SHA256 → Base64url (Fernet-Format muss separat enkodiert werden).
        </div>

        <button class="gen-btn" on:click={genAES}>
          <Icon name="refresh" size={14}/> Generieren
        </button>

        {#if aes_result}
          <div class="results">
            <div class="result-row">
              <code class="result-code">{aes_result}</code>
              <button class="copy-result-btn" on:click={() => copy(aes_result)}>
                <Icon name={copiedKey === 'main' ? 'check' : 'copy'} size={13}/>
              </button>
            </div>
            <div class="meta-row">
              <span>{aes_bits / 8} Byte · {aes_result.length / 2 * 8} Bit · Hex</span>
            </div>
          </div>
        {/if}

      <!-- ══ JWT ══ -->
      {:else if active === 'jwt'}
        <h2 class="cat-title">JWT / Web-Secret</h2>

        <div class="control-group">
          <label>Stärke</label>
          <div class="radio-group">
            <label class="radio"><input type="radio" bind:group={jwt_bits} value={256}/> 256 Bit (für HS256)</label>
            <label class="radio"><input type="radio" bind:group={jwt_bits} value={384}/> 384 Bit (für HS384)</label>
            <label class="radio"><input type="radio" bind:group={jwt_bits} value={512}/> 512 Bit (für HS512)</label>
          </div>
        </div>

        <div class="info-box">
          Zufälliger Base64url-kodierter Schlüssel, direkt als HMAC-Secret für JWT oder als generelles Web-Secret verwendbar (Django SECRET_KEY, Rails secret_key_base, etc.).
        </div>

        <button class="gen-btn" on:click={genJWT}>
          <Icon name="refresh" size={14}/> Generieren
        </button>

        {#if jwt_result}
          <div class="results">
            <div class="result-row">
              <code class="result-code">{jwt_result}</code>
              <button class="copy-result-btn" on:click={() => copy(jwt_result)}>
                <Icon name={copiedKey === 'main' ? 'check' : 'copy'} size={13}/>
              </button>
            </div>
            <div class="meta-row">
              <span>{jwt_bits} Bit · Base64url</span>
            </div>
          </div>
        {/if}

      <!-- ══ TOTP ══ -->
      {:else if active === 'totp'}
        <h2 class="cat-title">TOTP-Secret</h2>

        <div class="info-box">
          Generiert ein 20-Byte-Secret (Base32) für Time-based One-Time Passwords (RFC 6238). Kompatibel mit Google Authenticator, Aegis, Bitwarden Authenticator u.a.
        </div>

        <button class="gen-btn" on:click={genTOTP}>
          <Icon name="refresh" size={14}/> Generieren
        </button>

        {#if totp_result}
          <div class="results">
            <div class="result-row">
              <code class="result-code">{totp_result}</code>
              <button class="copy-result-btn" on:click={() => copy(totp_result)}>
                <Icon name={copiedKey === 'main' ? 'check' : 'copy'} size={13}/>
              </button>
            </div>
            <div class="meta-row">
              <span>160 Bit · Base32 · RFC 6238</span>
            </div>
          </div>
        {/if}

      <!-- ══ SSH ══ -->
      {:else if active === 'ssh'}
        <h2 class="cat-title">SSH-Schlüsselpaar</h2>

        <div class="control-group">
          <label>Algorithmus</label>
          <div class="radio-group">
            <label class="radio"><input type="radio" bind:group={ssh_type} value="ed25519"/> Ed25519 (empfohlen)</label>
            <label class="radio"><input type="radio" bind:group={ssh_type} value="rsa2048"/> RSA 2048</label>
            <label class="radio"><input type="radio" bind:group={ssh_type} value="rsa4096"/> RSA 4096</label>
          </div>
        </div>

        <div class="info-box">
          Schlüssel werden lokal generiert und nie übertragen. RSA 4096 kann einige Sekunden dauern.
        </div>

        <button class="gen-btn" disabled={ssh_loading} on:click={genSSH}>
          <Icon name="refresh" size={14}/>
          {ssh_loading ? 'Generiere…' : 'Generieren'}
        </button>

        {#if ssh_result}
          {#if ssh_result.error}
            <div class="error-box">{ssh_result.error}</div>
          {:else}
            <div class="results">
              <div class="result-block">
                <div class="result-block-header">
                  <span class="result-label">Privater Schlüssel</span>
                  <button class="copy-result-btn" on:click={() => copy(ssh_result.privateKey, 'priv')}>
                    <Icon name={copiedKey === 'priv' ? 'check' : 'copy'} size={13}/>
                  </button>
                </div>
                <code class="result-code multiline">{ssh_result.privateKey}</code>
              </div>

              <div class="result-block">
                <div class="result-block-header">
                  <span class="result-label">Öffentlicher Schlüssel</span>
                  <button class="copy-result-btn" on:click={() => copy(ssh_result.publicKey, 'pub')}>
                    <Icon name={copiedKey === 'pub' ? 'check' : 'copy'} size={13}/>
                  </button>
                </div>
                <code class="result-code">{ssh_result.publicKey}</code>
              </div>

              <div class="result-block">
                <div class="result-block-header">
                  <span class="result-label">Fingerprint</span>
                  <button class="copy-result-btn" on:click={() => copy(ssh_result.fingerprint, 'fp')}>
                    <Icon name={copiedKey === 'fp' ? 'check' : 'copy'} size={13}/>
                  </button>
                </div>
                <code class="result-code">{ssh_result.fingerprint}</code>
              </div>

              <div class="meta-row">
                <span>{ssh_result.keyType} · lokal generiert</span>
              </div>
            </div>
          {/if}
        {/if}

      <!-- ══ UUID ══ -->
      {:else if active === 'uuid'}
        <h2 class="cat-title">UUID v4</h2>

        <div class="bulk-row">
          <span class="field-label">Anzahl:</span>
          {#each [1,3,5,10] as n}
            <button class="pill" class:active={uuid_bulk === n} on:click={() => uuid_bulk = n}>{n}</button>
          {/each}
        </div>

        <button class="gen-btn" on:click={genUUID}>
          <Icon name="refresh" size={14}/> Generieren
        </button>

        {#if uuid_list.length > 0}
          <div class="results">
            {#each uuid_list as u, i}
              <div class="result-row">
                <code class="result-code">{u}</code>
                <button class="copy-result-btn" on:click={() => copy(u, `uuid${i}`)}>
                  <Icon name={copiedKey === `uuid${i}` ? 'check' : 'copy'} size={13}/>
                </button>
              </div>
            {/each}
            {#if uuid_list.length > 1}
              <button class="copy-all-btn" on:click={() => copy(uuid_list.join('\n'), 'uuid-all')}>
                <Icon name={copiedKey === 'uuid-all' ? 'check' : 'copy'} size={12}/>
                Alle kopieren
              </button>
            {/if}
          </div>
        {/if}

      {/if}

    </div>
  </div>
</div>

<style>
  .gen-panel {
    flex: 1;
    background: var(--bg-main);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  /* ── Header ── */
  .gen-header {
    display: flex;
    align-items: center;
    padding: 14px 24px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .gen-title {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 15px;
    font-weight: 700;
    color: var(--text-1);
    flex: 1;
  }

  .close-btn {
    width: 28px;
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 5px;
    color: var(--text-3);
    transition: background 0.1s, color 0.1s;
  }

  .close-btn:hover {
    background: var(--bg-hover);
    color: var(--text-1);
  }

  /* ── Body layout ── */
  .gen-body {
    flex: 1;
    display: flex;
    overflow: hidden;
  }

  /* ── Category nav ── */
  .cat-nav {
    width: 150px;
    flex-shrink: 0;
    border-right: 1px solid var(--border);
    padding: 12px 0;
    overflow-y: auto;
  }

  .cat-item {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    padding: 9px 16px;
    text-align: left;
    font-size: 13px;
    color: var(--text-2);
    transition: background 0.1s, color 0.1s;
    border-left: 2px solid transparent;
  }

  .cat-item:hover {
    background: var(--bg-hover);
    color: var(--text-1);
  }

  .cat-item.active {
    background: var(--bg-active);
    color: var(--accent);
    border-left-color: var(--accent);
  }

  /* ── Content area ── */
  .gen-content {
    flex: 1;
    overflow-y: auto;
    padding: 32px 40px;
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .cat-title {
    font-size: 18px;
    font-weight: 700;
    color: var(--text-1);
    margin: 0 0 4px;
  }

  /* ── Controls ── */
  .control-group {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .control-group label {
    font-size: 13px;
    font-weight: 600;
    color: var(--text-2);
  }

  .slider-row {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .slider {
    flex: 1;
    accent-color: var(--accent);
    height: 4px;
    cursor: pointer;
  }

  .num-input {
    width: 58px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 5px 8px;
    font-size: 13px;
    outline: none;
    text-align: center;
  }

  .num-input:focus { border-color: var(--accent-dim); }

  .short-input {
    width: 80px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 6px 10px;
    font-size: 14px;
    outline: none;
    font-family: var(--font-mono);
    text-align: center;
  }

  .short-input:focus { border-color: var(--accent-dim); }

  .text-input {
    width: 240px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-1);
    padding: 7px 11px;
    font-size: 13px;
    font-family: var(--font-mono);
    outline: none;
  }

  .text-input:focus { border-color: var(--accent-dim); }
  .text-input::placeholder { color: var(--text-3); }

  .hint {
    font-weight: 400;
    color: var(--text-3);
    font-size: 12px;
  }

  /* ── Toggles ── */
  .toggles {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .toggle {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    color: var(--text-2);
    cursor: pointer;
    user-select: none;
  }

  .toggle input {
    accent-color: var(--accent);
    cursor: pointer;
  }

  /* ── Radio ── */
  .radio-group {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .radio {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    color: var(--text-2);
    cursor: pointer;
    user-select: none;
  }

  .radio input {
    accent-color: var(--accent);
    cursor: pointer;
  }

  /* ── Strength ── */
  .strength-wrap {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .strength-bars {
    display: flex;
    gap: 4px;
  }

  .strength-bar {
    width: 28px;
    height: 5px;
    border-radius: 3px;
    background: var(--border);
    transition: background 0.25s;
  }

  .strength-bar.filled {
    background: var(--bar-color);
  }

  .strength-label {
    font-size: 12px;
    font-weight: 600;
    transition: color 0.25s;
  }

  /* ── Bulk / Pills ── */
  .bulk-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .field-label {
    font-size: 13px;
    color: var(--text-2);
    font-weight: 600;
    margin-right: 4px;
  }

  .pill {
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 13px;
    color: var(--text-2);
    background: var(--bg-card);
    border: 1px solid var(--border);
    transition: background 0.1s, color 0.1s, border-color 0.1s;
    cursor: pointer;
  }

  .pill:hover { border-color: var(--accent-dim); color: var(--text-1); }
  .pill.active { background: var(--accent); color: #fff; border-color: var(--accent); }

  /* ── Info box ── */
  .info-box {
    font-size: 12px;
    color: var(--text-3);
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 10px 14px;
    line-height: 1.5;
  }

  /* ── Generate button ── */
  .gen-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    background: var(--accent);
    color: #fff;
    font-size: 13px;
    font-weight: 600;
    padding: 8px 20px;
    border-radius: var(--radius);
    align-self: flex-start;
    transition: opacity 0.15s;
  }

  .gen-btn:hover:not(:disabled) { opacity: 0.85; }
  .gen-btn:disabled { opacity: 0.5; cursor: default; }

  /* ── Results ── */
  .results {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .result-row {
    display: flex;
    align-items: center;
    gap: 8px;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 8px 12px;
  }

  .result-code {
    flex: 1;
    font-family: var(--font-mono);
    font-size: 13px;
    color: var(--text-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    word-break: break-all;
  }

  .result-code.multiline {
    white-space: pre;
    overflow-x: auto;
    line-height: 1.45;
    font-size: 11.5px;
  }

  .result-block {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
  }

  .result-block-header {
    display: flex;
    align-items: center;
    padding: 7px 12px;
    border-bottom: 1px solid var(--border);
    background: var(--bg-sidebar);
  }

  .result-label {
    flex: 1;
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--text-3);
  }

  .result-block .result-code {
    display: block;
    padding: 10px 12px;
  }

  .copy-result-btn {
    width: 28px;
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 4px;
    color: var(--text-2);
    transition: background 0.1s, color 0.1s;
    flex-shrink: 0;
  }

  .copy-result-btn:hover {
    background: var(--bg-hover);
    color: var(--text-1);
  }

  .copy-all-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--accent);
    padding: 4px 0;
    transition: opacity 0.15s;
  }

  .copy-all-btn:hover { opacity: 0.75; }

  .meta-row {
    font-size: 11px;
    color: var(--text-3);
    padding: 2px 0;
  }

  .error-box {
    font-size: 13px;
    color: var(--red);
    background: rgba(248,81,73,0.08);
    border: 1px solid rgba(248,81,73,0.3);
    border-radius: var(--radius);
    padding: 10px 14px;
  }
</style>
