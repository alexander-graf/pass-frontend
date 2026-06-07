package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Settings is the persisted user configuration.
type Settings struct {
	IgnoredFolders []string `json:"ignoredFolders"`
}

// loadConfig reads the on-disk config into the App. Missing/invalid config is
// treated as empty defaults — never fatal.
func (a *App) loadConfig() {
	data, err := os.ReadFile(a.configPath)
	if err != nil {
		return
	}
	var s Settings
	if json.Unmarshal(data, &s) != nil {
		return
	}
	a.ignoredFolders = normalizeFolders(s.IgnoredFolders)
}

// saveConfig writes the current settings to disk, creating the directory if needed.
func (a *App) saveConfig() error {
	if err := os.MkdirAll(filepath.Dir(a.configPath), 0o700); err != nil {
		return err
	}
	s := Settings{IgnoredFolders: a.ignoredFolders}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.configPath, data, 0o600)
}

// GetSettings returns the current settings to the frontend.
func (a *App) GetSettings() Settings {
	return Settings{IgnoredFolders: a.ignoredFolders}
}

// SetIgnoredFolders replaces the ignored-folder list and persists it.
func (a *App) SetIgnoredFolders(folders []string) error {
	a.ignoredFolders = normalizeFolders(folders)
	return a.saveConfig()
}

// isFolderIgnored reports whether a folder (or any of its parents) is hidden.
// Ignoring "work" also hides "work/ssh".
func (a *App) isFolderIgnored(folder string) bool {
	if folder == "" {
		return false
	}
	for _, ig := range a.ignoredFolders {
		if folder == ig || strings.HasPrefix(folder, ig+"/") {
			return true
		}
	}
	return false
}

// normalizeFolders trims, drops empties, and de-duplicates a folder list.
func normalizeFolders(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, f := range in {
		f = strings.Trim(strings.TrimSpace(f), "/")
		if f == "" || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}
