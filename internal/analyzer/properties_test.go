package analyzer

import (
	"testing"
)

func TestPropertiesChecker(t *testing.T) {
	checker := &PropertiesChecker{}
	if checker.Name() != "properties" {
		t.Errorf("expected name 'properties', got '%s'", checker.Name())
	}
}