# Data Model: Feed Subscriptions MVP

**Version**: 1.0.0  
**Last Updated**: 2026-12-08  
**Scope**: MVP (Phase 1) – Subscription add & list only

---

## Entity: Subscription

A subscription is a single URL value submitted by the user during the current application session. Each submission creates a separate entry in the displayed list; duplicates are not deduplicated (by design for MVP).

### Schema

```go
type Subscription struct {
    ID        string    `json:"id"`        // Unique identifier (UUID or sequence number)
    URL       string    `json:"url"`       // User-provided URL text (not validated)
    AddedAt   time.Time `json:"added_at"`  // Timestamp when added
}
```

### Properties

| Property | Type | Constraints | Description |
|----------|------|-------------|-------------|
| `id` | string | Required, unique within session | Unique identifier for each subscription. Can be a UUID or sequential number. Used internally by backend; frontend may display as list index. |
| `url` | string | Required, non-empty, any text | The user-submitted URL. No syntax validation or feed verification is performed. Rendered as literal text in UI. |
| `added_at` | timestamp | Required, set at insertion | When the subscription was added (useful for future sorting/filtering). |

### Validation Rules

- **Non-empty check**: A subscription MUST NOT be created if `url` is empty or contains only whitespace.
- **No feed validation**: The backend MUST NOT attempt to fetch, validate, or parse the URL as a feed.
- **No duplicate detection**: The same URL submitted twice creates two separate subscription entries (MVP scope).
- **Text rendering (frontend)**: The `url` MUST be rendered as literal text in the Vue.js UI; Vue.js template escaping ensures safe handling of markup-like content.

### State Transitions

```
[ User Submits URL ] 
            ↓
[ Backend validates non-empty ]
            ↓
[ Yes: Create Subscription, store in memory ]
[ No:  Reject silently, return error ]
            ↓
[ Frontend requests updated list ]
            ↓
[ UI displays all subscriptions ]
```

**MVP Scope**: 
- State exists only for the current application session.
- No persistence across application restarts.
- No removal/deletion of subscriptions (future feature).
- No transition to "fetching" or "failed" states (feed operations outside MVP).

---

## Collection: Subscriptions (In-Memory List)

### Backend Storage

```go
// Global or struct-scoped, protected by sync.Mutex for thread safety
type SubscriptionStore struct {
    mu            sync.Mutex
    subscriptions []Subscription
    nextID        int64
}
```

**Constraints**:
- Thread-safe access via mutex
- Subscriptions added during session; list cleared on application restart
- Order: subscriptions appear in the order they were added (FIFO)

### Frontend State

```javascript
// Vue.js component data
const subscriptions = ref([]);  // Reactive list of subscriptions
```

**Constraints**:
- Frontend maintains a local copy synchronized with backend via API calls
- Updated after each successful submission
- Cleared on page refresh

---

## API Integration

The backend manages the subscription collection and exposes it via REST endpoints (see `contracts/api.md`):

- `POST /subscriptions` – Accept a new subscription URL and return the created subscription
- `GET /subscriptions` – Return the full list of subscriptions

Frontend calls these endpoints to:
1. Submit a URL (POST)
2. Refresh the displayed list (GET)

---

## Acceptance Criteria Mapping

| Feature Requirement | Implemented By |
|-------------------|-----------------|
| FR-001: User can enter and submit a feed URL | Frontend input field + POST /subscriptions |
| FR-002: Display all subscriptions added in session | GET /subscriptions + Vue.js list render |
| FR-003: Update list after each successful submission | Frontend GET after successful POST |
| FR-004: Accept any non-empty value without validation | Backend accepts non-empty strings; no feed check |
| FR-007: Empty submission does NOT create subscription | Backend validation rejects empty/whitespace |
| FR-008: Repeated submissions as separate entries | Backend stores each submission independently |
| FR-009: Display URL text as data, not markup | Vue.js template escaping; no v-html |

---

## Future Extensions (Post-MVP)

When extended-MVP feed fetching is introduced, the Subscription entity will gain:
- `status` field (pending/fetching/success/failed)
- `last_fetched_at` timestamp
- `feed_items` collection (or reference to Items collection)
- Error state and retry logic

The current MVP design does not require these fields; they can be added without breaking existing API or storage.

---

## Implementation Notes

1. **Subscription ID**: Can be a simple auto-incrementing integer (simplest for MVP) or UUID. Frontend may display as list index (1, 2, 3...) instead of raw ID.

2. **Thread Safety**: Go's standard library makes thread-safe access straightforward with `sync.Mutex`. Frontend handles single-user scenario; no concurrency at presentation layer.

3. **JSON Serialization**: Go's `encoding/json` package handles marshaling automatically. Example:
   ```json
   {
     "id": "1",
     "url": "https://example.com/feed.xml",
     "added_at": "2026-12-08T15:39:39Z"
   }
   ```

4. **URL Field**: Stored as plain string. No URL parsing or normalization in MVP; displayed to user as-is.

5. **Error Handling**: Backend returns appropriate HTTP status codes (400 for empty submission, 201 for success) with brief error messages in response body.
