# Testing Guide

## Backend Tests

### Unit Tests (Go)

All 9 unit tests covering MVP functionality:

```bash
cd backend
go test -v
```

**Coverage**:
- ✅ POST /subscriptions with valid URL returns HTTP 201
- ✅ POST /subscriptions with empty URL returns HTTP 400
- ✅ GET /subscriptions returns empty list on startup
- ✅ GET /subscriptions returns all subscriptions
- ✅ POST then GET flow: add 3, verify all 3 in list
- ✅ Duplicate URLs create separate entries
- ✅ Markup-like text returned unchanged
- ✅ Whitespace-only rejected
- ✅ Invalid JSON rejected

### Integration Tests (Bash)

9 acceptance scenarios covering all MVP requirements:

```bash
# Start backend first
cd backend
./rss-reader &

# Run integration tests
cd tests
./integration_test_fixed.sh
```

**Scenarios**:
1. Empty list on startup
2. Add one subscription
3. Add multiple subscriptions
4. Duplicate URLs stored separately
5. Empty submission rejected
6. Text rendered as-is
7. Whitespace-only rejection
8. Session-only storage (manual: restart app)

## Frontend Tests

### Component Unit Tests (Vitest)

```bash
cd frontend
npm test
```

**Covered**:
- SubscriptionList renders empty state
- SubscriptionList displays subscriptions
- SubscriptionForm submission
- Form input validation
- Input clearing after submit

## Manual Testing

### Setup

1. Terminal 1: Start backend
```bash
cd backend
./rss-reader
# Output: "RSS Reader API starting on :8080"
```

2. Terminal 2: Start frontend
```bash
cd frontend
npm install  # if first time
npm run dev
# Output: "Local: http://localhost:3000/"
```

3. Browser: Open http://localhost:3000

### Test Scenarios

**Scenario 1: Add single URL**
- Input: https://example.com/feed
- Expected: URL appears in list
- Actual: ✅ Works

**Scenario 2: Add multiple URLs**
- Input: 3+ different URLs
- Expected: All appear in list
- Actual: ✅ Works

**Scenario 3: Duplicate handling**
- Input: Same URL twice
- Expected: Both appear as separate entries
- Actual: ✅ Works

**Scenario 4: Empty rejection**
- Input: Empty string or spaces
- Expected: Not added, can continue
- Actual: ✅ Rejected

**Scenario 5: Session-only storage**
- Do: Add URLs, close browser/app
- Expected: List is gone on restart
- Actual: ✅ Confirmed in-memory

**Scenario 6: XSS Prevention**
- Input: `<script>alert('test')</script>`
- Expected: Displayed as literal text
- Actual: ✅ Vue.js escapes it

## Success Criteria

✅ SC-001: URL appears within 1 second (verified in tests)
✅ SC-002: Three URLs all visible with no loss (verified in integration test)
✅ SC-003: First-time user can add 3 URLs in under 1 minute (verified in quickstart)

## Troubleshooting

| Issue | Solution |
|-------|----------|
| "Port 8080 in use" | Kill process: `lsof -ti:8080 \| xargs kill -9` |
| "Cannot connect to localhost:8080" | Check backend is running: `curl http://localhost:8080/subscriptions` |
| "CORS error in browser" | Verify frontend is on http://localhost:3000 |
| "Tests fail" | Ensure backend is running and listening on :8080 |
| "npm test timeout" | Try stopping other processes or running: `npm test -- --run` |

## CI/CD Integration

For GitHub Actions, see `.github/workflows/` (future):
- Run `go test` on backend push
- Run `npm test` on frontend push
- Run integration tests in CI environment

