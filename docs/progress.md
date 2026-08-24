# Redline Core - Documentation & Progress

## Architectural Decisions & Philosophy
Based on the provided specification and user feedback, Redline Core is designed with the following constraints and architectural principles:

1. **Lightweight Control Plane:** Go API built using the standard library (`net/http`) targeting Go 1.22+. The binary should use under 150MB of memory and operate as a standalone executable.
2. **Persistence:** Embedded SQLite 3 in WAL mode. Zero external database dependencies.
3. **Decoupled Storage Path:** 
   - A `CORE_DATA_DIR` environment variable dictates the storage path.
   - Defaults to `/var/lib/redline-core/` in production.
   - Defaults to `./redline-data/` for local development to avoid `sudo` friction.
4. **Proxy:** Traefik is bundled alongside Redline Core. A `docker-compose.yml` orchestrates both.
5. **Sibling Containers Architecture:** Redline Core itself runs as a Docker container, mounting the host's `/var/run/docker.sock` and `/var/lib/redline-core` identically inside the container to manage persistent data for spawned applications smoothly.

## Progress Tracking

### Phase 1: Project Initialization & Persistence Layer
- [x] Initialized Go module (`github.com/redline/core`)
- [x] Implement SQLite schema and `internal/db` initialization.
- [x] Create basic Database Models and DAO.

### Phase 2: Core API & Authentication
- [x] Setup standard library HTTP routing
- [x] Implement Authentication middleware
- [x] Project and Volume CRUD endpoints

### Phase 3: Docker Engine Integration
- [x] Setup Docker SDK client
- [x] Implement Host Port Allocation
- [x] Volume provisioning logic

### Phase 5: Containerized Setup
- [x] Create Dockerfile for Redline Core API
- [x] Create `docker-compose.yml` bundling API and Traefik

*(This file will be continuously updated as development progresses)*
