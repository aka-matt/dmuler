package analyzer

import (
	"testing"
)

func TestErrorHandlerChecker(t *testing.T) {
	checker := &ErrorHandlerChecker{}
	if checker.Name() != "errorhandler" {
		t.Errorf("expected name 'errorhandler', got '%s'", checker.Name())
	}
}