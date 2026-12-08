// Package version holds the build identity for the simulator. The values are
// variables so a release build can stamp them with -ldflags.
package version

var (
	// Version is the release version. It is overridden at build time.
	Version = "0.2.0"
	// Commit is the short git commit. It is overridden at build time.
	Commit = "dev"
	// Date is the UTC build time. It is overridden at build time.
	Date = "unknown"
)

// String renders the full build identity.
func String() string {
	return Version + " (commit " + Commit + ", built " + Date + ")"
}
