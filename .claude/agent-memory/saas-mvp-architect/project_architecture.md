---
name: Clipper MVP architecture decisions
description: Core architecture decisions for the video clipping SaaS MVP -- stack, patterns, and conventions
type: project
---

Video clipping SaaS MVP that receives long videos, transcribes, scores segments, and generates short clips.

**Why:** Building a sellable MVP quickly with a clean, extensible architecture.

**How to apply:**
- Stack: Go 1.24, Chi router, PostgreSQL 16, Redis 7, ffmpeg, Docker Compose
- Two separate binaries: `cmd/api` (HTTP server) and `cmd/worker` (background job processor)
- SQLC generates code into `db/sqlc/` from queries in `db/queries/` and migrations in `db/migrations/`
- SQLC uses `pgtype.UUID`, `pgtype.Timestamptz`, `pgtype.Text`, `pgtype.Float8` -- repositories in `internal/repository/` convert to/from domain types using helpers in `convert.go`
- Domain entities use `google/uuid.UUID` and standard Go types
- Interfaces defined in `internal/domain/interfaces.go`: VideoRepository, JobRepository, TranscriptRepository, ClipCandidateRepository, GeneratedClipRepository, MediaProcessor, TranscriptionProvider, ScoringStrategy, Queue
- Job claiming uses `SELECT ... FOR UPDATE SKIP LOCKED` for safe concurrent worker access
- Redis queue is used for fast job notification, with DB polling as fallback
- Storage is local filesystem with path abstraction in `internal/storage/local.go`
- Transcription uses mock provider for MVP, with interface ready for Whisper/external API
- Scoring uses heuristic strategy (word density, questions, exclamations, strong phrases)
