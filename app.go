package main

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx       context.Context
	storePath string
}

func NewApp() *App {
	home, _ := os.UserHomeDir()
	return &App{
		storePath: filepath.Join(home, ".password-store"),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

type Entry struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Folder string `json:"folder"`
}

type Field struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type EntryDetail struct {
	Name     string  `json:"name"`
	Password string  `json:"password"`
	Fields   []Field `json:"fields"`
	Error    string  `json:"error,omitempty"`
}

func (a *App) GetEntries() []Entry {
	var entries []Entry
	filepath.Walk(a.storePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && strings.HasPrefix(info.Name(), ".") && path != a.storePath {
			return filepath.SkipDir
		}
		if !info.IsDir() && strings.HasSuffix(path, ".gpg") {
			rel, _ := filepath.Rel(a.storePath, path)
			rel = strings.TrimSuffix(rel, ".gpg")
			folder := filepath.Dir(rel)
			if folder == "." {
				folder = ""
			}
			entries = append(entries, Entry{
				Name:   filepath.Base(rel),
				Path:   rel,
				Folder: folder,
			})
		}
		return nil
	})
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})
	return entries
}

func (a *App) GetEntry(path string) EntryDetail {
	cmd := exec.Command("pass", "show", path)
	out, err := cmd.Output()
	if err != nil {
		return EntryDetail{Name: filepath.Base(path), Error: err.Error()}
	}
	return parseEntry(path, string(out))
}

func parseEntry(name, raw string) EntryDetail {
	detail := EntryDetail{Name: filepath.Base(name)}
	scanner := bufio.NewScanner(strings.NewReader(raw))
	first := true
	var last *Field

	for scanner.Scan() {
		line := scanner.Text()

		if first {
			detail.Password = line
			first = false
			continue
		}

		// Continuation line: starts with whitespace → append to previous field
		if last != nil && len(line) > 0 && (line[0] == ' ' || line[0] == '\t') {
			trimmed := strings.TrimSpace(line)
			if last.Value == "" {
				last.Value = trimmed
			} else {
				last.Value += "\n" + trimmed
			}
			continue
		}

		if strings.TrimSpace(line) == "" {
			last = nil
			continue
		}

		if idx := strings.Index(line, ":"); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			value := strings.TrimSpace(line[idx+1:])
			detail.Fields = append(detail.Fields, Field{Key: key, Value: value})
		} else {
			detail.Fields = append(detail.Fields, Field{Key: "note", Value: strings.TrimSpace(line)})
		}
		last = &detail.Fields[len(detail.Fields)-1]
	}
	return detail
}

func (a *App) CopyToClipboard(text string) {
	runtime.ClipboardSetText(a.ctx, text)
}

func (a *App) GetStorePath() string {
	return a.storePath
}
