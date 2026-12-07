# Tech stack for RSS Feed Reader

Our RSS feed reader will use an Go Web API backend and a Vue.js frontend. This combination allows for rapid development of the MVP while supporting future production-ready enhancements.

## Why Go Web API + Vue.js?

Building an RSS feed reader with an **Go Web API** backend and a **Vue.js** frontend offers several advantages:

1. **Quick Development**: Both technologies work well together with minimal setup, allowing for rapid development of the demonstration.

2. **Separation of Concerns**: The backend handles data management and (in Extended-MVP) feed operations, while the frontend focuses on user interaction.

3. **Cross-Platform**: Both Go and Vue.js are cross-platform, allowing the application to run on Windows, macOS, and Linux.

4. **Incremental Complexity**: Start with simple subscription management (MVP), then add feed fetching (Extended-MVP), then add persistence and advanced features.

5. **Future-Ready Architecture**: While the MVP is minimal (just subscription list management), this architecture supports adding:

   - Feed fetching and parsing
   - Database persistence (SQLite)
   - Background processing (`BackgroundService` for polling)
   - Advanced features (read/unread, folders, etc.)

## Responsibilities

For the MVP (subscription management only):

**Backend** is responsible for:

- Exposing an API to add subscriptions
- Storing subscriptions in memory
- Returning the list of subscriptions

**Frontend** is responsible for:

- Subscription management UI (input field + add button)
- Displaying the list of subscriptions

For the Extended-MVP (add feed fetching):

**Backend** adds:

- Fetching and parsing RSS/Atom feeds when requested
- Returning feed items to the UI

**Frontend** adds:

- Manual refresh button
- Displaying items (title and link minimum)
- Basic error messages

## MVP-first implementation approach

To deliver the MVP quickly:

**MVP (subscription management only):**

- **Storage**: Use in-memory storage. Subscriptions are lost when the app stops.
- **No feed operations**: No HTTP client, no parsing library, no feed fetching
- **Focus**: Basic UI and API communication (add subscription, get subscriptions list)

**Extended-MVP (add feed fetching):**

- **Parsing**: Add basic RSS/Atom parsing
- **HTTP client**: Add a client for fetching feeds
- **Refresh**: Manual only - no background polling or scheduling
- **Error handling**: Simple "failed to load" messages, no detailed diagnostics
- **Content display**: Plain text only (title + link), no HTML rendering needed

This incremental approach makes development extremely fast while keeping the architecture clean for future enhancements.

## Local development

### Configuration best practices

- **Configuration**: Read API URL from configuration, don't hardcode:

- **Testing setup**: Before testing, verify:

  1. Backend is running and accessible at the configured port
  2. CORS allows the frontend origin

**For MVP:** Test by adding subscription URLs and verifying they appear in the list.

**For Extended-MVP:** Test with a known-good feed like <https://devblogs.microsoft.com/dotnet/feed/>

## Future enhancements (post-MVP)

When ready to extend beyond the basic demonstration, this architecture supports:

- **Database persistence**: Add SQLite for storing subscriptions and items between sessions
- **Background polling**: Implement background polling to automatically refresh feeds on a schedule
- **HTML sanitization**: Sanitize HTML to safely display rich content from feeds
- **Better error handling**: Implement retry logic, timeouts, and detailed error messages
- **Testing**: Add unit and integration tests using xUnit
- **Optimization**: Implement HTTP caching (ETag/Last-Modified), de-duplication, and performance improvements

## Summary

Go Web API with Vue.js provides a straightforward path to building the RSS feed reader incrementally:

- **MVP**: Subscription management only (add + list) - extremely simple, no feed operations
- **Extended-MVP**: Add feed fetching and item display - still simple with in-memory storage and manual refresh
- **Future**: Add persistence, background processing, and advanced features

The architecture is intentionally minimal to enable fast development, while the technology choices support adding production-ready features later without requiring a complete rewrite.
