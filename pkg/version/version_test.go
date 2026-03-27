package version

import "testing"

func TestString(t *testing.T) {
	original := Version
	originalCommit := GitCommit
	originalDate := BuildDate
	Version = "1.0.0"
	GitCommit = "abc1234"
	BuildDate = "2026-01-01T00:00:00Z"
	defer func() {
		Version = original
		GitCommit = originalCommit
		BuildDate = originalDate
	}()

	s := String()
	expected := "Budgie 1.0.0 (commit: abc1234, built: 2026-01-01T00:00:00Z)"
	if s != expected {
		t.Errorf("String() = %q, want %q", s, expected)
	}
}

func TestStringDefaults(t *testing.T) {
	original := Version
	originalCommit := GitCommit
	originalDate := BuildDate
	Version = "0.0.0-dev"
	GitCommit = "none"
	BuildDate = "unknown"
	defer func() {
		Version = original
		GitCommit = originalCommit
		BuildDate = originalDate
	}()

	s := String()
	if s == "" {
		t.Error("String() should not be empty")
	}
	if len(s) < 10 {
		t.Errorf("String() = %q is too short", s)
	}
}
