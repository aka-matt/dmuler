package models

import "testing"

func TestFindingSeverity(t *testing.T) {
    f := Finding{
        Severity: SeverityError,
        Category: CategorySecurity,
        Message:  "test",
        File:     "test.xml",
        Line:     10,
    }
    if f.Severity != SeverityError {
        t.Errorf("expected SeverityError, got %v", f.Severity)
    }
}
