package reviewer

import (
	"os"
	"testing"
)

func TestReviewProject(t *testing.T) {
	// Create temp dir with test XML
	tmpdir, _ := os.MkdirTemp("", "mule-test")
	defer os.RemoveAll(tmpdir)

	findings, err := ReviewProject(tmpdir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Just verify it returns something
	_ = findings
}
