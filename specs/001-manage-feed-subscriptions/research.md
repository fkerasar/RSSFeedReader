# Phase 0: Research & Decision Documentation

**Completed**: 2026-12-08  
**Status**: All decisions resolved; no NEEDS CLARIFICATION items remain.

## Decision Summary

The technical approach is fully specified by stakeholder documents (ProjectGoals.md and TechStack.md). No research items required additional investigation.

### Decision 1: Backend Technology – Go Web API

**Decision**: Go 1.21+ with standard library HTTP handler (or minimal router like chi/mux).

**Rationale**:
- Cross-platform (Windows, macOS, Linux) with single binary distribution
- Fast startup and minimal resource overhead for local development
- Straightforward HTTP API pattern for subscription add/list operations
- Supports future feed fetching and background operations without architecture changes

**Alternatives Considered**:
- Python (FastAPI, Flask): Requires runtime installation; slightly slower startup
- Node.js (Express, Fastify): Heavier footprint; overkill for MVP subscription API
- Rust (Actix, Axum): Steeper learning curve; unnecessary for MVP scope

**Selection Rationale**: Go balances simplicity, performance, and future scalability. For MVP scope (add + list subscriptions), standard library is sufficient.

---

### Decision 2: Frontend Technology – Vue.js 3+

**Decision**: Vue.js 3+ with composition API for subscription UI and state management.

**Rationale**:
- Lightweight reactive framework suitable for a simple two-component UI (input + list)
- Excellent for rapid development with clear template syntax
- Built-in XSS protection via template escaping (safe handling of user URLs per constitution Principle II)
- npm ecosystem provides HTTP clients (axios/fetch) and testing tools (Vitest)

**Alternatives Considered**:
- React: More verbose for this scale; overkill for MVP
- Svelte: Smaller bundle; similar capabilities; Vue.js more widely known in team context
- Plain HTML + vanilla JS: Feasible but loses reactive updates; would require manual DOM manipulation

**Selection Rationale**: Vue.js strikes the right balance for MVP: fast development, safe by default, easy to test, and familiar to web developers.

---

### Decision 3: State Management – In-Memory (MVP only)

**Decision**: Backend stores subscriptions in a thread-safe in-memory data structure (Go map or slice); frontend stores submitted URLs in Vue.js component state.

**Rationale**:
- MVP requirement: "Subscriptions are available only for the current application session and are not retained after the application closes."
- Simplest possible implementation; zero persistence overhead
- Clear separation: backend owns subscription state, frontend owns UI state
- Aligns with constitution Principle III (minimal architecture)

**Alternatives Considered**:
- SQLite (local file database): Not needed for MVP; adds file I/O and schema management overhead
- LocalStorage/SessionStorage (frontend): Would enable persistence; violates MVP non-persistence requirement

**Selection Rationale**: In-memory storage directly fulfills MVP requirement while keeping implementation minimal.

---

### Decision 4: API Contract – RESTful JSON

**Decision**: Backend exposes two endpoints:
1. `POST /subscriptions` – Add a subscription
2. `GET /subscriptions` – Retrieve all subscriptions

**Rationale**:
- Familiar REST pattern
- JSON is language-neutral and human-readable for debugging
- Straightforward implementation in Go (Marshal/Unmarshal)
- Easy to test with curl, Postman, or simple HTTP clients

**Alternatives Considered**:
- GraphQL: Overkill for two simple operations
- gRPC: Requires protobuf; unnecessarily complex for local MVP
- XML: JSON more modern and easier to debug in browser

**Selection Rationale**: REST + JSON is the simplest pattern that meets MVP API requirements.

---

### Decision 5: Configuration – Environment-Based API URL

**Decision**: Frontend reads backend API URL from environment variable at build time (or runtime config file) instead of hardcoding.

**Rationale**:
- Supports development (localhost:3000), testing, and future deployment scenarios
- Separates configuration from code (constitution Principle III)
- Cross-platform: Windows, macOS, Linux all support environment variables
- Simple to implement in both Go and Vue.js build processes

**Alternatives Considered**:
- Hardcoded URL: Works for local development but breaks on different machines/ports
- Discovery/auto-detection: Unnecessary complexity for single local user scenario

**Selection Rationale**: Environment configuration provides flexibility without adding code complexity.

---

### Decision 6: Testing Strategy – Unit + Integration + Manual Acceptance

**Decision**:
- Backend: Go `testing` package for API endpoint unit/integration tests
- Frontend: Vitest or Jest for component unit tests; manual browser testing for acceptance
- Acceptance: User can add 2+ URLs and see them all appear in list within 1 second

**Rationale**:
- MVP scope is small (2 endpoints, 1 component); unit tests cover the logic
- Integration tests verify backend+frontend contract (HTTP + JSON)
- Manual acceptance testing validates user scenario (SC-001, SC-002)
- No need for end-to-end automation (Selenium/Cypress) for MVP

**Alternatives Considered**:
- End-to-end (E2E) automation: Overkill for MVP; manual testing faster to set up
- No testing: Violates constitution Principle IV (verified behavior)

**Selection Rationale**: Lightweight testing strategy matches MVP scope while maintaining quality gate compliance.

---

## Resolved Items

| Item | Resolution | Link |
|------|-----------|------|
| Backend language | Go 1.21+ standard library HTTP | TechStack.md section "Why Go Web API + Vue.js?" |
| Frontend language | Vue.js 3+ composition API | TechStack.md section "Why Go Web API + Vue.js?" |
| State storage | In-memory map/slice (no persistence) | ProjectGoals.md section "Delivery approach"; spec.md "Edge Cases" |
| API pattern | REST + JSON (2 endpoints) | TechStack.md section "Responsibilities" |
| Configuration | Environment-based API URL | TechStack.md section "Configuration best practices" |
| Testing approach | Unit + integration + manual acceptance | ProjectGoals.md "Local development checklist" |

---

## Next Steps

Phase 0 research is **COMPLETE**. All technical decisions are resolved and aligned with:
- ProjectGoals.md MVP scope and delivery approach
- TechStack.md technology justification and configuration strategy
- Constitution principles (especially I, II, III, V)

Proceed to **Phase 1: Design & Contracts** to generate:
1. `data-model.md` – Entity definitions (Subscription)
2. `contracts/` – API contract definitions
3. `quickstart.md` – Validation and testing guide
