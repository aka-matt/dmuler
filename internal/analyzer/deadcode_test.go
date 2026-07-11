package analyzer

import (
	"testing"
)

func TestDeadCodeChecker(t *testing.T) {
	checker := &DeadCodeChecker{}
	if checker.Name() != "deadcode" {
		t.Errorf("expected name 'deadcode', got '%s'", checker.Name())
	}
}