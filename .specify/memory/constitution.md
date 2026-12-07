<!--
Sync Impact Report
Version change: uninitialized -> 1.0.0 (initial constitution)
Modified principles: None; initial principles established.
Added sections: Security & Technical Constraints; Delivery & Quality Gates.
Removed sections: None.
Follow-up TODOs: Confirm the original ratification date.
-->
# RSS Feed Reader Constitution

## Core Principles

### I. MVP Scope and Incremental Delivery
Every change MUST fit the currently approved delivery phase. The MVP is limited to
adding feed subscription URLs and displaying the in-memory subscription list; it
MUST NOT fetch or parse feeds, persist data, or remove subscriptions. Extended-MVP
feed fetching and item display MUST be introduced only as an explicitly scoped
phase change. This keeps the proof of concept small and its completion criteria
verifiable.

### II. Security and Safe Data Handling
User-provided URLs and feed content MUST be treated as untrusted data. The UI
MUST render them as text or safely encoded links, never as executable markup.
When network fetching is added, the backend MUST restrict requests to HTTP or
HTTPS, enforce time and response-size limits, and validate resolved destination
addresses at connection time and after every redirect, blocking loopback,
private, and link-local addresses. XML parsing MUST disable external entity
resolution. These controls protect users and the local machine from hostile
feed URLs and content without adding network validation to the in-memory MVP.

### III. Maintainable, Minimal Architecture
The Go Web API MUST own subscription state and API behavior; the Vue.js frontend
MUST own presentation and user interaction. New behavior MUST use clear,
testable boundaries and the project's existing conventions. Contributors MUST
avoid dependencies and abstractions that do not solve a demonstrated current
need, and MUST keep configuration such as the API URL out of hardcoded source
values. This preserves a simple MVP while allowing documented future growth.

### IV. Verified Behavior and Code Quality
Every change MUST be checked with the narrowest relevant automated tests and
static checks available in the project. Tests MUST cover changed behavior at
the appropriate boundary; API/frontend integration changes MUST verify the
contract between them. The MVP's core acceptance behavior is that adding a URL
updates the displayed subscription list. Changes MUST not be considered complete
if applicable checks fail or their failure is unexplained.

### V. Clear, Cross-Platform User Experience
The MVP MUST provide a simple, functional way to enter a subscription URL and
see the updated list without requiring feed operations. Implementation and
configuration MUST remain usable on Windows, macOS, and Linux. User-facing
failures introduced by a change MUST be communicated clearly rather than
silently ignored.

## Security & Technical Constraints

The application uses a Go Web API backend and Vue.js frontend. Backend/frontend
communication MUST use the configured API URL, and backend CORS MUST allow only
the configured frontend origin(s); wildcard origins MUST NOT be used. MVP
subscriptions MAY be stored in memory and URLs MAY be accepted without feed
validation because the MVP does not request them.
Network access, feed parsing, persistence, and rendered feed content are outside
the MVP and MUST follow Principle II when introduced.

## Delivery & Quality Gates

Before declaring a change complete, contributors MUST run the relevant tests
and checks and confirm that the backend starts, the frontend loads, and the
configured frontend can reach the backend for changes that affect local
development or API integration. Feature acceptance MUST be measured against
the requirements for its declared phase; future-phase features MUST NOT be
treated as MVP requirements. Reviews MUST check scope, safe handling of
untrusted input, maintainability, and test evidence.

## Governance

This constitution governs project decisions and MUST be followed by feature
specifications, plans, implementation, and reviews. Amendments MUST be made in
this file and reviewed for their effect on existing principles and delivery
scope. Versioning follows semantic versioning: MAJOR for incompatible changes
or removals to governance, MINOR for new principles or materially expanded
requirements, and PATCH for clarifications and non-semantic wording changes.
Contributors and reviewers MUST check proposed work against this constitution
and identify any conflict before implementation; an exception MUST be explicit
and documented with the relevant change.

**Version**: 1.0.0 | **Ratified**: TODO(RATIFICATION_DATE): confirm original adoption date | **Last Amended**: 2026-12-06
