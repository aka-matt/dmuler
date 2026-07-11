package analyzer

import (
	"testing"
)

func TestConfigChecker(t *testing.T) {
	checker := &ConfigChecker{}
	if checker.Name() != "config" {
		t.Errorf("expected name 'config', got '%s'", checker.Name())
	}
}