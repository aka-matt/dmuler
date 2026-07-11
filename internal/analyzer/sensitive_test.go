package analyzer

import (
	"testing"
)

func TestSensitiveInfoChecker(t *testing.T) {
	checker := &SensitiveInfoChecker{}
	if checker.Name() != "sensitive" {
		t.Errorf("expected name 'sensitive', got '%s'", checker.Name())
	}
}