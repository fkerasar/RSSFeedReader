---

description: "Task list for Manage Feed Subscriptions MVP implementation"

---

# Tasks: Manage Feed Subscriptions

**Input**: Design documents from `/specs/001-manage-feed-subscriptions/`

**Prerequisites**: 
- plan.md ✅ (web application: Go backend + Vue.js frontend, in-memory storage)
- spec.md ✅ (1 user story: add & view subscriptions, P1 MVP scope)
- data-model.md ✅ (Subscription entity with id, url, added_at)
- contracts/ ✅ (REST API: POST /subscriptions, GET /subscriptions)
- research.md ✅ (6 technical decisions resolved)
- quickstart.md ✅ (7 validation scenarios + acceptance criteria)

**Tests**: Included as part of each phase (unit + integration tests for backend, component tests for frontend)

**Organization**: Tasks are grouped by user story to enable independent implementation and testing. Single user story (US1) means sequential execution, but tasks within phases are marked for parallelization where possible.

## Format: `- [ ] [ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story (US1 for MVP)
- Include exact file paths in descriptions

## Path Conventions

- **Backend**: `backend/` directory at repository root
- **Frontend**: `frontend/` directory at repository root
- Backend structure: `backend/main.go`, `backend/handlers/`, `backend/models/`, `backend/tests/`
- Frontend structure: `frontend/src/`, `frontend/tests/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and directory structure

- [ ] T001 Create backend project structure with main.go, handlers/, models/, tests/ directories
- [ ] T002 Create frontend project structure with src/, src/components/, src/services/, tests/ directories
- [ ] T003 [P] Initialize Go project with module initialization and standard library dependencies
- [ ] T004 [P] Initialize Vue.js 3+ project with vite/build configuration and dev environment
- [ ] T005 [P] Setup Go testing framework with example test file
- [ ] T006 [P] Setup Vitest for Vue.js component testing

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before US1 implementation

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T007 Setup HTTP server in backend/main.go with routing framework (net/http or chi router)
- [ ] T008 [P] Implement CORS middleware in backend/main.go (allow localhost:3000 for frontend)
- [ ] T009 [P] Setup in-memory thread-safe subscription store with sync.Mutex in backend/main.go
- [ ] T010 Setup Vue.js main app component (frontend/src/App.vue) with reactive state and basic structure
- [ ] T011 Setup API client service in frontend/src/services/api.js with axios/fetch configuration

**Checkpoint**: Foundation ready - User Story 1 implementation can now begin in parallel phases

---

## Phase 3: User Story 1 - Add and View Subscriptions (Priority: P1) 🎯 MVP

**Goal**: Enable user to submit feed URLs and see them appear in a displayed list during the current application session

**Independent Test**: Start with empty list, submit two different feed URLs, verify both appear in the list without syntax validation

### Tests for User Story 1 (included as separate checkpoints)

#### Backend Contract Tests

- [ ] T012 [P] [US1] Create backend test file backend/tests/handlers_test.go
- [ ] T013 [P] [US1] Write test for POST /subscriptions with valid URL returns HTTP 201 and created Subscription (data-model.md: Subscription.url, Subscription.id, Subscription.added_at)
- [ ] T014 [P] [US1] Write test for POST /subscriptions with empty URL returns HTTP 400 Bad Request
- [ ] T015 [P] [US1] Write test for GET /subscriptions returns empty list on startup
- [ ] T016 [P] [US1] Write test for GET /subscriptions returns all added subscriptions in order
- [ ] T017 [P] [US1] Write test for POST then GET flow: add 3 subscriptions, verify all 3 in returned list
- [ ] T018 [P] [US1] Write test for POST /subscriptions with duplicate URL creates separate entries (no deduplication)
- [ ] T019 [P] [US1] Write test for POST /subscriptions with markup-like text in URL is returned as-is (no HTML parsing)

#### Frontend Component Tests

- [ ] T020 [P] [US1] Create frontend test file frontend/tests/SubscriptionList.spec.js
- [ ] T021 [P] [US1] Write test for SubscriptionList component renders empty list initially
- [ ] T022 [P] [US1] Write test for SubscriptionList component displays subscription URLs from props
- [ ] T023 [P] [US1] Write test for SubscriptionForm component submission calls onSubmit callback

#### Integration Tests

- [ ] T024 [US1] Write end-to-end acceptance test scenario: start app, submit 2 URLs via frontend, verify both appear in list within 1 second (spec.md SC-001, SC-002)

### Implementation for User Story 1

#### Backend Implementation

- [ ] T025 [P] [US1] Create Subscription model in backend/models/subscription.go with fields: id (string), url (string), added_at (time.Time); include JSON tags (data-model.md: Subscription entity schema)
- [ ] T026 [US1] Implement POST /subscriptions handler in backend/handlers/subscriptions.go (backend/main.go imports and registers handler); validates non-empty URL per data-model.md validation rules, creates Subscription with timestamp, stores in thread-safe store, returns HTTP 201 with Subscription JSON
- [ ] T027 [US1] Implement GET /subscriptions handler in backend/handlers/subscriptions.go; returns HTTP 200 with JSON array of all stored subscriptions in order added
- [ ] T028 [US1] Implement error handling and logging in backend/handlers/subscriptions.go; log requests, errors, and return appropriate HTTP status codes per contracts/api.md

#### Frontend Implementation

- [ ] T029 [P] [US1] Create SubscriptionList component in frontend/src/components/SubscriptionList.vue; displays list of subscriptions with v-for loop, renders URL as text (never v-html), handles empty state
- [ ] T030 [P] [US1] Create SubscriptionForm component in frontend/src/components/SubscriptionForm.vue; input field for URL, submit button, validates non-empty input before submission
- [ ] T031 [US1] Implement addSubscription() function in frontend/src/services/api.js; calls POST /subscriptions with url field, returns created Subscription object, handles errors per contracts/api.md
- [ ] T032 [US1] Implement getSubscriptions() function in frontend/src/services/api.js; calls GET /subscriptions, returns array of subscriptions, handles errors
- [ ] T033 [US1] Integrate SubscriptionList and SubscriptionForm in frontend/src/App.vue; manage subscriptions state, fetch on mount, update after submission, pass data to components

#### Configuration & Documentation

- [ ] T034 [P] [US1] Configure environment variables: backend API port (default 8080), frontend API URL (default http://localhost:8080), frontend dev port (default 3000)
- [ ] T035 [US1] Create README.md in repository root with: how to run backend (go run backend/main.go), how to run frontend (npm run dev), expected URL format, manual test steps

**Checkpoint**: User Story 1 fully functional and independently testable

---

## Phase 4: Polish & Cross-Cutting Concerns

**Purpose**: Improvements and documentation that enhance MVP quality

- [ ] T036 [P] Code cleanup and formatting (Go: gofmt, Vue.js: prettier or eslint)
- [ ] T037 [P] Documentation updates: add API endpoint examples to README.md, include CORS configuration notes
- [ ] T038 Validate quickstart.md scenarios manually: empty list, add 1 URL, add multiple, duplicates, empty rejection, markup-as-text, session-only storage (spec.md acceptance scenarios 1-7)
- [ ] T039 Setup CI/CD configuration (optional for MVP): GitHub Actions to run backend tests, frontend tests on push
- [ ] T040 Cross-platform testing: verify backend and frontend run on Windows, macOS, Linux with no hardcoded paths

---

## Phase Completion Checkpoints

| Phase | Checkpoint | Verification |
|-------|-----------|--------------|
| **Phase 1** | Setup complete | Directories created, project files initialized |
| **Phase 2** | Foundation ready | HTTP server running, CORS configured, store initialized, Vue.js app renders, API client configured |
| **Phase 3** | US1 complete ✅ MVP | POST /subscriptions works, GET /subscriptions works, frontend submits and displays URLs, all 7 user scenarios pass |
| **Phase 4** | Polish complete | Code clean, docs updated, quickstart validated, cross-platform tested |

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS US1
- **User Story 1 (Phase 3)**: Depends on Foundational phase completion
- **Polish (Phase 4)**: Depends on US1 completion (optional but recommended before ship)

### Within Phase 3 (User Story 1) Execution Order

1. **Write tests first** (T012-T024) - Tests must FAIL before implementation
2. **Backend models** (T025) - Define Subscription struct
3. **Backend endpoints** (T026-T028) - Implement handlers and routing
4. **Backend validation** - Tests should now PASS
5. **Frontend components** (T029-T030) - Build UI structure
6. **Frontend API client** (T031-T032) - Implement HTTP communication
7. **Frontend integration** (T033) - Wire components together
8. **End-to-end test** (T024) - User scenario validation
9. **Configuration & docs** (T034-T035) - Setup instructions

### Parallel Opportunities Within Phase 3

- **Backend components can run in parallel**:
  - T025: Subscription model (no dependencies)
  - T026-T027: Handlers (depend on T025)
  
- **Frontend components can run in parallel**:
  - T029-T030: Components (independent of each other)
  - T031-T032: API functions (independent of each other)
  
- **Backend tests and frontend tests run independently**:
  - T012-T019: Backend tests (no frontend dependency)
  - T020-T023: Frontend tests (no backend dependency)

- **Backend and frontend development can be fully parallel**:
  - Backend developer: T025-T028, T012-T019
  - Frontend developer: T029-T033, T020-T023
  - Integration: T024, T034-T035

### Parallel Example: User Story 1 Backend & Frontend Teams

**Backend Team** (can run in parallel with frontend):
```
T025: Create Subscription model
  ├─ T026: POST /subscriptions handler
  ├─ T027: GET /subscriptions handler
  └─ T028: Error handling & logging

T012-T019: Backend tests (write, then verify handlers pass)
```

**Frontend Team** (can run in parallel with backend):
```
T029: SubscriptionList component
T030: SubscriptionForm component
T031: addSubscription() API function
T032: getSubscriptions() API function
  └─ T033: App.vue integration

T020-T023: Frontend tests (write, then verify components pass)
```

**Integration** (after both teams complete):
```
T024: End-to-end acceptance test
T034-T035: Configuration & documentation
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. ✅ Complete Phase 1: Setup (T001-T006)
2. ✅ Complete Phase 2: Foundational (T007-T011)
3. ✅ Complete Phase 3: User Story 1 (T012-T035)
   - Write all tests first (T012-T024)
   - Implement backend (T025-T028)
   - Implement frontend (T029-T033)
   - Configure environment (T034-T035)
4. **STOP and VALIDATE**: Run quickstart.md scenarios manually (spec.md acceptance scenarios 1-7)
5. **SHIP MVP**: Deploy or demo if quality gates pass

### Success Criteria for MVP Release

✅ **SC-001**: Submitted non-empty URL appears in list within 1 second (T024 validates)
✅ **SC-002**: Three submitted URLs all visible with no loss (T024 validates)
✅ **SC-003**: First-time user can add 3 URLs in under 1 minute (T034-T035 enables with README)

### No Persistence Gate

Verify edge case (spec.md scenario 7): subscriptions are lost on application restart
- Backend: data stored only in memory, no database reads/writes
- Frontend: state cleared on page refresh

---

## Task Dependencies Summary

**Graph Structure** (→ = depends on):

```
T001 → T002 → T003, T004, T005, T006
                ↓
           T007 → T008, T009
           T010 → T011
                ↓
         [Phase 2 Complete]
                ↓
T012-T019 (backend tests) → T025 → T026-T028
T020-T023 (frontend tests) → T029-T033
                ↓
            T024 (integration test, requires T026-T028, T033)
                ↓
         T034-T035 (config & docs)
                ↓
         T036-T040 (polish)
```

---

## Notes

- **[P] marking**: Only tasks with truly independent files (different modules, no data dependencies) are marked
- **[US1] marking**: All Phase 3 tasks map to User Story 1 (the only MVP story)
- **Data model citations**: 
  - T025: Subscription model per data-model.md "Schema" section with id, url, added_at fields
  - T026: Non-empty validation per data-model.md "Validation Rules" section
  - T029: URL rendering per data-model.md "Frontend State" and "Validation Rules" (safe text, no v-html)
- **Contract citations**:
  - T026, T027: Endpoints per contracts/api.md "Endpoint: POST /subscriptions" and "Endpoint: GET /subscriptions"
  - T028: HTTP status codes per contracts/api.md "Error Handling" table
  - T031, T032: API client implementation per contracts/api.md "Implementation Notes" and pseudocode
  - T031: CORS per contracts/api.md "CORS Configuration" (frontend at localhost:3000)
- **Spec citations**:
  - T024, T038: Acceptance scenarios per spec.md "Acceptance Scenarios" (7 user scenarios)
  - T035: User experience per spec.md "Success Criteria" (1-minute first-time-user goal)
- **Tests are OPTIONAL** in general, but this MVP REQUESTS tests per constitution Principle IV (verified behavior). Tests are written first (TDD), must FAIL before implementation, then implementation makes them PASS.
- **Commit after each logical group**: After T006, T011, T024, T035 are good checkpoints
- **Stop at any checkpoint** to validate story independently before proceeding to polish

---

## Total Task Count: 40 Tasks

**Breakdown by Phase**:
- Phase 1 (Setup): 6 tasks
- Phase 2 (Foundational): 5 tasks
- Phase 3 (User Story 1): 24 tasks
  - Backend tests: 8 tasks (T012-T019)
  - Frontend tests: 4 tasks (T020-T023)
  - Integration tests: 1 task (T024)
  - Backend implementation: 4 tasks (T025-T028)
  - Frontend implementation: 5 tasks (T029-T033)
  - Configuration & docs: 2 tasks (T034-T035)
- Phase 4 (Polish): 5 tasks

**Parallel opportunities**: 
- All Phase 1 tasks marked [P]: 4 tasks
- All Phase 2 Foundational tasks marked [P]: 3 tasks (T008, T009, T003, T004, T005, T006)
- Backend and frontend teams can fully parallelize Phase 3
- Phase 1 and Phase 2 can partially overlap (T007 can start while T005-T006 finish)

**MVP Scope**: Phase 1 + Phase 2 + Phase 3 (complete user story 1)

**Suggested team assignment** (2 developers):
- **Developer A**: Backend (T007-T011, T012-T019, T025-T028)
- **Developer B**: Frontend (T010-T011, T020-T023, T029-T033)
- **Both**: T034-T035 (config & docs), T036-T040 (polish), T024 (integration test)
