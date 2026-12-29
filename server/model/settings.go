package model

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	DictionaryList   = "system:dictionary:list"
	DictionaryManage = "system:dictionary:manage"
	ParameterList    = "system:parameter:list"
	ParameterManage  = "system:parameter:manage"
)

type Dictionary struct {
	ID        uint64 `json:"id,string"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Enabled   bool   `json:"enabled"`
	Version   uint32 `json:"version"`
}
type DictionaryOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
type DictionaryItem struct {
	ID               uint64 `json:"id,string"`
	DictionaryID     uint64 `json:"dictionaryId,string"`
	DictionaryOption `gorm:"embedded"`
	SortOrder        int    `json:"sortOrder"`
	Enabled          bool   `json:"enabled"`
	Version          uint32 `json:"version"`
}
type Parameter struct {
	ID      uint64 `json:"id,string"`
	Key     string `json:"key" gorm:"column:param_key"`
	Name    string `json:"name"`
	Type    string `json:"type" gorm:"column:value_type"`
	Value   string `json:"value"`
	Version uint32 `json:"version"`
}

var settingCode = regexp.MustCompile(`^[a-z][a-z0-9]*([._-][a-z0-9]+)*$`)
var sensitiveKey = regexp.MustCompile(`password|passwd|passphrase|pwd|secret|token|credential|apikey|privatekey|accesskey|signingkey|encryptionkey|auth|cookie|session|jwt|dsn|database|redis|smtp|pem|certificate|^db`)
var decimalValue = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

func ValidSettingCode(code string) bool { return len(code) <= 64 && settingCode.MatchString(code) }
func ValidParameterKey(key string) bool {
	return ValidSettingCode(key) && !sensitiveKey.MatchString(strings.NewReplacer(".", "", "-", "", "_", "").Replace(key))
}
func (p Parameter) ValidValue() bool {
	if strings.TrimSpace(p.Value) == "" || utf8.RuneCountInString(p.Value) > 1024 {
		return false
	}
	switch p.Type {
	case "string":
		return true
	case "boolean":
		return p.Value == "true" || p.Value == "false"
	case "integer":
		n, err := strconv.ParseInt(p.Value, 10, 64)
		return err == nil && strconv.FormatInt(n, 10) == p.Value
	case "number":
		n, err := strconv.ParseFloat(p.Value, 64)
		return err == nil && !math.IsInf(n, 0) && decimalValue.MatchString(p.Value)
	}
	return false
}
