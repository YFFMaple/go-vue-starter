package model

import (
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	FileUpload   = "system:file:upload"
	FileList     = "system:file:list"
	FileDownload = "system:file:download"
	FileDelete   = "system:file:delete"
	FilePending  = "pending"
	FileReady    = "ready"
	FileRemoved  = "removed"
)

type File struct {
	ID         uint64    `json:"id,string"`
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	UploaderID uint64    `json:"uploaderId,string"`
	CreatedAt  time.Time `json:"createdAt"`
	ObjectKey  string    `json:"-"`
	State      string    `json:"-"`
}

func ValidFileName(name string) bool {
	if !utf8.ValidString(name) || len(name) > 255 || !filepath.IsLocal(name) || strings.TrimSpace(name) != name || strings.HasSuffix(name, ".") || strings.ContainsAny(name, `/\:*?"<>|`) {
		return false
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	stem, _, _ := strings.Cut(name, ".")
	stem = strings.ToUpper(strings.TrimSpace(stem))
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return false
	}
	return !(len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '1' && stem[3] <= '9')
}
