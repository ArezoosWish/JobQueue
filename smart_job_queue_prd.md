# Smart Job Queue System - Product Requirements Document

## 📋 Document Information
- **Product Name:** Smart Job Queue System
- **Type:** Backend Microservices Platform
- **Version:** 1.0
- **Target:** Portfolio/Interview Demonstration
- **Stack Philosophy:** Production-ready patterns with free local tools

---

## 🎯 Executive Summary

### Vision
Build a sophisticated job queue system that demonstrates enterprise-level backend engineering skills using free, local-first tools that mirror real-world production architectures.

### Success Metrics
- ✅ Showcase distributed systems knowledge
- ✅ Demonstrate messaging patterns mastery  
- ✅ Prove database design expertise
- ✅ Show containerization & orchestration skills
- ✅ Display monitoring & observability practices

---

## 🏗️ System Architecture

### High-Level Design
```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Load Balancer │    │   API Gateway    │    │  Job Submitter  │
│    (Traefik)    │───▶│   (Traefik)      │───▶│    Service      │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                                          │
                       ┌─────────────────┐               ▼
                       │   PostgreSQL    │◀─────┌──────────────┐
                       │   (Primary DB)  │      │  Message Bus │
                       └─────────────────┘      │ (NATS/Redis) │
                                                └──────────────┘
                                                          │
┌─────────────────┐    ┌─────────────────┐               ▼
│   Monitoring    │    │   Worker Pool   │◀─────┌──────────────┐
│ (Prometheus +   │◀───│   (3 workers)   │      │ Job Scheduler│
│   Grafana)      │    └─────────────────┘      │   Service    │
└─────────────────┘                             └──────────────┘
```

### Service Breakdown

#### 1. **Job Submitter API** (`job-api`)
- **Purpose:** Accept job requests, validate, persist, and publish events
- **Endpoints:**
  - `POST /api/v1/jobs` - Submit new job
  - `GET /api/v1/jobs/{id}` - Get job status
  - `GET /api/v1/jobs` - List jobs (with pagination)
  - `DELETE /api/v1/jobs/{id}` - Cancel job (if not started)
- **Features:**
  - Input validation with structured error responses
  - Rate limiting (100 req/min per IP)
  - Job deduplication based on content hash
  - Async job publishing with retry logic

#### 2. **Worker Service** (`job-worker`)
- **Purpose:** Process jobs from queue with reliability patterns
- **Features:**
  - Horizontal scaling (multiple worker instances)
  - Dead letter queue for failed jobs
  - Exponential backoff retry (3 attempts)
  - Graceful shutdown handling
  - Job timeout management (5min default)

#### 3. **Job Scheduler Service** (`job-scheduler`)
- **Purpose:** Advanced job orchestration and scheduling
- **Features:**
  - Cron-based recurring jobs
  - Job dependencies (Job B runs after Job A completes)
  - Priority queues (high/medium/low)
  - Delayed job execution
  - Job result aggregation

#### 4. **Notification Service** (`notification-service`)
- **Purpose:** Handle job completion notifications
- **Features:**
  - Webhook callbacks
  - Email notifications (via local SMTP)
  - Slack integration (optional)
  - Event streaming to external systems

---

## 🛠️ Technical Implementation

### Tech Stack
| Layer | Technology | Justification |
|-------|------------|---------------|
| **Language** | Go 1.21+ | Performance, concurrency, strong typing |
| **Database** | PostgreSQL 15 | ACID compliance, JSON support, full-text search |
| **Message Queue** | NATS JetStream | Lightweight, persistent, clustering support |
| **Cache** | Redis 7 | Session storage, rate limiting, job deduplication |
| **Container** | Docker + Docker Compose | Local development, production parity |
| **Orchestration** | Kubernetes (k3d) | Container orchestration, scaling patterns |
| **Monitoring** | Prometheus + Grafana | Metrics collection, visualization |
| **Logging** | Structured JSON logs | Centralized logging, searchability |
| **Tracing** | Jaeger (optional) | Distributed tracing, performance analysis |

### Database Schema

```sql
-- Jobs table with rich metadata
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type VARCHAR(50) NOT NULL,
    status job_status NOT NULL DEFAULT 'queued',
    priority INTEGER DEFAULT 0,
    payload JSONB NOT NULL,
    result JSONB,
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    timeout_seconds INTEGER DEFAULT 300,
    scheduled_at TIMESTAMP DEFAULT NOW(),
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    created_by VARCHAR(100),
    tags TEXT[],
    
    -- Indexing for performance
    INDEX idx_jobs_status (status),
    INDEX idx_jobs_type (type),
    INDEX idx_jobs_scheduled (scheduled_at),
    INDEX idx_jobs_tags USING GIN (tags)
);

-- Job dependencies for workflow orchestration
CREATE TABLE job_dependencies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID REFERENCES jobs(id) ON DELETE CASCADE,
    depends_on_job_id UUID REFERENCES jobs(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    
    UNIQUE(job_id, depends_on_job_id)
);

-- Job execution history for audit trails
CREATE TABLE job_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID REFERENCES jobs(id) ON DELETE CASCADE,
    worker_id VARCHAR(100) NOT NULL,
    started_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP,
    status execution_status NOT NULL,
    error_message TEXT,
    execution_time_ms INTEGER,
    memory_used_mb INTEGER
);
```

### Job Types & Processors

#### Built-in Job Types
1. **`image_resize`** - Simulate image processing
2. **`email_batch`** - Simulate bulk email sending  
3. **`data_export`** - Simulate large data exports
4. **`ml_inference`** - Simulate ML model execution
5. **`webhook_call`** - HTTP webhook execution
6. **`file_cleanup`** - Simulate file system operations

#### Extensible Processor Pattern
```go
type JobProcessor interface {
    ProcessJob(ctx context.Context, job *Job) (*JobResult, error)
    ValidatePayload(payload json.RawMessage) error
    GetJobType() string
    GetTimeout() time.Duration
}
```

---

## 🚀 Advanced Features

### 1. **Real-time Job Dashboard**
- Web UI built with htmx + Tailwind CSS
- Live job status updates via Server-Sent Events
- Job queue visualization with charts
- Worker health monitoring
- Interactive job submission form

### 2. **Job Workflow Engine**  
- YAML-based workflow definitions
- Conditional job execution
- Parallel job execution
- Workflow versioning
- Visual workflow editor (stretch goal)

### 3. **Multi-tenant Support**
- Tenant isolation at database level
- Per-tenant rate limiting
- Resource quotas per tenant
- Tenant-specific job types

### 4. **Advanced Monitoring**
- Custom Prometheus metrics:
  - Job completion rate by type
  - Average processing time
  - Worker utilization
  - Queue depth over time
  - Error rate by job type
- Grafana dashboards with alerts
- Health check endpoints (`/health`, `/ready`)

### 5. **CLI Management Tool**
```bash
# Job management
jobctl submit --type=image_resize --data='{"url":"...", "size":"200x200"}'
jobctl status <job-id>
jobctl cancel <job-id>
jobctl list --status=failed --limit=10

# System management  
jobctl workers list
jobctl workers scale --replicas=5
jobctl system stats
jobctl system export --format=json
```

---

## 🔧 Development & Operations

### Local Development Setup
```bash
# One-command environment setup
make dev-start    # Starts all services via docker-compose
make dev-stop     # Stops all services
make dev-reset    # Reset databases and queues
make test-all     # Run all tests (unit + integration)
make lint         # Code linting and formatting
```

### Testing Strategy

#### Unit Tests (80%+ coverage)
- Job validation logic
- Database operations  
- Message publishing/consuming
- Retry mechanisms
- Timeout handling

#### Integration Tests
- End-to-end job flow
- Database transactions
- Message queue reliability
- API contract testing
- Worker scaling behavior

#### Load Testing (with k6)
```javascript
// Simulate realistic job submission patterns
export default function() {
  const jobTypes = ['image_resize', 'email_batch', 'data_export'];
  const jobType = jobTypes[Math.floor(Math.random() * jobTypes.length)];
  
  http.post('http://localhost:8080/api/v1/jobs', JSON.stringify({
    type: jobType,
    payload: generatePayload(jobType),
    priority: Math.floor(Math.random() * 3)
  }));
}
```

### Kubernetes Deployment
- Helm charts for easy deployment
- HorizontalPodAutoscaler for workers
- PersistentVolumeClaims for database
- ConfigMaps for environment-specific config
- Secrets management for sensitive data
- Rolling updates with zero downtime

### CI/CD Pipeline (GitHub Actions)
```yaml
# .github/workflows/ci.yml
- Build & test all services
- Run security scans (gosec, trivy)
- Build Docker images
- Deploy to staging k8s cluster
- Run smoke tests
- Manual production deployment approval
```

---

## 📊 Observability & Reliability

### Logging Strategy
- Structured JSON logging with correlation IDs
- Log levels: DEBUG, INFO, WARN, ERROR
- Centralized logging with log aggregation
- Log retention policies

### Error Handling
- Graceful degradation patterns
- Circuit breaker for external dependencies
- Comprehensive error codes and messages
- Error tracking and alerting

### Performance Optimization
- Database connection pooling
- Redis caching for frequently accessed data
- Batch processing for high-throughput scenarios
- Async processing where possible
- Resource limits and monitoring

---

## 📈 Scalability Considerations

### Horizontal Scaling
- Stateless service design
- Database read replicas
- Message queue clustering
- Load balancer configuration
- Auto-scaling policies

### Performance Targets
- **API Response Time:** < 100ms (95th percentile)
- **Job Processing Latency:** < 30s (average)
- **System Availability:** 99.5% uptime
- **Throughput:** 1000+ jobs/minute
- **Concurrent Workers:** 50+ workers

---

## 🎯 Demo Scenarios

### Scenario 1: Basic Job Processing
1. Submit image resize job via API
2. Watch job move through states in dashboard  
3. View processing logs in real-time
4. Check final result and metrics

### Scenario 2: Failure Handling
1. Submit job that will fail
2. Observe retry mechanism
3. Show dead letter queue
4. Demonstrate manual job retry

### Scenario 3: Scaling Demo
1. Submit burst of 100 jobs
2. Show auto-scaling of workers
3. Monitor queue depth and processing rate
4. Demonstrate graceful degradation

### Scenario 4: Workflow Orchestration
1. Submit multi-step workflow
2. Show job dependencies
3. Demonstrate conditional execution
4. View workflow completion

---

## 🚀 Getting Started

### Quick Start (5 minutes)
```bash
git clone https://github.com/yourusername/smart-job-queue
cd smart-job-queue
make dev-start     # Starts everything in Docker
make demo          # Runs demo scenarios
```

### Architecture Decision Records (ADRs)
- [ADR-001: Message Queue Selection](docs/adr/001-message-queue.md)
- [ADR-002: Database Schema Design](docs/adr/002-database-schema.md)  
- [ADR-003: Error Handling Strategy](docs/adr/003-error-handling.md)
- [ADR-004: Monitoring Approach](docs/adr/004-monitoring.md)

---

## 🎬 Documentation & Presentation

### Repository Structure
```
smart-job-queue/
├── services/
│   ├── job-api/           # Job submission API
│   ├── job-worker/        # Job processing workers  
│   ├── job-scheduler/     # Job scheduling service
│   └── notification/      # Notification service
├── web/                   # Dashboard UI
├── cli/                   # Management CLI tool
├── deployments/
│   ├── docker-compose/    # Local development
│   ├── kubernetes/        # K8s manifests
│   └── helm/             # Helm charts
├── docs/                  # Architecture docs
├── scripts/               # Automation scripts
└── tests/                 # Integration tests
```

### Demo Materials
- **README.md:** Comprehensive setup and usage guide
- **Architecture Diagram:** Visual system overview
- **Demo Video:** 10-minute walkthrough showing key features
- **Performance Report:** Load testing results and analysis
- **API Documentation:** OpenAPI/Swagger specs

This PRD demonstrates enterprise-level thinking while using entirely free, local tools that mirror real production patterns. It showcases distributed systems knowledge, reliability engineering, and modern DevOps practices - exactly what senior backend roles are looking for.