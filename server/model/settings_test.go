package model

import (
	"strings"
	"testing"
)

func TestParameterValues(t *testing.T) {
	for _, tc := range []struct {
		kind, value string
		ok          bool
	}{
		{"integer", "9223372036854775807", true}, {"integer", "9223372036854775808", false}, {"integer", "1.2", false}, {"integer", "01", false},
		{"number", "-0.5e2", true}, {"number", "NaN", false}, {"number", "1e999", false}, {"number", "0x1p3", false},
		{"boolean", "false", true}, {"boolean", "1", false}, {"string", "  ", false}, {"string", strings.Repeat("字", 1024), true}, {"string", strings.Repeat("字", 1025), false}, {"other", "1", false},
	} {
		if (Parameter{Type: tc.kind, Value: tc.value}).ValidValue() != tc.ok {
			t.Errorf("%s %q", tc.kind, tc.value)
		}
	}
}
func TestParameterKeys(t *testing.T) {
	for _, key := range []string{"ui.page-size", "report.default_limit", strings.Repeat("a", 64)} {
		if !ValidParameterKey(key) {
			t.Errorf("rejected %q", key)
		}
	}
	for _, key := range []string{"", "UI.title", "a..b", "app.api_key", "db.url", "auth.signing-key", "app.pass_word", "app.token", "jwt.key", strings.Repeat("a", 65)} {
		if ValidParameterKey(key) {
			t.Errorf("accepted %q", key)
		}
	}
}
