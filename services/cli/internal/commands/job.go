package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/sirupsen/logrus"
	"github.com/sol-jobqueue/cli/internal/config"
	"github.com/sol-jobqueue/cli/internal/models"
	"github.com/spf13/cobra"
)

// JobCmd represents the job command
var JobCmd = &cobra.Command{
	Use:   "job",
	Short: "Manage jobs",
	Long:  `Submit, list, and manage jobs in the Sol JobQueue system`,
}

// JobSubmitCmd represents the job submit command
var JobSubmitCmd = &cobra.Command{
	Use:   "submit [job-type]",
	Short: "Submit a new job",
	Long:  `Submit a new job to the queue with specified type and data`,
	Args:  cobra.ExactArgs(1),
	RunE:  runJobSubmit,
}

// JobListCmd represents the job list command
var JobListCmd = &cobra.Command{
	Use:   "list",
	Short: "List jobs",
	Long:  `List jobs with optional filtering and pagination`,
	RunE:  runJobList,
}

// JobStatusCmd represents the job status command
var JobStatusCmd = &cobra.Command{
	Use:   "status [job-id]",
	Short: "Get job status",
	Long:  `Get detailed status of a specific job`,
	Args:  cobra.ExactArgs(1),
	RunE:  runJobStatus,
}

// JobCancelCmd represents the job cancel command
var JobCancelCmd = &cobra.Command{
	Use:   "cancel [job-id]",
	Short: "Cancel a job",
	Long:  `Cancel a running or pending job`,
	Args:  cobra.ExactArgs(1),
	RunE:  runJobCancel,
}

// JobRetryCmd represents the job retry command
var JobRetryCmd = &cobra.Command{
	Use:   "retry [job-id]",
	Short: "Retry a failed job",
	Long:  `Retry a failed job`,
	Args:  cobra.ExactArgs(1),
	RunE:  runJobRetry,
}

// JobLogsCmd represents the job logs command
var JobLogsCmd = &cobra.Command{
	Use:   "logs [job-id]",
	Short: "Get job logs",
	Long:  `Get execution logs for a specific job`,
	Args:  cobra.ExactArgs(1),
	RunE:  runJobLogs,
}

func init() {
	// Add flags to job submit command
	JobSubmitCmd.Flags().StringP("priority", "p", "medium", "Job priority (low, medium, high)")
	JobSubmitCmd.Flags().StringP("data", "d", "", "Job data as JSON string")
	JobSubmitCmd.Flags().StringP("data-file", "f", "", "Job data from file")
	JobSubmitCmd.Flags().StringP("scheduled-at", "s", "", "Schedule job for specific time (RFC3339 format)")
	JobSubmitCmd.Flags().IntP("timeout", "t", 0, "Job timeout in seconds")
	JobSubmitCmd.Flags().IntP("max-retries", "r", 3, "Maximum retry attempts")

	// Add flags to job list command
	JobListCmd.Flags().StringSliceP("status", "s", []string{}, "Filter by status (completed, running, failed, pending)")
	JobListCmd.Flags().StringSliceP("type", "t", []string{}, "Filter by job type")
	JobListCmd.Flags().StringSliceP("priority", "p", []string{}, "Filter by priority")
	JobListCmd.Flags().StringP("worker", "w", "", "Filter by worker ID")
	JobListCmd.Flags().IntP("limit", "l", 50, "Number of jobs to return")
	JobListCmd.Flags().IntP("offset", "o", 0, "Number of jobs to skip")
	JobListCmd.Flags().StringP("sort-by", "b", "created_at", "Sort by field")
	JobListCmd.Flags().StringP("sort-order", "r", "desc", "Sort order (asc, desc)")

	// Add subcommands
	JobCmd.AddCommand(JobSubmitCmd)
	JobCmd.AddCommand(JobListCmd)
	JobCmd.AddCommand(JobStatusCmd)
	JobCmd.AddCommand(JobCancelCmd)
	JobCmd.AddCommand(JobRetryCmd)
	JobCmd.AddCommand(JobLogsCmd)
}

func runJobSubmit(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	jobType := args[0]
	priority, _ := cmd.Flags().GetString("priority")
	dataStr, _ := cmd.Flags().GetString("data")
	dataFile, _ := cmd.Flags().GetString("data-file")
	scheduledAtStr, _ := cmd.Flags().GetString("scheduled-at")
	timeout, _ := cmd.Flags().GetInt("timeout")
	maxRetries, _ := cmd.Flags().GetInt("max-retries")

	// Parse job data
	var jobData map[string]interface{}
	if dataFile != "" {
		data, err := os.ReadFile(dataFile)
		if err != nil {
			return fmt.Errorf("failed to read data file: %w", err)
		}
		if err := json.Unmarshal(data, &jobData); err != nil {
			return fmt.Errorf("failed to parse data file as JSON: %w", err)
		}
	} else if dataStr != "" {
		if err := json.Unmarshal([]byte(dataStr), &jobData); err != nil {
			return fmt.Errorf("failed to parse data as JSON: %w", err)
		}
	} else {
		jobData = make(map[string]interface{})
	}

	// Create job submission
	submission := models.NewJobSubmission(jobType, priority, jobData)
	submission.MaxRetries = maxRetries

	// Parse scheduled time
	if scheduledAtStr != "" {
		scheduledAt, err := time.Parse(time.RFC3339, scheduledAtStr)
		if err != nil {
			return fmt.Errorf("failed to parse scheduled time: %w", err)
		}
		submission.ScheduledAt = &scheduledAt
	}

	// Parse timeout
	if timeout > 0 {
		timeoutDuration := time.Duration(timeout) * time.Second
		submission.Timeout = &timeoutDuration
	}

	// Submit job
	job, err := submitJob(cfg, submission)
	if err != nil {
		return fmt.Errorf("failed to submit job: %w", err)
	}

	// Output result
	if cfg.Output.Format == "json" {
		outputJSON(job)
	} else {
		outputJobTable([]models.Job{*job})
	}

	return nil
}

func runJobList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Parse flags
	status, _ := cmd.Flags().GetStringSlice("status")
	jobType, _ := cmd.Flags().GetStringSlice("type")
	priority, _ := cmd.Flags().GetStringSlice("priority")
	workerID, _ := cmd.Flags().GetString("worker")
	limit, _ := cmd.Flags().GetInt("limit")
	offset, _ := cmd.Flags().GetInt("offset")
	sortBy, _ := cmd.Flags().GetString("sort-by")
	sortOrder, _ := cmd.Flags().GetString("sort-order")

	// Create filter
	filter := models.NewJobFilter()
	filter.Status = status
	filter.Type = jobType
	filter.Priority = priority
	filter.WorkerID = workerID
	filter.Limit = limit
	filter.Offset = offset
	filter.SortBy = sortBy
	filter.SortOrder = sortOrder

	// Get jobs
	jobList, err := listJobs(cfg, filter)
	if err != nil {
		return fmt.Errorf("failed to list jobs: %w", err)
	}

	// Output result
	if cfg.Output.Format == "json" {
		outputJSON(jobList)
	} else {
		outputJobTable(jobList.Jobs)
	}

	return nil
}

func runJobStatus(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	jobID := args[0]

	// Get job status
	job, err := getJobStatus(cfg, jobID)
	if err != nil {
		return fmt.Errorf("failed to get job status: %w", err)
	}

	// Output result
	if cfg.Output.Format == "json" {
		outputJSON(job)
	} else {
		outputJobDetail(*job)
	}

	return nil
}

func runJobCancel(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	jobID := args[0]

	// Cancel job
	err = cancelJob(cfg, jobID)
	if err != nil {
		return fmt.Errorf("failed to cancel job: %w", err)
	}

	if !cfg.Output.Quiet {
		fmt.Printf("Job %s cancelled successfully\n", jobID)
	}

	return nil
}

func runJobRetry(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	jobID := args[0]

	// Retry job
	job, err := retryJob(cfg, jobID)
	if err != nil {
		return fmt.Errorf("failed to retry job: %w", err)
	}

	// Output result
	if cfg.Output.Format == "json" {
		outputJSON(job)
	} else {
		fmt.Printf("Job %s retried successfully\n", jobID)
	}

	return nil
}

func runJobLogs(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	jobID := args[0]

	// Get job logs
	logs, err := getJobLogs(cfg, jobID)
	if err != nil {
		return fmt.Errorf("failed to get job logs: %w", err)
	}

	// Output logs
	fmt.Println(logs)

	return nil
}

// Helper functions for API calls
func submitJob(cfg *config.Config, submission *models.JobSubmission) (*models.Job, error) {
	// Mock implementation for now
	job := &models.Job{
		ID:         models.GenerateJobID(),
		Type:       submission.Type,
		Priority:   submission.Priority,
		Status:     "pending",
		Data:       submission.Data,
		CreatedAt:  time.Now(),
		MaxRetries: submission.MaxRetries,
	}

	return job, nil
}

func listJobs(cfg *config.Config, filter *models.JobFilter) (*models.JobList, error) {
	// Mock implementation for now
	jobs := []models.Job{
		{
			ID:        "job-1",
			Type:      "email",
			Priority:  "high",
			Status:    "completed",
			CreatedAt: time.Now().Add(-time.Hour),
		},
		{
			ID:        "job-2",
			Type:      "webhook",
			Priority:  "medium",
			Status:    "running",
			CreatedAt: time.Now().Add(-30 * time.Minute),
		},
	}

	return &models.JobList{
		Jobs:       jobs,
		Total:      int64(len(jobs)),
		Page:       1,
		PageSize:   filter.Limit,
		TotalPages: 1,
	}, nil
}

func getJobStatus(cfg *config.Config, jobID string) (*models.Job, error) {
	// Mock implementation for now
	job := &models.Job{
		ID:          jobID,
		Type:        "email",
		Priority:    "high",
		Status:      "completed",
		CreatedAt:   time.Now().Add(-time.Hour),
		CompletedAt: func() *time.Time { t := time.Now(); return &t }(),
		Result:      "Email sent successfully",
	}

	return job, nil
}

func cancelJob(cfg *config.Config, jobID string) error {
	// Mock implementation for now
	return nil
}

func retryJob(cfg *config.Config, jobID string) (*models.Job, error) {
	// Mock implementation for now
	job := &models.Job{
		ID:         jobID,
		Type:       "email",
		Priority:   "high",
		Status:     "pending",
		CreatedAt:  time.Now(),
		RetryCount: 1,
	}

	return job, nil
}

func getJobLogs(cfg *config.Config, jobID string) (string, error) {
	// Mock implementation for now
	return fmt.Sprintf("Job %s logs:\n[INFO] Job started\n[INFO] Job completed successfully", jobID), nil
}

// Output functions
func outputJSON(data interface{}) {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		logrus.WithError(err).Fatal("Failed to marshal JSON")
	}
	fmt.Println(string(jsonData))
}

func outputJobTable(jobs []models.Job) {
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"ID", "Type", "Priority", "Status", "Created", "Worker"})
	table.SetBorders(tablewriter.Border{Left: true, Top: true, Right: true, Bottom: true})
	table.SetCenterSeparator("|")
	table.SetColumnSeparator("|")
	table.SetRowSeparator("-")

	for _, job := range jobs {
		table.Append([]string{
			job.ID,
			job.Type,
			job.Priority,
			job.Status,
			job.CreatedAt.Format("2006-01-02 15:04:05"),
			job.WorkerID,
		})
	}

	table.Render()
}

func outputJobDetail(job models.Job) {
	fmt.Printf("Job ID: %s\n", job.ID)
	fmt.Printf("Type: %s\n", job.Type)
	fmt.Printf("Priority: %s\n", job.Priority)
	fmt.Printf("Status: %s\n", job.Status)
	fmt.Printf("Created: %s\n", job.CreatedAt.Format("2006-01-02 15:04:05"))
	if job.StartedAt != nil {
		fmt.Printf("Started: %s\n", job.StartedAt.Format("2006-01-02 15:04:05"))
	}
	if job.CompletedAt != nil {
		fmt.Printf("Completed: %s\n", job.CompletedAt.Format("2006-01-02 15:04:05"))
	}
	if job.Duration != nil {
		fmt.Printf("Duration: %s\n", models.FormatDuration(*job.Duration))
	}
	if job.WorkerID != "" {
		fmt.Printf("Worker: %s\n", job.WorkerID)
	}
	if job.RetryCount > 0 {
		fmt.Printf("Retry Count: %d\n", job.RetryCount)
	}
	if job.Error != "" {
		fmt.Printf("Error: %s\n", job.Error)
	}
	if job.Result != nil {
		fmt.Printf("Result: %v\n", job.Result)
	}
}
