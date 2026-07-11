package analyzer

import (
    "testing"
)

func TestNamingChecker(t *testing.T) {
    checker := &NamingChecker{}
    if checker.Name() != "naming" {
        t.Errorf("expected name 'naming', got '%s'", checker.Name())
    }
}