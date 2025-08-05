package processors

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"smart-job-queue/pkg/database/models"
)

// JobProcessor handles job processing for different job types
type JobProcessor struct {
	logger     *zap.Logger
	processors map[models.JobType]JobTypeProcessor
}

// JobTypeProcessor defines the interface for job type processors
type JobTypeProcessor interface {
	Process(ctx context.Context, job *models.Job) (models.JSONB, error)
	Validate(job *models.Job) error
}

// NewJobProcessor creates a new job processor
func NewJobProcessor(logger *zap.Logger) *JobProcessor {
	processor := &JobProcessor{
		logger:     logger,
		processors: make(map[models.JobType]JobTypeProcessor),
	}

	// Register built-in processors
	processor.registerProcessors()

	return processor
}

// registerProcessors registers all built-in job type processors
func (jp *JobProcessor) registerProcessors() {
	jp.processors[models.JobTypeImageResize] = &ImageResizeProcessor{logger: jp.logger}
	jp.processors[models.JobTypeEmailBatch] = &EmailBatchProcessor{logger: jp.logger}
	jp.processors[models.JobTypeDataExport] = &DataExportProcessor{logger: jp.logger}
	jp.processors[models.JobTypeMLInference] = &MLInferenceProcessor{logger: jp.logger}
	jp.processors[models.JobTypeWebhookCall] = &WebhookCallProcessor{logger: jp.logger}
	jp.processors[models.JobTypeFileCleanup] = &FileCleanupProcessor{logger: jp.logger}
	jp.processors[models.JobTypeCustom] = &CustomProcessor{logger: jp.logger}
}

// Process processes a job using the appropriate processor
func (jp *JobProcessor) Process(ctx context.Context, job *models.Job) (models.JSONB, error) {
	processor, exists := jp.processors[job.Type]
	if !exists {
		return nil, fmt.Errorf("no processor found for job type: %s", job.Type)
	}

	// Validate job
	if err := processor.Validate(job); err != nil {
		return nil, fmt.Errorf("job validation failed: %w", err)
	}

	jp.logger.Info("Processing job",
		zap.String("job_id", job.JobID),
		zap.String("job_type", string(job.Type)),
	)

	// Process the job
	result, err := processor.Process(ctx, job)
	if err != nil {
		return nil, fmt.Errorf("job processing failed: %w", err)
	}

	return result, nil
}

// RegisterProcessor registers a custom processor for a job type
func (jp *JobProcessor) RegisterProcessor(jobType models.JobType, processor JobTypeProcessor) {
	jp.processors[jobType] = processor
	jp.logger.Info("Registered custom processor", zap.String("job_type", string(jobType)))
}

// ImageResizeProcessor processes image resize jobs
type ImageResizeProcessor struct {
	logger *zap.Logger
}

func (p *ImageResizeProcessor) Validate(job *models.Job) error {
	if job.Payload == nil {
		return fmt.Errorf("payload is required for image resize job")
	}

	// Validate required fields
	imageURL, ok := job.Payload["image_url"].(string)
	if !ok || imageURL == "" {
		return fmt.Errorf("image_url is required in payload")
	}

	width, ok := job.Payload["width"].(float64)
	if !ok || width <= 0 {
		return fmt.Errorf("valid width is required in payload")
	}

	height, ok := job.Payload["height"].(float64)
	if !ok || height <= 0 {
		return fmt.Errorf("valid height is required in payload")
	}

	return nil
}

func (p *ImageResizeProcessor) Process(ctx context.Context, job *models.Job) (models.JSONB, error) {
	p.logger.Info("Processing image resize job", zap.String("job_id", job.JobID))

	// Simulate image processing
	time.Sleep(2 * time.Second)

	// Return mock result
	result := models.JSONB{
		"resized_url": "https://example.com/resized/image.jpg",
		"original_size": map[string]interface{}{
			"width":  1920,
			"height": 1080,
		},
		"new_size": map[string]interface{}{
			"width":  job.Payload["width"],
			"height": job.Payload["height"],
		},
		"processing_time_ms": 2000,
	}

	return result, nil
}

// EmailBatchProcessor processes email batch jobs
type EmailBatchProcessor struct {
	logger *zap.Logger
}

func (p *EmailBatchProcessor) Validate(job *models.Job) error {
	if job.Payload == nil {
		return fmt.Errorf("payload is required for email batch job")
	}

	emails, ok := job.Payload["emails"].([]interface{})
	if !ok || len(emails) == 0 {
		return fmt.Errorf("emails array is required in payload")
	}

	subject, ok := job.Payload["subject"].(string)
	if !ok || subject == "" {
		return fmt.Errorf("subject is required in payload")
	}

	return nil
}

func (p *EmailBatchProcessor) Process(ctx context.Context, job *models.Job) (models.JSONB, error) {
	p.logger.Info("Processing email batch job", zap.String("job_id", job.JobID))

	// Simulate email processing
	time.Sleep(1 * time.Second)

	emails := job.Payload["emails"].([]interface{})
	processedCount := len(emails)

	result := models.JSONB{
		"emails_sent":        processedCount,
		"emails_failed":      0,
		"subject":            job.Payload["subject"],
		"processing_time_ms": 1000,
	}

	return result, nil
}

// DataExportProcessor processes data export jobs
type DataExportProcessor struct {
	logger *zap.Logger
}

func (p *DataExportProcessor) Validate(job *models.Job) error {
	if job.Payload == nil {
		return fmt.Errorf("payload is required for data export job")
	}

	query, ok := job.Payload["query"].(string)
	if !ok || query == "" {
		return fmt.Errorf("query is required in payload")
	}

	format, ok := job.Payload["format"].(string)
	if !ok || format == "" {
		return fmt.Errorf("format is required in payload")
	}

	return nil
}

func (p *DataExportProcessor) Process(ctx context.Context, job *models.Job) (models.JSONB, error) {
	p.logger.Info("Processing data export job", zap.String("job_id", job.JobID))

	// Simulate data export
	time.Sleep(3 * time.Second)

	result := models.JSONB{
		"export_url":         "https://example.com/exports/data.csv",
		"record_count":       10000,
		"file_size_bytes":    1024000,
		"format":             job.Payload["format"],
		"processing_time_ms": 3000,
	}

	return result, nil
}

// MLInferenceProcessor processes ML inference jobs
type MLInferenceProcessor struct {
	logger *zap.Logger
}

func (p *MLInferenceProcessor) Validate(job *models.Job) error {
	if job.Payload == nil {
		return fmt.Errorf("payload is required for ML inference job")
	}

	model, ok := job.Payload["model"].(string)
	if !ok || model == "" {
		return fmt.Errorf("model is required in payload")
	}

	_, ok = job.Payload["input"]
	if !ok {
		return fmt.Errorf("input is required in payload")
	}

	return nil
}

func (p *MLInferenceProcessor) Process(ctx context.Context, job *models.Job) (models.JSONB, error) {
	p.logger.Info("Processing ML inference job", zap.String("job_id", job.JobID))

	// Simulate ML inference
	time.Sleep(5 * time.Second)

	result := models.JSONB{
		"prediction":        "positive",
		"confidence":        0.95,
		"model":             job.Payload["model"],
		"inference_time_ms": 5000,
	}

	return result, nil
}

// WebhookCallProcessor processes webhook call jobs
type WebhookCallProcessor struct {
	logger *zap.Logger
}

func (p *WebhookCallProcessor) Validate(job *models.Job) error {
	if job.Payload == nil {
		return fmt.Errorf("payload is required for webhook call job")
	}

	url, ok := job.Payload["url"].(string)
	if !ok || url == "" {
		return fmt.Errorf("url is required in payload")
	}

	return nil
}

func (p *WebhookCallProcessor) Process(ctx context.Context, job *models.Job) (models.JSONB, error) {
	p.logger.Info("Processing webhook call job", zap.String("job_id", job.JobID))

	// Simulate webhook call
	time.Sleep(1 * time.Second)

	result := models.JSONB{
		"status_code":      200,
		"response_time_ms": 1000,
		"url":              job.Payload["url"],
		"success":          true,
	}

	return result, nil
}

// FileCleanupProcessor processes file cleanup jobs
type FileCleanupProcessor struct {
	logger *zap.Logger
}

func (p *FileCleanupProcessor) Validate(job *models.Job) error {
	if job.Payload == nil {
		return fmt.Errorf("payload is required for file cleanup job")
	}

	paths, ok := job.Payload["paths"].([]interface{})
	if !ok || len(paths) == 0 {
		return fmt.Errorf("paths array is required in payload")
	}

	return nil
}

func (p *FileCleanupProcessor) Process(ctx context.Context, job *models.Job) (models.JSONB, error) {
	p.logger.Info("Processing file cleanup job", zap.String("job_id", job.JobID))

	// Simulate file cleanup
	time.Sleep(1 * time.Second)

	paths := job.Payload["paths"].([]interface{})
	cleanedCount := len(paths)

	result := models.JSONB{
		"files_cleaned":      cleanedCount,
		"space_freed_mb":     1024,
		"processing_time_ms": 1000,
	}

	return result, nil
}

// CustomProcessor processes custom jobs
type CustomProcessor struct {
	logger *zap.Logger
}

func (p *CustomProcessor) Validate(job *models.Job) error {
	if job.Payload == nil {
		return fmt.Errorf("payload is required for custom job")
	}

	// Custom jobs can have any payload structure
	return nil
}

func (p *CustomProcessor) Process(ctx context.Context, job *models.Job) (models.JSONB, error) {
	p.logger.Info("Processing custom job", zap.String("job_id", job.JobID))

	// Simulate custom processing
	time.Sleep(2 * time.Second)

	result := models.JSONB{
		"custom_result":      "success",
		"processing_time_ms": 2000,
		"job_type":           string(job.Type),
	}

	return result, nil
}
