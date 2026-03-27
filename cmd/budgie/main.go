package main

import (
	"fmt"
	"os"

	"github.com/feverdream-dev/budgie/pkg/version"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "version":
		fmt.Println(version.String())
	case "daemon":
		fmt.Println("budgie daemon: not yet implemented (Phase 2)")
		os.Exit(1)
	case "status":
		fmt.Println("budgie status: not yet implemented (Phase 2)")
		os.Exit(1)
	case "deploy":
		fmt.Println("budgie deploy: not yet implemented (Phase 2)")
		os.Exit(1)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Budgie - distributed container runtime for LAN and edge")
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  budgie version    Show version information")
	fmt.Fprintln(os.Stderr, "  budgie daemon     Start the Budgie agent")
	fmt.Fprintln(os.Stderr, "  budgie status     Show cluster and node status")
	fmt.Fprintln(os.Stderr, "  budgie deploy     Deploy a workload from budgie.yaml")
	fmt.Fprintln(os.Stderr, "  budgie nodes      List cluster members")
	fmt.Fprintln(os.Stderr, "  budgie join       Join a cluster")
	fmt.Fprintln(os.Stderr, "  budgie leave      Leave the cluster")
}
