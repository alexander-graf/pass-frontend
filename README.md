# pass-frontend

A native desktop vault browser for [pass](https://www.passwordstore.org/), the standard Unix password manager.

Built with Go + [Wails](https://wails.io/) + Svelte. Looks and feels like opening a Bitwarden vault — but your secrets never leave your machine.

---

## Features

- **Elegant dark UI** — vault-style two-panel layout: entry list left, details right
- **Live search** with `Escape` to clear
- **Two views** — flat list and collapsible tree, switchable via toggle
- **Keyboard navigation** — `↑` / `↓` to move, `Enter` to open, `Escape` to clear search
- **Decrypts on demand** via `pass show` — your GPG key and passphrase stay on your machine, never touch the app
- **Per-field copy** with visual confirmation
- **Smart rendering** by field type:
  - Multi-line values (SSH private keys, certificates) → scrollable code block
  - Long single-line values → inline with expand/collapse toggle
  - Entry `type:` shown as a badge in the header
  - Field icons auto-assigned by key name; unknown fields render gracefully
- **Schema-free** — no hardcoded entry types. New field names (passkeys, hardware tokens, anything) appear automatically without touching the code

---

## How it works

pass-frontend reads `~/.password-store`, lists all `.gpg` files, and calls `pass show <entry>` on demand to decrypt. The GPG pinentry dialog handles the passphrase exactly as it would in the terminal — the app never sees it.

```
~/.password-store/
├── personal/
│   └── github.gpg          ← decrypted on click via `pass show`
└── work/
    └── server/
        └── vps-prod.gpg
```

---

## Entry format

The first line is always the main secret (password, passphrase, token). Everything after follows `key: value` conventions:

```
my-secret-passphrase
type: ssh-key
private-key:
  -----BEGIN OPENSSH PRIVATE KEY-----
  b3BlbnNzaC1rZXkAAAA...
  -----END OPENSSH PRIVATE KEY-----
public-key: ssh-ed25519 AAAAC3NzaC1lZDI1NTE5... user@host
fingerprint: SHA256:abc123...
host: 203.0.113.42
user: deploy
notes: Hetzner CX21, Frankfurt
```

Multi-line values use indented continuation lines (2+ leading spaces). The parser handles this automatically.

**Common field names and their icons:**

| Key | Icon | Key | Icon |
|---|---|---|---|
| `login`, `username` | 👤 | `public-key` | 🔓 |
| `url`, `website` | 🌐 | `fingerprint` | 🔏 |
| `email` | ✉️ | `comment` | 💬 |
| `otp`, `totp` | ⏱️ | `scopes` | 🎛️ |
| `note`, `notes` | 📝 | `expires` | 📅 |

The `type:` field renders as a colored badge in the entry header rather than a regular row.

---

## Requirements

- Linux (tested on Arch, Debian/Ubuntu)
- [pass](https://www.passwordstore.org/) configured and working in your terminal
- GPG set up — `pass show <entry>` works from your terminal
- For building: Go ≥ 1.21, [Wails v2](https://wails.io/docs/gettingstarted/installation), Node.js

---

## Build

```bash
# Install Wails CLI (if not already installed)
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Clone
git clone https://github.com/alexander-graf/pass-frontend.git
cd pass-frontend

# Build — Arch Linux / webkit2gtk-4.1
wails build -tags webkit2_41

# Build — Debian / Ubuntu / webkit2gtk-4.0
wails build

# Binary lands at:
./build/bin/pass-frontend
```

### Development mode (hot reload)

```bash
wails dev -tags webkit2_41   # Arch
wails dev                    # Debian/Ubuntu
```

Changes to `.svelte` and `.css` files hot-reload instantly in the running window. Go changes trigger a backend restart.

---

## Install system-wide

```bash
sudo cp build/bin/pass-frontend /usr/local/bin/pass-ui
pass-ui
```

---

## Architecture

```
pass-frontend/
├── main.go               # Wails app setup, window config
├── app.go                # Go backend: store scanning, decryption, clipboard
└── frontend/
    └── src/
        ├── App.svelte            # Root layout, entry selection state
        └── lib/
            ├── Sidebar.svelte    # Search, tree/flat view, keyboard navigation
            └── EntryView.svelte  # Field rendering, copy, multi-line code blocks
```

**Go backend** (`app.go`) exposes three methods to the frontend via Wails bindings:

| Method | Description |
|---|---|
| `GetEntries()` | Walks `~/.password-store`, returns all entries with path and folder |
| `GetEntry(path)` | Calls `pass show`, parses the result into password + typed fields |
| `CopyToClipboard(text)` | Writes to system clipboard via Wails runtime |

The frontend renders whatever fields come back — adding a new entry type requires zero code changes.

---

## Security notes

- Decryption happens via `pass show`, which invokes `gpg` — the standard toolchain you already trust
- The app never stores, caches, or logs decrypted content
- No network access, no telemetry
- The GPG passphrase is handled by your system's pinentry, not by this app

---

## Roadmap

- [ ] Create and edit entries from within the app
- [ ] TOTP live countdown for `otp:` fields
- [ ] Configurable store path and ignored folders
- [ ] macOS and Windows builds

---

## License

MIT — see [LICENSE](LICENSE)
