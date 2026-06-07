<script>
  import { CopyToClipboard } from '../../wailsjs/go/main/App.js';

  export let detail = null;
  export let loading = false;

  let showPassword = false;
  let copiedKey = null;
  let expandedFields = {};

  $: if (detail) {
    showPassword = false;
    expandedFields = {};
  }

  // Pull `type:` out of fields to show as header badge
  $: typeField = detail?.fields?.find(f => f.key.toLowerCase() === 'type');
  $: otherFields = detail?.fields?.filter(f => f.key.toLowerCase() !== 'type') ?? [];

  function copy(value, key) {
    CopyToClipboard(value);
    copiedKey = key;
    setTimeout(() => { copiedKey = null; }, 1500);
  }

  function toggleExpand(key) {
    expandedFields = { ...expandedFields, [key]: !expandedFields[key] };
  }

  const LONG_VALUE_THRESHOLD = 72;

  function isMultiline(value) {
    return value.includes('\n');
  }

  function fieldIcon(key) {
    const k = key.toLowerCase();
    if (k === 'login' || k === 'username' || k === 'user') return '👤';
    if (k === 'url' || k === 'website' || k === 'link') return '🌐';
    if (k === 'email') return '✉️';
    if (k === 'otp' || k === 'totp') return '⏱️';
    if (k === 'note' || k === 'notes') return '📝';
    if (k === 'expires' || k === 'expiry') return '📅';
    if (k === 'public-key' || k === 'pubkey') return '🔓';
    if (k === 'fingerprint') return '🔏';
    if (k === 'comment') return '💬';
    if (k === 'algorithm' || k === 'algo') return '⚙️';
    if (k === 'scope' || k === 'scopes' || k === 'permissions') return '🎛️';
    if (k === 'account' || k === 'account-id') return '🏢';
    if (k === 'region') return '🌍';
    if (k === 'created' || k === 'created-at') return '📅';
    if (k === 'relying-party' || k === 'rp-id') return '🌐';
    if (k === 'credential-id') return '🪪';
    return '·';
  }

  function isMono(key) {
    const k = key.toLowerCase();
    return k === 'otp' || k === 'totp'
      || k === 'public-key' || k === 'pubkey'
      || k === 'fingerprint'
      || k === 'credential-id';
  }
</script>

<main>
  {#if loading}
    <div class="center-msg">
      <div class="spinner"></div>
    </div>

  {:else if !detail}
    <div class="center-msg">
      <div class="empty-icon">🔒</div>
      <div class="empty-text">Eintrag auswählen</div>
    </div>

  {:else if detail.error}
    <div class="center-msg">
      <div class="empty-icon">⚠️</div>
      <div class="empty-text error">{detail.error}</div>
    </div>

  {:else}
    <div class="entry-header">
      <div class="entry-title-row">
        <h1 class="entry-title">{detail.name}</h1>
        {#if typeField}
          <span class="type-badge">{typeField.value}</span>
        {/if}
      </div>
    </div>

    <div class="fields">
      <!-- Password / secret row -->
      <div class="field-row password-row">
        <span class="field-icon">🔑</span>
        <span class="field-key">Passwort</span>
        <span class="field-value mono">
          {#if showPassword}
            {detail.password}
          {:else}
            {'•'.repeat(Math.min(detail.password.length, 24))}
          {/if}
        </span>
        <div class="field-actions">
          <button
            class="icon-btn"
            title={showPassword ? 'Verbergen' : 'Anzeigen'}
            on:click={() => showPassword = !showPassword}
          >
            {showPassword ? '🙈' : '👁️'}
          </button>
          <button
            class="icon-btn copy-btn"
            class:copied={copiedKey === 'password'}
            title="Kopieren"
            on:click={() => copy(detail.password, 'password')}
          >
            {copiedKey === 'password' ? '✓' : '⎘'}
          </button>
        </div>
      </div>

      {#if otherFields.length > 0}
        <div class="divider"></div>

        {#each otherFields as field, i}
          {@const multi = isMultiline(field.value)}
          {@const isLong = !multi && field.value.length > LONG_VALUE_THRESHOLD}
          {@const expanded = !!expandedFields[`field-${i}`]}

          {#if multi}
            <!-- Multi-line value (e.g. private key): rendered as a block below the label -->
            <div class="field-block">
              <div class="field-block-header">
                <span class="field-icon">{fieldIcon(field.key)}</span>
                <span class="field-key">{field.key}</span>
                <button
                  class="icon-btn copy-btn"
                  class:copied={copiedKey === `field-${i}`}
                  title="Kopieren"
                  on:click={() => copy(field.value, `field-${i}`)}
                >
                  {copiedKey === `field-${i}` ? '✓' : '⎘'}
                </button>
              </div>
              <pre class="field-code">{field.value}</pre>
            </div>
          {:else}
            <div class="field-row" class:long={isLong}>
              <span class="field-icon">{fieldIcon(field.key)}</span>
              <span class="field-key">{field.key}</span>
              <span
                class="field-value"
                class:mono={isMono(field.key)}
                class:wrapped={isLong}
                class:collapsed={isLong && !expanded}
              >
                {field.value}
              </span>
              <div class="field-actions">
                {#if isLong}
                  <button
                    class="icon-btn"
                    title={expanded ? 'Einklappen' : 'Ausklappen'}
                    on:click={() => toggleExpand(`field-${i}`)}
                  >
                    {expanded ? '▲' : '▼'}
                  </button>
                {/if}
                <button
                  class="icon-btn copy-btn"
                  class:copied={copiedKey === `field-${i}`}
                  title="Kopieren"
                  on:click={() => copy(field.value, `field-${i}`)}
                >
                  {copiedKey === `field-${i}` ? '✓' : '⎘'}
                </button>
              </div>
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

  .empty-icon {
    font-size: 40px;
    opacity: 0.4;
  }

  .empty-text {
    font-size: 14px;
    color: var(--text-3);
  }

  .empty-text.error {
    color: var(--red);
    max-width: 420px;
    text-align: center;
    font-family: var(--font-mono);
    font-size: 12px;
  }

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

  .fields {
    padding: 20px 36px 36px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .divider {
    height: 1px;
    background: var(--border);
    margin: 8px 0;
  }

  .field-row {
    display: grid;
    grid-template-columns: 24px 140px 1fr auto;
    align-items: center;
    gap: 12px;
    padding: 9px 14px;
    border-radius: var(--radius);
    transition: background 0.1s;
  }

  .field-row.long {
    align-items: start;
  }

  .field-row.long .field-icon,
  .field-row.long .field-key {
    padding-top: 2px;
  }

  .field-row:hover {
    background: var(--bg-card);
  }

  .password-row {
    background: var(--bg-card);
    border: 1px solid var(--border);
  }

  .password-row:hover {
    background: var(--bg-hover);
  }

  .field-icon {
    font-size: 14px;
    text-align: center;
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

  .field-value.wrapped {
    white-space: pre-wrap;
    word-break: break-all;
    font-size: 13px;
  }

  .field-value.wrapped.collapsed {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    white-space: normal;
  }

  .field-value.mono {
    font-family: var(--font-mono);
    font-size: 12px;
    letter-spacing: 0.03em;
  }

  .field-actions {
    display: flex;
    gap: 4px;
    opacity: 0;
    transition: opacity 0.15s;
    align-self: start;
    padding-top: 1px;
  }

  .field-row:hover .field-actions {
    opacity: 1;
  }

  .icon-btn {
    width: 28px;
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 4px;
    font-size: 13px;
    color: var(--text-2);
    transition: background 0.1s, color 0.1s;
  }

  .icon-btn:hover {
    background: var(--bg-hover);
    color: var(--text-1);
  }

  .copy-btn.copied {
    color: var(--green);
  }

  .spinner {
    width: 24px;
    height: 24px;
    border: 2px solid var(--border);
    border-top-color: var(--accent);
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  /* ── Multi-line block (private key etc.) ── */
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

  .field-block-header .field-key {
    flex: 1;
  }

  .field-block-header .copy-btn {
    opacity: 0;
    transition: opacity 0.15s;
  }

  .field-block:hover .copy-btn {
    opacity: 1;
  }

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
</style>
