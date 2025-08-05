package streams

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"smart-job-queue/config"
)

// StreamManager manages NATS JetStream streams
type StreamManager struct {
	js     nats.JetStreamContext
	config *config.JetStreamConfig
	logger *zap.Logger
}

// NewStreamManager creates a new stream manager
func NewStreamManager(js nats.JetStreamContext, cfg *config.JetStreamConfig, logger *zap.Logger) *StreamManager {
	return &StreamManager{
		js:     js,
		config: cfg,
		logger: logger,
	}
}

// StreamConfig represents a stream configuration
type StreamConfig struct {
	Name              string
	Subjects          []string
	Retention         nats.RetentionPolicy
	MaxConsumers      int
	MaxMsgsPerSubject int64
	MaxMsgSize        int32
	MaxAge            time.Duration
	MaxBytes          int64
	Storage           nats.StorageType
	NumReplicas       int
	Discard           nats.DiscardPolicy
	DuplicateWindow   time.Duration
}

// DefaultStreamConfigs returns default stream configurations for the job queue system
func DefaultStreamConfigs() map[string]StreamConfig {
	return map[string]StreamConfig{
		"jobs": {
			Name:              "jobs",
			Subjects:          []string{"job.*"},
			Retention:         nats.LimitsPolicy,
			MaxConsumers:      100,
			MaxMsgsPerSubject: 1000000,
			MaxMsgSize:        1048576,         // 1MB
			MaxAge:            168 * time.Hour, // 7 days
			MaxBytes:          1073741824,      // 1GB
			Storage:           nats.FileStorage,
			NumReplicas:       1,
			Discard:           nats.DiscardOld,
			DuplicateWindow:   2 * time.Minute,
		},
		"workers": {
			Name:              "workers",
			Subjects:          []string{"worker.*"},
			Retention:         nats.LimitsPolicy,
			MaxConsumers:      50,
			MaxMsgsPerSubject: 100000,
			MaxMsgSize:        1048576,        // 1MB
			MaxAge:            24 * time.Hour, // 1 day
			MaxBytes:          1073741824,     // 1GB
			Storage:           nats.FileStorage,
			NumReplicas:       1,
			Discard:           nats.DiscardOld,
			DuplicateWindow:   2 * time.Minute,
		},
		"notifications": {
			Name:              "notifications",
			Subjects:          []string{"notification.*"},
			Retention:         nats.LimitsPolicy,
			MaxConsumers:      20,
			MaxMsgsPerSubject: 100000,
			MaxMsgSize:        1048576,        // 1MB
			MaxAge:            24 * time.Hour, // 1 day
			MaxBytes:          1073741824,     // 1GB
			Storage:           nats.FileStorage,
			NumReplicas:       1,
			Discard:           nats.DiscardOld,
			DuplicateWindow:   2 * time.Minute,
		},
		"events": {
			Name:              "events",
			Subjects:          []string{"event.*"},
			Retention:         nats.LimitsPolicy,
			MaxConsumers:      30,
			MaxMsgsPerSubject: 1000000,
			MaxMsgSize:        1048576,         // 1MB
			MaxAge:            168 * time.Hour, // 7 days
			MaxBytes:          1073741824,      // 1GB
			Storage:           nats.FileStorage,
			NumReplicas:       1,
			Discard:           nats.DiscardOld,
			DuplicateWindow:   2 * time.Minute,
		},
		"dead_letter": {
			Name:              "dead_letter",
			Subjects:          []string{"dlq.*"},
			Retention:         nats.LimitsPolicy,
			MaxConsumers:      10,
			MaxMsgsPerSubject: 10000,
			MaxMsgSize:        1048576,         // 1MB
			MaxAge:            720 * time.Hour, // 30 days
			MaxBytes:          1073741824,      // 1GB
			Storage:           nats.FileStorage,
			NumReplicas:       1,
			Discard:           nats.DiscardOld,
			DuplicateWindow:   2 * time.Minute,
		},
	}
}

// InitializeStreams initializes all required streams
func (m *StreamManager) InitializeStreams(ctx context.Context) error {
	configs := DefaultStreamConfigs()

	for name, cfg := range configs {
		if err := m.EnsureStream(ctx, cfg); err != nil {
			return fmt.Errorf("failed to initialize stream %s: %w", name, err)
		}
	}

	m.logger.Info("All streams initialized successfully")
	return nil
}

// EnsureStream ensures a stream exists with the given configuration
func (m *StreamManager) EnsureStream(ctx context.Context, cfg StreamConfig) error {
	// Check if stream already exists
	info, err := m.js.StreamInfo(cfg.Name)
	if err == nil {
		// Stream exists, check if configuration matches
		if m.streamConfigMatches(info.Config, cfg) {
			m.logger.Debug("Stream already exists with matching configuration",
				zap.String("stream", cfg.Name),
			)
			return nil
		}

		// Configuration doesn't match, update the stream
		m.logger.Info("Updating stream configuration",
			zap.String("stream", cfg.Name),
		)
		return m.updateStream(ctx, cfg)
	}

	// Stream doesn't exist, create it
	m.logger.Info("Creating new stream",
		zap.String("stream", cfg.Name),
		zap.Strings("subjects", cfg.Subjects),
	)
	return m.createStream(ctx, cfg)
}

// createStream creates a new stream
func (m *StreamManager) createStream(ctx context.Context, cfg StreamConfig) error {
	streamConfig := &nats.StreamConfig{
		Name:              cfg.Name,
		Subjects:          cfg.Subjects,
		Retention:         cfg.Retention,
		MaxConsumers:      cfg.MaxConsumers,
		MaxMsgsPerSubject: cfg.MaxMsgsPerSubject,
		MaxMsgSize:        cfg.MaxMsgSize,
		MaxAge:            cfg.MaxAge,
		MaxBytes:          cfg.MaxBytes,
		Storage:           cfg.Storage,
		Discard:           cfg.Discard,
	}

	_, err := m.js.AddStream(streamConfig)
	if err != nil {
		return fmt.Errorf("failed to create stream %s: %w", cfg.Name, err)
	}

	m.logger.Info("Stream created successfully",
		zap.String("stream", cfg.Name),
		zap.Strings("subjects", cfg.Subjects),
	)

	return nil
}

// updateStream updates an existing stream
func (m *StreamManager) updateStream(ctx context.Context, cfg StreamConfig) error {
	streamConfig := &nats.StreamConfig{
		Name:              cfg.Name,
		Subjects:          cfg.Subjects,
		Retention:         cfg.Retention,
		MaxConsumers:      cfg.MaxConsumers,
		MaxMsgsPerSubject: cfg.MaxMsgsPerSubject,
		MaxMsgSize:        cfg.MaxMsgSize,
		MaxAge:            cfg.MaxAge,
		MaxBytes:          cfg.MaxBytes,
		Storage:           cfg.Storage,
		Discard:           cfg.Discard,
	}

	_, err := m.js.UpdateStream(streamConfig)
	if err != nil {
		return fmt.Errorf("failed to update stream %s: %w", cfg.Name, err)
	}

	m.logger.Info("Stream updated successfully",
		zap.String("stream", cfg.Name),
	)

	return nil
}

// streamConfigMatches checks if the existing stream configuration matches the desired configuration
func (m *StreamManager) streamConfigMatches(existing nats.StreamConfig, desired StreamConfig) bool {
	// Check basic configuration
	if existing.Name != desired.Name {
		return false
	}

	// Check subjects (order doesn't matter)
	if len(existing.Subjects) != len(desired.Subjects) {
		return false
	}

	subjectMap := make(map[string]bool)
	for _, subject := range existing.Subjects {
		subjectMap[subject] = true
	}

	for _, subject := range desired.Subjects {
		if !subjectMap[subject] {
			return false
		}
	}

	// Check other important settings
	if existing.Retention != desired.Retention ||
		existing.MaxConsumers != desired.MaxConsumers ||
		existing.MaxMsgsPerSubject != desired.MaxMsgsPerSubject ||
		existing.MaxMsgSize != desired.MaxMsgSize ||
		existing.MaxAge != desired.MaxAge ||
		existing.MaxBytes != desired.MaxBytes ||
		existing.Storage != desired.Storage ||
		existing.Discard != desired.Discard {
		return false
	}

	return true
}

// DeleteStream deletes a stream
func (m *StreamManager) DeleteStream(ctx context.Context, name string) error {
	err := m.js.DeleteStream(name)
	if err != nil {
		return fmt.Errorf("failed to delete stream %s: %w", name, err)
	}

	m.logger.Info("Stream deleted successfully",
		zap.String("stream", name),
	)

	return nil
}

// GetStreamInfo returns information about a stream
func (m *StreamManager) GetStreamInfo(ctx context.Context, name string) (*nats.StreamInfo, error) {
	info, err := m.js.StreamInfo(name)
	if err != nil {
		return nil, fmt.Errorf("failed to get stream info for %s: %w", name, err)
	}

	return info, nil
}

// ListStreams returns a list of all streams
func (m *StreamManager) ListStreams(ctx context.Context) ([]*nats.StreamInfo, error) {
	// For now, return empty list - we'll implement this when needed
	// The NATS API for listing streams varies by version
	return []*nats.StreamInfo{}, nil
}

// PurgeStream purges all messages from a stream
func (m *StreamManager) PurgeStream(ctx context.Context, name string) error {
	err := m.js.PurgeStream(name)
	if err != nil {
		return fmt.Errorf("failed to purge stream %s: %w", name, err)
	}

	m.logger.Info("Stream purged successfully",
		zap.String("stream", name),
	)

	return nil
}

// GetStreamStats returns statistics for a stream
func (m *StreamManager) GetStreamStats(ctx context.Context, name string) (*nats.StreamInfo, error) {
	info, err := m.js.StreamInfo(name)
	if err != nil {
		return nil, fmt.Errorf("failed to get stream stats for %s: %w", name, err)
	}

	m.logger.Debug("Stream statistics",
		zap.String("stream", name),
		zap.Uint64("messages", info.State.Msgs),
		zap.Uint64("bytes", info.State.Bytes),
		zap.Int("consumers", info.State.Consumers),
		zap.Uint64("first_seq", info.State.FirstSeq),
		zap.Uint64("last_seq", info.State.LastSeq),
	)

	return info, nil
}
