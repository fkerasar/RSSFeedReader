# RSS Feed Reader - MVP

A minimal RSS feed reader demonstrating subscription management. Users can add feed URLs and view them in a list during the current application session.

## Overview

- **Backend**: Go 1.21+ REST API with in-memory storage
- **Frontend**: Vue.js 3+ SPA for subscription input and display
- **MVP Scope**: Add and list subscriptions only (no feed fetching, parsing, or persistence)
- **Platform**: Windows, macOS, Linux

## Quick Start

### Prerequisites

- Go 1.21+
- Node.js 18+ (for frontend)
- npm (included with Node.js)

### Run Backend

```bash
cd backend
go build -o rss-reader
./rss-reader
# Server starts on :8080
```

### Run Frontend

```bash
cd frontend
npm install
npm run dev
# App opens on http://localhost:3000
```

### Verify Setup

Open `http://localhost:3000` in your browser:
1. Enter a feed URL (any non-empty text)
2. Click "Add Subscription"
3. URL appears in the list below
4. Add more URLs to build your subscription list
5. Session-only storage: list clears when you close the app

## Project Structure

```
backend/
├── main.go              # API server and handlers
├── main_test.go         # Unit tests
├── tests/
│   └── integration_test.sh  # Integration test suite
├── handlers/            # Handler functions (future expansion)
├── models/              # Data models (future expansion)
└── go.mod

frontend/
├── src/
│   ├── App.vue          # Main app component
│   ├── main.js          # Vue app entry point
│   ├── components/
│   │   ├── SubscriptionForm.vue    # Input form component
│   │   └── SubscriptionList.vue    # Subscription display
│   └── services/
│       └── api.js       # HTTP client
├── tests/               # Component tests
├── index.html           # HTML template
├── package.json         # Dependencies
└── vite.config.js       # Build config
```

## API Endpoints

### POST /subscriptions

Add a new subscription.

**Request**:
```json
{
  "url": "https://example.com/feed.xml"
}
```

**Response** (HTTP 201):
```json
{
  "id": "1",
  "url": "https://example.com/feed.xml",
  "added_at": "2026-12-09T20:30:00Z"
}
```

**Errors**:
- HTTP 400: Empty URL or malformed JSON
- HTTP 500: Server error

### GET /subscriptions

Retrieve all subscriptions.

**Response** (HTTP 200):
```json
{
  "subscriptions": [
    {
      "id": "1",
      "url": "https://example.com/feed.xml",
      "added_at": "2026-12-09T20:30:00Z"
    }
  ]
}
```

## Testing

### Backend Unit Tests

```bash
cd backend
go test -v
# Output: 9 unit tests covering all API scenarios
```

### Integration Tests

Requires backend running on :8080.

```bash
cd backend
./tests/integration_test.sh
# Tests all 7 MVP acceptance scenarios
```

### Frontend Component Tests

Requires Vitest to be installed.

```bash
cd frontend
npm test
# Component tests for SubscriptionForm and SubscriptionList
```

## MVP Acceptance Scenarios

1. ✅ Empty list on startup
2. ✅ Add one subscription
3. ✅ Add multiple subscriptions
4. ✅ Duplicate URLs stored separately
5. ✅ Empty submission rejected
6. ✅ Markup-like text rendered safely (XSS protection)
7. ✅ Session-only storage (subscriptions lost on restart)

## Configuration

### Environment Variables

```bash
# Frontend
export VITE_API_URL=http://localhost:8080

# Backend
export RSS_READER_PORT=8080
export RSS_READER_CORS_ORIGIN=http://localhost:3000
```

Default values work for local development without env vars.

## Browser Support

- Chrome/Edge 90+
- Firefox 88+
- Safari 14+

## Architecture Notes

- **Backend** owns subscription state and enforces validation
- **Frontend** owns UI state and handles user interactions
- **Communication** via REST API (JSON over HTTP)
- **Concurrency** protected by sync.Mutex on backend
- **Security** CORS configured for localhost:3000 only; Vue.js escapes all URL text to prevent XSS

## Future Enhancements

Post-MVP features (outside current scope):
- Persistence to SQLite or PostgreSQL
- Feed fetching and parsing
- Display of feed items
- Subscription removal/updating
- Feed refresh scheduling
- Multiple users / authentication

## Development

### Code Style

- **Go**: `go fmt` for formatting
- **Vue.js**: Prettier for formatting
- **Tests**: Write tests first (TDD), verify they fail before implementing

### Git Workflow

```bash
git checkout 001-manage-feed-subscriptions
# Make changes
git add .
git commit -m "Task TXX: Description"
git push
```

## Troubleshooting

| Problem | Solution |
|---------|----------|
| "Port 8080 in use" | Change backend port or stop other app on :8080 |
| "CORS error" in browser | Verify backend CORS_ORIGIN matches frontend origin (http://localhost:3000) |
| "Cannot GET /" | Backend is running, but frontend isn't. Run `npm run dev` in frontend/ |
| "API call fails" | Verify backend is running: `curl http://localhost:8080/subscriptions` |
| "npm install fails" | Try `npm ci` or `npm cache clean --force` |

## References

- Design: [specs/001-manage-feed-subscriptions/](specs/001-manage-feed-subscriptions/)
  - [spec.md](specs/001-manage-feed-subscriptions/spec.md) - User stories and requirements
  - [plan.md](specs/001-manage-feed-subscriptions/plan.md) - Implementation plan
  - [data-model.md](specs/001-manage-feed-subscriptions/data-model.md) - Subscription entity
  - [contracts/api.md](specs/001-manage-feed-subscriptions/contracts/api.md) - API specification
  - [quickstart.md](specs/001-manage-feed-subscriptions/quickstart.md) - Validation guide
  - [tasks.md](specs/001-manage-feed-subscriptions/tasks.md) - Implementation tasks

## License

Internal project - Spec Driven Development example

## Support

For issues or questions about the MVP:
1. Check [quickstart.md](specs/001-manage-feed-subscriptions/quickstart.md) for validation steps
2. Review [contracts/api.md](specs/001-manage-feed-subscriptions/contracts/api.md) for API details
3. Run integration tests to verify backend: `backend/tests/integration_test.sh`
4. Check browser console for frontend errors
