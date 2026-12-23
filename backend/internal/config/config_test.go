package config

import (
	"testing"
	"time"
)

func TestTranslateTimeout(t *testing.T) {
	for value, want := range map[string]time.Duration{"": 0, "15m": 15 * time.Minute, "90": 0, "-5s": 0, "x": 0} {
		t.Setenv("TRANSLATE_TIMEOUT", value)
		if got := Load().TranslateTimeout; got != want {
			t.Errorf("TRANSLATE_TIMEOUT=%q gave %v, want %v", value, got, want)
		}
	}
}
