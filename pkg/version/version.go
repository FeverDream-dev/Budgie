package version

import "fmt"

var (
	Version   = "0.0.0-dev"
	GitCommit = "none"
	BuildDate = "unknown"
)

func String() string {
	return fmt.Sprintf("Budgie %s (commit: %s, built: %s)", Version, GitCommit, BuildDate)
}
