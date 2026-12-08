package version

import "testing"

func TestString(t *testing.T) {
	oldVersion, oldCommit, oldDate := Version, Commit, Date
	defer func() {
		Version, Commit, Date = oldVersion, oldCommit, oldDate
	}()
	Version, Commit, Date = "1.2.3", "abc123", "2026-12-08T00:00:00Z"
	want := "1.2.3 (commit abc123, built 2026-12-08T00:00:00Z)"
	if got := String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if Version == "" || Commit == "" || Date == "" {
		t.Fatal("build identity fields must be non-empty")
	}
}
