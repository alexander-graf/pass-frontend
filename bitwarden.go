package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os/exec"
	"strings"
	"unicode"
)

// ── Data types ────────────────────────────────────────────

type BwStatusResult struct {
	Status    string `json:"status"`    // "unauthenticated" | "locked" | "unlocked" | "error"
	LastSync  string `json:"lastSync"`
	UserEmail string `json:"userEmail"`
	ServerUrl string `json:"serverUrl"`
	Error     string `json:"error,omitempty"`
}

type BwOpResult struct {
	Ok    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

type BwItemsResult struct {
	Items []BwItem `json:"items"`
	Error string   `json:"error,omitempty"`
}

type BwUri struct {
	Uri string `json:"uri"`
}

type BwLoginData struct {
	Uris     []BwUri `json:"uris"`
	Username string  `json:"username"`
	Password string  `json:"password"`
	Totp     string  `json:"totp"`
}

type BwField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Type  int    `json:"type"` // 0=text, 1=hidden, 2=boolean
}

type BwItem struct {
	Id       string       `json:"id"`
	FolderId string       `json:"folderId"`
	Type     int          `json:"type"` // 1=login, 2=note, 3=card, 4=identity
	Name     string       `json:"name"`
	Notes    string       `json:"notes"`
	Favorite bool         `json:"favorite"`
	Login    *BwLoginData `json:"login"`
	Fields   []BwField    `json:"fields"`
	Folder   string       `json:"folder"` // resolved
}

type BwFolder struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

// ── Status ────────────────────────────────────────────────

// BwGetStatus returns the current vault status.
// If we already have an active session in memory, we trust it — no subprocess needed.
func (a *App) BwGetStatus() BwStatusResult {
	if a.bwSession != "" {
		return BwStatusResult{
			Status:    "unlocked",
			UserEmail: a.bwUserEmail,
			ServerUrl: a.bwServerUrl,
			LastSync:  a.bwLastSync,
		}
	}

	out, err := exec.Command("bw", "status").Output()
	if err != nil {
		return BwStatusResult{Status: "error", Error: "bw nicht gefunden. Bitte Bitwarden CLI installieren (pacman -S bitwarden-cli)."}
	}
	var s BwStatusResult
	if err := json.Unmarshal(out, &s); err != nil {
		return BwStatusResult{Status: "error", Error: "Ungültige Ausgabe von bw status: " + string(out)}
	}
	return s
}

// ── Auth ──────────────────────────────────────────────────

func (a *App) BwLogin(server, email, password string) BwOpResult {
	if server != "" {
		if out, err := exec.Command("bw", "config", "server", server).CombinedOutput(); err != nil {
			return BwOpResult{Ok: false, Error: strings.TrimSpace(string(out))}
		}
	}

	token, err := bwRunRaw([]string{"login", email, "--raw"}, password)
	if err != nil {
		// Already authenticated on disk from a previous session → just unlock.
		if strings.Contains(strings.ToLower(err.Error()), "already logged in") {
			return a.BwUnlock(password)
		}
		return BwOpResult{Ok: false, Error: err.Error()}
	}
	a.bwSession = token
	a.bwUserEmail = email
	a.bwServerUrl = server
	a.bwFetchLastSync()
	return BwOpResult{Ok: true}
}

func (a *App) BwUnlock(password string) BwOpResult {
	token, err := bwRunRaw([]string{"unlock", "--raw"}, password)
	if err != nil {
		return BwOpResult{Ok: false, Error: err.Error()}
	}
	a.bwSession = token
	// Fetch email/server from status if not yet known
	if a.bwUserEmail == "" {
		if out, e := exec.Command("bw", "status").Output(); e == nil {
			var s BwStatusResult
			if json.Unmarshal(out, &s) == nil {
				a.bwUserEmail = s.UserEmail
				a.bwServerUrl = s.ServerUrl
			}
		}
	}
	a.bwFetchLastSync()
	return BwOpResult{Ok: true}
}

func (a *App) BwLock() {
	exec.Command("bw", "lock").Run()
	a.bwSession = ""
	a.bwItems = nil
}

// bwRunRaw runs a bw command that outputs a session token via --raw.
// Inserts the password as the last positional arg before --raw, which
// is the most reliable approach across bw CLI versions.
// e.g. ["unlock", "--raw"] + "pw" → bw unlock pw --raw
//      ["login", "em@x", "--raw"] + "pw" → bw login em@x pw --raw
func bwRunRaw(args []string, password string) (string, error) {
	// Build arg list: insert password before --raw
	final := make([]string, 0, len(args)+1)
	inserted := false
	for _, a := range args {
		if a == "--raw" && !inserted {
			final = append(final, password)
			inserted = true
		}
		final = append(final, a)
	}
	if !inserted {
		final = append(final, password)
	}

	cmd := exec.Command("bw", final...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = "Fehlgeschlagen — Passwort oder E-Mail prüfen."
		}
		return "", &bwError{msg}
	}
	token := strings.TrimSpace(string(out))
	if token == "" {
		return "", &bwError{"Kein Session-Token erhalten — bw status prüfen."}
	}
	return token, nil
}

type bwError struct{ msg string }

func (e *bwError) Error() string { return e.msg }

func (a *App) bwFetchLastSync() {
	if out, err := exec.Command("bw", "status").Output(); err == nil {
		var s BwStatusResult
		if json.Unmarshal(out, &s) == nil && s.LastSync != "" {
			a.bwLastSync = s.LastSync
		}
	}
}

// ── Items ─────────────────────────────────────────────────

func (a *App) BwSync() BwOpResult {
	if a.bwSession == "" {
		return BwOpResult{Ok: false, Error: "Nicht entsperrt"}
	}
	var stderr bytes.Buffer
	cmd := exec.Command("bw", "sync", "--session", a.bwSession)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return BwOpResult{Ok: false, Error: strings.TrimSpace(stderr.String())}
	}
	a.bwFetchLastSync()
	return BwOpResult{Ok: true}
}

func (a *App) BwListItems() BwItemsResult {
	if a.bwSession == "" {
		return BwItemsResult{Error: "Nicht entsperrt"}
	}

	// Resolve folder names
	folderMap := map[string]string{}
	if fout, err := exec.Command("bw", "list", "folders", "--session", a.bwSession).Output(); err == nil {
		var folders []BwFolder
		if json.Unmarshal(fout, &folders) == nil {
			for _, f := range folders {
				folderMap[f.Id] = f.Name
			}
		}
	}

	var stderr bytes.Buffer
	cmd := exec.Command("bw", "list", "items", "--session", a.bwSession)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = "bw list items fehlgeschlagen"
		}
		return BwItemsResult{Error: msg}
	}

	var items []BwItem
	if jsonErr := json.Unmarshal(out, &items); jsonErr != nil {
		return BwItemsResult{Error: "JSON-Fehler: " + jsonErr.Error() + " (output: " + truncate(string(out), 120) + ")"}
	}

	for i := range items {
		if name, ok := folderMap[items[i].FolderId]; ok {
			items[i].Folder = name
		}
	}
	a.bwItems = items
	return BwItemsResult{Items: items}
}

func (a *App) BwGetFolders() []BwFolder {
	if a.bwSession == "" {
		return nil
	}
	out, err := exec.Command("bw", "list", "folders", "--session", a.bwSession).Output()
	if err != nil {
		return nil
	}
	var folders []BwFolder
	if json.Unmarshal(out, &folders) != nil {
		return nil
	}
	result := make([]BwFolder, 0, len(folders))
	for _, f := range folders {
		if f.Name != "No Folder" && f.Id != "null" {
			result = append(result, f)
		}
	}
	a.bwFolders = result
	return result
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// ── Copy to pass ──────────────────────────────────────────

func (a *App) BwCopyToPass(itemId, passPath string) BwOpResult {
	if a.bwSession == "" {
		return BwOpResult{Ok: false, Error: "Nicht entsperrt"}
	}
	if err := validateStorePath(passPath); err != nil {
		return BwOpResult{Ok: false, Error: err.Error()}
	}

	var found *BwItem
	for i := range a.bwItems {
		if a.bwItems[i].Id == itemId {
			found = &a.bwItems[i]
			break
		}
	}
	if found == nil {
		var stderr bytes.Buffer
		cmd := exec.Command("bw", "get", "item", itemId, "--session", a.bwSession)
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return BwOpResult{Ok: false, Error: strings.TrimSpace(stderr.String())}
		}
		var item BwItem
		if json.Unmarshal(out, &item) != nil {
			return BwOpResult{Ok: false, Error: "Fehler beim Lesen des Eintrags"}
		}
		found = &item
	}

	content := bwBuildPassContent(*found)
	cmd := exec.Command("pass", "insert", "-f", "-m", passPath)
	cmd.Stdin = strings.NewReader(content)
	if out, err := cmd.CombinedOutput(); err != nil {
		return BwOpResult{Ok: false, Error: strings.TrimSpace(string(out))}
	}
	return BwOpResult{Ok: true}
}

func bwBuildPassContent(item BwItem) string {
	var sb strings.Builder

	switch item.Type {
	case 1: // Login
		if item.Login != nil {
			sb.WriteString(item.Login.Password + "\n")
			if item.Login.Username != "" {
				sb.WriteString("login: " + item.Login.Username + "\n")
			}
			for _, u := range item.Login.Uris {
				if u.Uri != "" {
					sb.WriteString("url: " + u.Uri + "\n")
				}
			}
			if item.Login.Totp != "" {
				sb.WriteString("otp: " + item.Login.Totp + "\n")
			}
		} else {
			sb.WriteString("\n")
		}
	default:
		sb.WriteString("\n")
	}

	for _, f := range item.Fields {
		if f.Name == "" || f.Value == "" {
			continue
		}
		key := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(f.Name), " ", "-"))
		sb.WriteString(key + ": " + f.Value + "\n")
	}

	if item.Notes != "" {
		lines := strings.Split(strings.TrimRight(item.Notes, "\n"), "\n")
		if len(lines) == 1 {
			sb.WriteString("notes: " + lines[0] + "\n")
		} else {
			sb.WriteString("notes:\n")
			for _, l := range lines {
				sb.WriteString("  " + l + "\n")
			}
		}
	}

	return sb.String()
}

// ── Path suggestion ───────────────────────────────────────

func (a *App) BwSuggestPath(name, folder string) string {
	slug := bwSlugify(name)
	if folder != "" && folder != "No Folder" {
		return bwSlugify(folder) + "/" + slug
	}
	return slug
}

func bwSlugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var out []rune
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			out = append(out, r)
		case r == '/' || r == '.':
			out = append(out, r)
		case len(out) > 0 && out[len(out)-1] != '-' && out[len(out)-1] != '/':
			out = append(out, '-')
		}
	}
	return strings.Trim(string(out), "-")
}

// ── CRUD ──────────────────────────────────────────────────

// BwItemInput is the form data for create/edit.
type BwItemInput struct {
	Name       string    `json:"name"`
	FolderName string    `json:"folderName"`
	Password   string    `json:"password"`
	Username   string    `json:"username"`
	Urls       []string  `json:"urls"`
	Totp       string    `json:"totp"`
	Fields     []BwField `json:"fields"`
	Notes      string    `json:"notes"`
	Type       int       `json:"type"` // 1=login, 2=note
}

// Internal BW JSON structure required by bw create/edit
type bwItemPayload struct {
	OrganizationId interface{}    `json:"organizationId"`
	CollectionIds  []string       `json:"collectionIds"`
	FolderId       interface{}    `json:"folderId"`
	Type           int            `json:"type"`
	Name           string         `json:"name"`
	Notes          interface{}    `json:"notes"`
	Favorite       bool           `json:"favorite"`
	Fields         []bwFieldJSON  `json:"fields"`
	Login          interface{}    `json:"login"`
	SecureNote     interface{}    `json:"secureNote"`
	Card           interface{}    `json:"card"`
	Identity       interface{}    `json:"identity"`
	Reprompt       int            `json:"reprompt"`
}

type bwLoginPayload struct {
	Uris     []bwUriJSON `json:"uris"`
	Username string      `json:"username"`
	Password string      `json:"password"`
	Totp     interface{} `json:"totp"`
}

type bwUriJSON struct {
	Match interface{} `json:"match"`
	Uri   string      `json:"uri"`
}

type bwFieldJSON struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Type  int    `json:"type"`
}

type bwSecureNotePayload struct {
	Type int `json:"type"`
}

func (a *App) BwCreateItem(input BwItemInput) BwOpResult {
	if a.bwSession == "" {
		return BwOpResult{Ok: false, Error: "Nicht entsperrt"}
	}
	payload, err := a.bwBuildPayload("", input)
	if err != nil {
		return BwOpResult{Ok: false, Error: err.Error()}
	}
	return a.bwRunCreate("item", payload)
}

func (a *App) BwUpdateItem(itemId string, input BwItemInput) BwOpResult {
	if a.bwSession == "" {
		return BwOpResult{Ok: false, Error: "Nicht entsperrt"}
	}
	payload, err := a.bwBuildPayload(itemId, input)
	if err != nil {
		return BwOpResult{Ok: false, Error: err.Error()}
	}

	jsonBytes, _ := json.Marshal(payload)
	encoded := bwEncode(jsonBytes)

	var stderr bytes.Buffer
	cmd := exec.Command("bw", "edit", "item", itemId, encoded, "--session", a.bwSession)
	cmd.Stderr = &stderr
	if out, err := cmd.Output(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(string(out))
		}
		return BwOpResult{Ok: false, Error: msg}
	}
	return BwOpResult{Ok: true}
}

func (a *App) BwDeleteItem(itemId string) BwOpResult {
	if a.bwSession == "" {
		return BwOpResult{Ok: false, Error: "Nicht entsperrt"}
	}
	var stderr bytes.Buffer
	cmd := exec.Command("bw", "delete", "item", itemId, "--session", a.bwSession)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = "Löschen fehlgeschlagen"
		}
		return BwOpResult{Ok: false, Error: msg}
	}
	// Remove from cache
	filtered := a.bwItems[:0]
	for _, it := range a.bwItems {
		if it.Id != itemId {
			filtered = append(filtered, it)
		}
	}
	a.bwItems = filtered
	return BwOpResult{Ok: true}
}

func (a *App) bwBuildPayload(itemId string, input BwItemInput) (bwItemPayload, error) {
	itemType := input.Type
	if itemType == 0 {
		itemType = 1
	}

	var folderID interface{}
	if input.FolderName != "" {
		id, err := a.bwResolveFolderID(input.FolderName)
		if err != nil {
			return bwItemPayload{}, err
		}
		if id != "" {
			folderID = id
		}
	}

	fields := make([]bwFieldJSON, 0, len(input.Fields))
	for _, f := range input.Fields {
		if f.Name != "" {
			fields = append(fields, bwFieldJSON{Name: f.Name, Value: f.Value, Type: f.Type})
		}
	}

	var notes interface{}
	if input.Notes != "" {
		notes = input.Notes
	}

	p := bwItemPayload{
		OrganizationId: nil,
		CollectionIds:  []string{},
		FolderId:       folderID,
		Type:           itemType,
		Name:           input.Name,
		Notes:          notes,
		Favorite:       false,
		Fields:         fields,
		Reprompt:       0,
	}

	switch itemType {
	case 1: // Login
		uris := make([]bwUriJSON, 0)
		for _, u := range input.Urls {
			if u != "" {
				uris = append(uris, bwUriJSON{Match: nil, Uri: u})
			}
		}
		var totp interface{}
		if input.Totp != "" {
			totp = input.Totp
		}
		p.Login = bwLoginPayload{
			Uris:     uris,
			Username: input.Username,
			Password: input.Password,
			Totp:     totp,
		}
	case 2: // Secure note
		p.SecureNote = bwSecureNotePayload{Type: 0}
	}

	return p, nil
}

func (a *App) bwRunCreate(objectType string, payload interface{}) BwOpResult {
	jsonBytes, _ := json.Marshal(payload)
	encoded := bwEncode(jsonBytes)

	var stderr bytes.Buffer
	cmd := exec.Command("bw", "create", objectType, encoded, "--session", a.bwSession)
	cmd.Stderr = &stderr
	if out, err := cmd.Output(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(string(out))
		}
		return BwOpResult{Ok: false, Error: msg}
	}
	return BwOpResult{Ok: true}
}

func (a *App) bwResolveFolderID(name string) (string, error) {
	if name == "" {
		return "", nil
	}
	// Check cached folders
	for _, f := range a.bwFolders {
		if strings.EqualFold(f.Name, name) {
			return f.Id, nil
		}
	}
	// Refresh folder list
	if out, err := exec.Command("bw", "list", "folders", "--session", a.bwSession).Output(); err == nil {
		var folders []BwFolder
		if json.Unmarshal(out, &folders) == nil {
			a.bwFolders = folders
			for _, f := range folders {
				if strings.EqualFold(f.Name, name) {
					return f.Id, nil
				}
			}
		}
	}
	// Create new folder
	folderJSON, _ := json.Marshal(map[string]string{"name": name})
	encoded := bwEncode(folderJSON)
	var stderr bytes.Buffer
	cmd := exec.Command("bw", "create", "folder", encoded, "--session", a.bwSession)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", &bwError{strings.TrimSpace(stderr.String())}
	}
	var newFolder BwFolder
	if json.Unmarshal(out, &newFolder) == nil && newFolder.Id != "" {
		a.bwFolders = append(a.bwFolders, newFolder)
		return newFolder.Id, nil
	}
	return "", &bwError{"Ordner konnte nicht erstellt werden"}
}

// bwEncode base64-encodes JSON for bw create/edit commands (same as `bw encode`).
func bwEncode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}
