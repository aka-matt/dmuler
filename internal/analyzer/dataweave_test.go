package analyzer

import (
	"testing"
)

func TestDataWeaveComplexityChecker(t *testing.T) {
	checker := &DataWeaveComplexityChecker{}
	if checker.Name() != "dataweave" {
		t.Errorf("expected name 'dataweave', got '%s'", checker.Name())
	}
}