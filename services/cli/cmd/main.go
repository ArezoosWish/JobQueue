package main

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/sol-jobqueue/cli/internal/commands"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	verbose bool
)

func main() {
	// Create root command
	rootCmd := &cobra.Command{
		Use:   "jobctl",
		Short: "Sol JobQueue CLI Management Tool",
		Long: `A comprehensive command-line interface for managing the Sol JobQueue system.

This tool provides commands for:
- Submitting and managing jobs
- Monitoring workers and system status
- Managing scheduled jobs
- Viewing notifications and logs

Examples:
  jobctl job submit email --priority high --data '{"to": "user@example.com"}'
  jobctl job list --status running
  jobctl worker list
  jobctl system stats`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			// Setup logging
			if verbose {
				logrus.SetLevel(logrus.DebugLevel)
			} else {
				logrus.SetLevel(logrus.InfoLevel)
			}
		},
	}

	// Add global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.sol-jobqueue/config.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	// Add subcommands
	rootCmd.AddCommand(commands.JobCmd)
	rootCmd.AddCommand(createWorkerCmd())
	rootCmd.AddCommand(createSystemCmd())
	rootCmd.AddCommand(createSchedulerCmd())
	rootCmd.AddCommand(createNotificationCmd())

	// Add version command
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Sol JobQueue CLI v1.0.0")
		},
	})

	// Execute
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// createWorkerCmd creates the worker command
func createWorkerCmd() *cobra.Command {
	workerCmd := &cobra.Command{
		Use:   "worker",
		Short: "Manage workers",
		Long:  `List and manage worker instances in the Sol JobQueue system`,
	}

	// Add worker subcommands
	workerCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List workers",
		Long:  `List all worker instances with their status and capabilities`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Worker list command - to be implemented")
			return nil
		},
	})

	workerCmd.AddCommand(&cobra.Command{
		Use:   "scale [count]",
		Short: "Scale workers",
		Long:  `Scale the number of worker instances`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Scale workers to %s - to be implemented\n", args[0])
			return nil
		},
	})

	return workerCmd
}

// createSystemCmd creates the system command
func createSystemCmd() *cobra.Command {
	systemCmd := &cobra.Command{
		Use:   "system",
		Short: "System management",
		Long:  `Manage and monitor the Sol JobQueue system`,
	}

	// Add system subcommands
	systemCmd.AddCommand(&cobra.Command{
		Use:   "stats",
		Short: "System statistics",
		Long:  `Show system statistics and health information`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("System stats command - to be implemented")
			return nil
		},
	})

	systemCmd.AddCommand(&cobra.Command{
		Use:   "health",
		Short: "System health",
		Long:  `Check the health of all services`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("System health command - to be implemented")
			return nil
		},
	})

	systemCmd.AddCommand(&cobra.Command{
		Use:   "export [format]",
		Short: "Export data",
		Long:  `Export system data in various formats (json, csv, yaml)`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Export data in %s format - to be implemented\n", args[0])
			return nil
		},
	})

	return systemCmd
}

// createSchedulerCmd creates the scheduler command
func createSchedulerCmd() *cobra.Command {
	schedulerCmd := &cobra.Command{
		Use:   "scheduler",
		Short: "Manage schedules",
		Long:  `Manage scheduled jobs in the Sol JobQueue system`,
	}

	// Add scheduler subcommands
	schedulerCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List schedules",
		Long:  `List all scheduled jobs`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Scheduler list command - to be implemented")
			return nil
		},
	})

	schedulerCmd.AddCommand(&cobra.Command{
		Use:   "create [name] [cron] [job-type]",
		Short: "Create schedule",
		Long:  `Create a new scheduled job`,
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Create schedule %s with cron %s for job type %s - to be implemented\n", args[0], args[1], args[2])
			return nil
		},
	})

	schedulerCmd.AddCommand(&cobra.Command{
		Use:   "delete [schedule-id]",
		Short: "Delete schedule",
		Long:  `Delete a scheduled job`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Delete schedule %s - to be implemented\n", args[0])
			return nil
		},
	})

	return schedulerCmd
}

// createNotificationCmd creates the notification command
func createNotificationCmd() *cobra.Command {
	notificationCmd := &cobra.Command{
		Use:   "notification",
		Short: "Manage notifications",
		Long:  `Manage notifications in the Sol JobQueue system`,
	}

	// Add notification subcommands
	notificationCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List notifications",
		Long:  `List recent notifications`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Notification list command - to be implemented")
			return nil
		},
	})

	notificationCmd.AddCommand(&cobra.Command{
		Use:   "send [type] [recipient] [message]",
		Short: "Send notification",
		Long:  `Send a test notification`,
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Send %s notification to %s: %s - to be implemented\n", args[0], args[1], args[2])
			return nil
		},
	})

	return notificationCmd
}
