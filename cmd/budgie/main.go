package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/feverdream-dev/budgie/internal/agent"
	"github.com/feverdream-dev/budgie/internal/config"
	"github.com/feverdream-dev/budgie/pkg/version"
)

var rootCmd = &cobra.Command{
	Use:           "budgie",
	Short:         "Distributed container runtime for LAN and edge",
	SilenceUsage:  true,
	SilenceErrors: true,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version.String())
	},
}

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Start the Budgie agent",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.DefaultConfig()
		if configPath != "" {
			loaded, err := config.LoadFile(configPath)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			cfg = loaded
		}
		if bindAddr != "" {
			cfg.API.BindAddress = bindAddr
		}
		if apiPort != 0 {
			cfg.API.Port = apiPort
		}
		if logLevel != "" {
			cfg.Logging.Level = logLevel
		}

		a, err := agent.New(cfg)
		if err != nil {
			return err
		}
		defer a.Close()
		return a.Run(cmd.Context())
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show cluster and node status",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("budgie status: connecting to local agent...")
		return nil
	},
}

var deployCmd = &cobra.Command{
	Use:   "deploy <file>",
	Short: "Deploy a workload from budgie.yaml",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.DefaultConfig()
		wl, err := config.ParseFile(args[0])
		if err != nil {
			return fmt.Errorf("parse budgie.yaml: %w", err)
		}
		fmt.Printf("Deploying %s (%s) with %d replicas\n", wl.App, wl.Image, wl.Replicas)
		_ = cfg
		return nil
	},
}

var nodesCmd = &cobra.Command{
	Use:   "nodes",
	Short: "List cluster members",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("budgie nodes: connecting to local agent...")
		return nil
	},
}

var (
	configPath string
	bindAddr   string
	apiPort    int
	logLevel   string
)

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(daemonCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(nodesCmd)

	daemonCmd.Flags().StringVarP(&configPath, "config", "c", "", "config file path")
	daemonCmd.Flags().StringVar(&bindAddr, "bind", "", "API bind address")
	daemonCmd.Flags().IntVarP(&apiPort, "port", "p", 0, "API port")
	daemonCmd.Flags().StringVarP(&logLevel, "log-level", "l", "", "log level (debug, info, warn, error)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
