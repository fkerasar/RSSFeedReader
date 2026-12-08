# API Contracts

**Version**: 1.0.0  
**Last Updated**: 2026-12-08  
**Scope**: MVP (Phase 1) – Subscription add & list operations only

---

## Overview

The backend exposes a RESTful API for subscription management. The frontend communicates with the backend via JSON over HTTP.

**Base URL**: Configured via environment variable (e.g., `http://localhost:8080` for local development)

**Content-Type**: `application/json` for all requests and responses

---

## Endpoint: POST /subscriptions

### Purpose
Add a new subscription URL to the in-memory list.

### Request

**Method**: `POST`

**URL**: `/subscriptions`

**Headers**:
```
Content-Type: application/json
```

**Body** (JSON):
```json
{
  "url": "https://devblogs.microsoft.com/dotnet/feed/"
}
```

**Constraints**:
- `url` field is required
- `url` must be a non-empty string (no empty strings or whitespace-only values)
- No validation of URL syntax or feed accessibility

### Response

**Success (HTTP 201 Created)**:
```json
{
  "id": "1",
  "url": "https://devblogs.microsoft.com/dotnet/feed/",
  "added_at": "2026-12-08T15:39:39Z"
}
```

**Error – Empty URL (HTTP 400 Bad Request)**:
```json
{
  "error": "URL is required and must not be empty"
}
```

**Error – Malformed JSON (HTTP 400 Bad Request)**:
```json
{
  "error": "Invalid JSON in request body"
}
```

**Error – Server Error (HTTP 500 Internal Server Error)**:
```json
{
  "error": "Internal server error"
}
```

---

## Endpoint: GET /subscriptions

### Purpose
Retrieve the list of all subscriptions added during the current session.

### Request

**Method**: `GET`

**URL**: `/subscriptions`

**Headers**: (none required)

**Body**: (empty)

### Response

**Success (HTTP 200 OK)**:
```json
{
  "subscriptions": [
    {
      "id": "1",
      "url": "https://devblogs.microsoft.com/dotnet/feed/",
      "added_at": "2026-12-08T15:39:39Z"
    },
    {
      "id": "2",
      "url": "https://example.com/rss",
      "added_at": "2026-12-08T15:40:00Z"
    }
  ]
}
```

**Empty List (HTTP 200 OK)**:
```json
{
  "subscriptions": []
}
```

**Error – Server Error (HTTP 500 Internal Server Error)**:
```json
{
  "error": "Internal server error"
}
```

---

## CORS Configuration

The backend MUST implement CORS to allow the frontend origin:

**Allowed Origins**: 
- Development: `http://localhost:3000` (Vue.js dev server)
- Production/Testing: Configured via environment variable

**Allowed Methods**: `GET`, `POST`, `OPTIONS`

**Allowed Headers**: `Content-Type`

**Credentials**: Not required for MVP

**Example Go CORS Middleware**:
```go
w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
```

---

## Error Handling

All error responses include an `error` field with a human-readable message.

| Scenario | HTTP Status | Error Message | 
|----------|-------------|---------------|
| Empty URL submitted | 400 | "URL is required and must not be empty" |
| Malformed JSON | 400 | "Invalid JSON in request body" |
| Missing required field | 400 | "Missing required field: url" |
| Server error | 500 | "Internal server error" |

---

## Request/Response Flow Diagram

```
Frontend (Vue.js)                    Backend (Go API)
     |                                       |
     | 1. User submits URL                   |
     | ======== POST /subscriptions ======> |
     |    { "url": "..." }                   |
     |                                       |
     |                        2. Validate (non-empty)
     |                        3. Create Subscription
     |                        4. Store in memory
     |                        5. Return created object
     | <======== HTTP 201, Subscription ===== |
     |    { "id", "url", "added_at" }        |
     |                                       |
     | 6. Frontend updates local state        |
     | 7. User sees URL in list               |
     |                                       |
     | 8. User submits another URL            |
     | ======== POST /subscriptions ======> |
     |    { "url": "..." }                   |
     |                                       |
     | <======== HTTP 201, Subscription ===== |
     |                                       |
     | 9. (Optional) GET all subscriptions    |
     | ======== GET /subscriptions =======>  |
     |                                       |
     | <======== HTTP 200, Array ============ |
     |    { "subscriptions": [...] }         |
```

---

## Implementation Notes

### Backend (Go)

1. **HTTP Framework**: Use Go standard library `net/http` or lightweight router (e.g., `chi`, `mux`)
2. **Request Parsing**: Use `json.Unmarshal` to parse request body
3. **Response Serialization**: Use `json.Marshal` to serialize Subscription objects
4. **Thread Safety**: Protect subscription store with `sync.Mutex` for concurrent requests
5. **Logging**: Log all requests and errors for debugging

### Frontend (Vue.js)

1. **HTTP Client**: Use `axios` or Fetch API
2. **Request Construction**: Build JSON payload with `url` field
3. **Error Handling**: Check HTTP status code; display user-friendly error messages
4. **State Management**: Update Vue reactive state after successful POST; refresh GET list
5. **Configuration**: Read API base URL from environment (e.g., `process.env.VUE_APP_API_URL`)

---

## Example Implementation (Pseudocode)

### Backend (Go)

```go
// POST /subscriptions handler
func AddSubscription(w http.ResponseWriter, r *http.Request) {
    var req struct { URL string `json:"url"` }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, `{"error": "Invalid JSON in request body"}`, 400)
        return
    }
    
    if strings.TrimSpace(req.URL) == "" {
        http.Error(w, `{"error": "URL is required and must not be empty"}`, 400)
        return
    }
    
    store.Lock()
    sub := Subscription{
        ID:      fmt.Sprintf("%d", store.nextID),
        URL:     req.URL,
        AddedAt: time.Now(),
    }
    store.subscriptions = append(store.subscriptions, sub)
    store.nextID++
    store.Unlock()
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(201)
    json.NewEncoder(w).Encode(sub)
}

// GET /subscriptions handler
func GetSubscriptions(w http.ResponseWriter, r *http.Request) {
    store.Lock()
    list := store.subscriptions
    store.Unlock()
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{"subscriptions": list})
}
```

### Frontend (Vue.js)

```javascript
// API client
import axios from 'axios';

const apiURL = process.env.VUE_APP_API_URL || 'http://localhost:8080';

export async function addSubscription(url) {
    const response = await axios.post(`${apiURL}/subscriptions`, { url });
    return response.data;
}

export async function getSubscriptions() {
    const response = await axios.get(`${apiURL}/subscriptions`);
    return response.data.subscriptions;
}

// Vue component usage
const subscriptions = ref([]);

async function submitURL(url) {
    if (!url.trim()) {
        alert('URL cannot be empty');
        return;
    }
    
    try {
        await addSubscription(url);
        subscriptions.value = await getSubscriptions();
    } catch (error) {
        alert(`Error: ${error.response?.data?.error || 'Unknown error'}`);
    }
}
```

---

## MVP Acceptance

| Requirement | Verified By |
|------------|------------|
| POST /subscriptions creates subscription | Automated test: submit URL, verify HTTP 201 |
| GET /subscriptions returns list | Automated test: add 2 URLs, GET, verify list contains both |
| Empty URL rejected | Automated test: submit empty string, verify HTTP 400 |
| URL rendered as text (safe) | Manual: check browser DOM, verify no script tags |
| CORS allows frontend | Manual: check browser DevTools, verify no CORS errors |
| Duplicates stored separately | Automated test: submit same URL twice, verify 2 entries |
