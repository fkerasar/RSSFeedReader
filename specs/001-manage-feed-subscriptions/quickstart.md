# Quickstart: MVP Validation & Testing Guide

**Version**: 1.0.0  
**Last Updated**: 2026-12-08  
**Scope**: MVP (Phase 1) – Subscription add & list end-to-end validation

---

## Quick Summary

This guide provides step-by-step instructions to validate that the RSS Feed Reader MVP is working correctly. The MVP's acceptance criteria are:

1. A user can add a feed subscription by pasting a URL.
2. The UI displays the updated list of subscriptions.

This guide covers all acceptance scenarios from [spec.md](spec.md).

---

## Prerequisites

Before starting validation, ensure the following are in place:

- **Backend**: Go 1.21+ installed; RSS Feed Reader backend compiled and ready to run
- **Frontend**: Node.js and npm installed; Vue.js frontend dependencies installed (`npm install`)
- **Environment**:
  - Backend API URL configured (default: `http://localhost:8080`)
  - Frontend dev server URL configured (default: `http://localhost:3000`)
  - Both services can communicate (CORS configured correctly)

### Pre-Flight Checklist

Before running any tests, verify:

```bash
# Backend is running and accessible
$ curl http://localhost:8080/subscriptions
# Expected: HTTP 200 OK with { "subscriptions": [] } or similar

# Frontend runs without errors
$ cd frontend && npm run dev
# Browser should load http://localhost:3000 without console errors

# Frontend can reach backend
# Check browser DevTools Console (F12) for no errors like:
# - "CORS policy denied"
# - "Failed to fetch"
# - Connection refused
```

If any check fails, see [Troubleshooting](#troubleshooting) below.

---

## Validation Scenarios

Each scenario below maps to an acceptance scenario or requirement from [spec.md](spec.md).

### Scenario 1: Empty List on Startup (Base Case)

**Acceptance**: An empty subscription list displays when the application starts.

**Setup**:
1. Stop the application entirely (backend and frontend)
2. Start the backend: `go run ./backend/main.go`
3. Start the frontend: `cd frontend && npm run dev`
4. Open browser to `http://localhost:3000`

**Expected Result**:
- Input field is visible and empty
- Subscription list is empty (no items displayed)
- No console errors in browser DevTools

**Manual Verification**:
- Look at the UI; no URLs should appear in the list
- Inspect the page source; verify no hardcoded subscriptions

---

### Scenario 2: Add One Subscription (Happy Path)

**Acceptance**: A user can submit a URL and see it appear in the list (spec.md, Scenario 1).

**Setup**:
1. Application is running (backend + frontend)
2. Browser shows the empty list from Scenario 1

**Steps**:
1. Click the input field
2. Paste or type a feed URL: `https://devblogs.microsoft.com/dotnet/feed/`
3. Click the "Add Subscription" button (or press Enter, if implemented)

**Expected Result** (within 1 second):
- Input field is cleared (ready for next entry)
- Subscription list shows exactly one item
- The displayed item contains the URL you entered
- No error messages

**Manual Verification**:
```bash
# Backend verification: check stored subscriptions
$ curl http://localhost:8080/subscriptions
# Expected response:
# {
#   "subscriptions": [
#     {
#       "id": "1",
#       "url": "https://devblogs.microsoft.com/dotnet/feed/",
#       "added_at": "2026-12-08T15:39:39Z"
#     }
#   ]
# }
```

---

### Scenario 3: Add Multiple Subscriptions (Accumulation)

**Acceptance**: Adding a second URL preserves the first; the list shows both (spec.md, Scenario 2).

**Setup**:
1. Application is running
2. Browser shows the subscription list with one item from Scenario 2

**Steps**:
1. Click the input field
2. Enter a different URL: `https://example.com/rss`
3. Click "Add Subscription"
4. Wait 1 second; observe the list

**Expected Result**:
- Input field is cleared
- List now shows TWO items
- Both URLs are visible (original + new)
- Items appear in the order added (original first)

**Manual Verification**:
```bash
# Backend verification
$ curl http://localhost:8080/subscriptions
# Expected: Array with 2 Subscription objects
```

**Browser Verification**:
- Open DevTools Console
- Type: `console.log(document.querySelectorAll('li').length)` or inspect the DOM
- Should show 2 list items (or elements representing subscriptions)

---

### Scenario 4: Duplicate URLs are Stored Separately (MVP Behavior)

**Acceptance**: Submitting the same URL twice creates two separate entries (spec.md, Scenario 3; FR-008).

**Setup**:
1. Application is running
2. Browser shows the subscription list with two items from Scenario 3

**Steps**:
1. Click the input field
2. Enter the first URL again: `https://devblogs.microsoft.com/dotnet/feed/`
3. Click "Add Subscription"
4. Wait 1 second; observe the list

**Expected Result**:
- Input field is cleared
- List now shows THREE items
- The first and third items have the same URL (duplicates are allowed)
- All three URLs are visible

**Manual Verification**:
```bash
# Curl backend
$ curl http://localhost:8080/subscriptions | jq '.subscriptions | length'
# Expected: 3
```

---

### Scenario 5: Empty Submission is Rejected (Edge Case)

**Acceptance**: An empty value cannot be added; the user can continue entering a URL (spec.md, Scenario 6; FR-007).

**Setup**:
1. Application is running
2. Browser shows the subscription list with three items from Scenario 4

**Steps**:
1. Leave the input field empty (or delete any text)
2. Click "Add Subscription" (or press Enter)

**Expected Result**:
- No new subscription is added
- List remains at three items
- Input field is still ready for the next entry
- Error message displayed (or silently rejected; spec allows either)

**Manual Verification**:
```bash
# Curl backend
$ curl http://localhost:8080/subscriptions | jq '.subscriptions | length'
# Expected: still 3 (no change)
```

---

### Scenario 6: Markup-Like Text is Rendered Safely (Security)

**Acceptance**: A URL containing markup-like text is displayed as literal text, not interpreted (spec.md, Scenario 5; FR-009).

**Setup**:
1. Application is running
2. Browser shows the current subscription list

**Steps**:
1. Click the input field
2. Enter a suspicious URL: `<script>alert('XSS')</script>`
3. Click "Add Subscription"
4. Observe the list and browser DevTools

**Expected Result**:
- Submission is accepted (non-empty value)
- List shows the malicious-looking text as literal text: `<script>alert('XSS')</script>`
- **No alert pops up** (safe rendering)
- Browser DevTools Console shows no JavaScript errors

**Manual Verification**:
- Right-click the displayed URL item and select "Inspect"
- Verify that the HTML shows the text escaped/encoded (e.g., `&lt;script&gt;...&lt;/script&gt;`)
- **NOT** raw `<script>` tags in the DOM

**Why This Matters**: Vue.js template escaping prevents XSS by default. If raw `v-html` or `.innerHTML` were used, this scenario would fail.

---

### Scenario 7: Session-Only Storage (In-Memory Behavior)

**Acceptance**: Subscriptions are lost when the application closes; they do not persist to disk (spec.md, Scenario 7; FR-006).

**Setup**:
1. Application is running
2. Browser shows the subscription list with several items
3. Note the number of subscriptions displayed

**Steps**:
1. Open DevTools Console in the browser
2. Document the current subscription list (take a screenshot or note URLs)
3. Stop the backend application: `Ctrl+C` in the terminal where `go run` was started
4. Keep the frontend running (or restart it)
5. Start the backend again: `go run ./backend/main.go`
6. Refresh the browser (`F5`) or close and reopen the tab
7. Observe the subscription list

**Expected Result**:
- Subscription list is now empty (or shows only subscriptions from new session)
- Previous subscriptions are not restored
- Backend shows 0 subscriptions: `curl http://localhost:8080/subscriptions` returns `{ "subscriptions": [] }`

**Manual Verification**:
```bash
# After restarting backend
$ curl http://localhost:8080/subscriptions
# Expected: empty subscriptions array
```

---

## Automated API Tests (Backend)

If the project includes automated tests, run them to validate the backend behavior:

```bash
# From the backend directory
$ go test ./... -v

# Expected output:
# TestAddSubscription/valid_url (PASS)
# TestAddSubscription/empty_url (PASS)
# TestGetSubscriptions/returns_list (PASS)
# TestGetSubscriptions/empty_list (PASS)
# ...
```

**Test Coverage** (required):
- ✅ POST /subscriptions with valid URL → HTTP 201, subscription stored
- ✅ POST /subscriptions with empty URL → HTTP 400, error message
- ✅ GET /subscriptions returns all stored subscriptions
- ✅ Multiple POSTs result in multiple entries (duplicates allowed)
- ✅ GET /subscriptions after empty POST returns unchanged list

---

## Automated Component Tests (Frontend)

If the project includes Vue.js component tests, run them:

```bash
# From the frontend directory
$ npm run test

# Expected output:
# SubscriptionList.spec.js
#   ✓ renders subscription list
#   ✓ adds subscription on form submit
#   ✓ clears input field after submit
#   ✓ displays error on empty input
#   ✓ renders URL as text (not HTML)
# ...
```

**Test Coverage** (required):
- ✅ Component renders input field and list
- ✅ Form submission calls API
- ✅ Submitted URL appears in list
- ✅ Empty submission is rejected
- ✅ Markup-like URLs are escaped (not executed)

---

## End-to-End Acceptance Scenarios

After all individual scenarios pass, run a comprehensive test:

**Comprehensive Flow**:
1. Start fresh: restart backend and frontend
2. Verify empty list (Scenario 1)
3. Add 3 different URLs in sequence (Scenarios 2–3)
4. Verify all 3 appear in the list
5. Submit an empty value; verify no change (Scenario 5)
6. Submit a URL with markup; verify safe rendering (Scenario 6)
7. Restart backend; verify list is empty (Scenario 7)

**MVP Success Criteria** (all must pass):
- ✅ User can add a subscription by URL in under 1 second
- ✅ All added subscriptions appear in the displayed list
- ✅ Empty submissions are rejected
- ✅ Subscriptions are session-only (not persisted)
- ✅ URLs are rendered safely (no script execution)
- ✅ Duplicates are stored as separate entries

If all scenarios pass, **the MVP is working**.

---

## Troubleshooting

### Backend not responding

**Symptom**: `curl http://localhost:8080/subscriptions` returns connection refused

**Solution**:
1. Verify backend is running: `ps aux | grep "go run"`
2. Check the port is correct (default 8080); see `.specify/config` or backend main.go
3. Restart backend: stop (`Ctrl+C`) and start again
4. If the port is in use, kill the process: `lsof -ti:8080 | xargs kill -9`

### Frontend cannot reach backend (CORS error)

**Symptom**: Browser Console shows `Access to XMLHttpRequest at 'http://localhost:8080/...' from origin 'http://localhost:3000' has been blocked by CORS policy`

**Solution**:
1. Verify backend CORS configuration allows `http://localhost:3000`
2. Restart backend
3. Restart frontend dev server: `npm run dev`
4. Clear browser cache: `Ctrl+Shift+Delete` (or DevTools > Application > Clear site data)
5. Hard refresh: `Ctrl+Shift+R` (or Cmd+Shift+R on macOS)

### Frontend fails to start (npm issues)

**Symptom**: `npm run dev` fails with module not found or similar

**Solution**:
1. Reinstall dependencies: `rm -rf node_modules package-lock.json && npm install`
2. Verify Node.js version: `node --version` (should be 14+)
3. Check for syntax errors: `npm run lint`

### Subscriptions appear but don't persist

**Symptom**: After restart, subscriptions are gone

**Expected Behavior**: This is correct for MVP! In-memory storage is intentional. No action needed.

---

## Referencing Design Artifacts

This quickstart references:
- **Acceptance Scenarios**: [spec.md](spec.md) – User Scenarios & Testing section
- **Functional Requirements**: [spec.md](spec.md) – FR-001 through FR-009
- **API Contract**: [contracts/api.md](contracts/api.md) – POST /subscriptions, GET /subscriptions
- **Data Model**: [data-model.md](data-model.md) – Subscription entity schema
- **Constitution**: [../.specify/memory/constitution.md](../.specify/memory/constitution.md) – Principles II (safe data handling) & IV (verified behavior)

---

## Next Steps

After MVP validation is complete:
1. Use [tasks.md](tasks.md) (created by `/speckit-tasks` command) to identify implementation tasks
2. Begin development following the task breakdown
3. Re-run this validation guide after each task to confirm acceptance criteria are met

For extended-MVP (feed fetching & item display), a separate validation guide will be created.
