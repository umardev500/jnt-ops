---
name: jnt-cursor-pagination
description: Use when implementing, reviewing, or documenting paginated collection endpoints in any JNT Ops module.
---

# JNT Ops cursor pagination

## Required contract

- Every growing collection endpoint uses `internal/platform/pagination` and the same JSON response:

  ```json
  {
    "items": [],
    "meta": {
      "per_page": 20,
      "next_cursor": "...",
      "prev_cursor": "...",
      "has_more": false
    }
  }
  ```

- Do not add offset/page-number pagination or a module-specific envelope.
- Use `pagination.Parse(limit, cursor)`, `pagination.ParseSearch(q)`, and `pagination.BuildCursor`.

## Query implementation

- Use stable keyset ordering, normally descending entity ID. Fetch `limit + 1` records to detect an additional page.
- Apply `BeforeID` for forward/next navigation and `AfterID` plus reverse ordering for previous navigation as defined by shared `pagination.Params`.
- Reverse the previous-page query results back to the normal API order before returning them.
- Apply search and all filters before cursor bounds so each page belongs to the same filtered result set.
- Keep count and cursor work bounded; do not load all rows to paginate in application memory.
- Keep cursor IDs opaque to clients. The client returns `meta.next_cursor` or `meta.prev_cursor` as the `cursor` query value.
- Use deterministic ordering if sorting by fields beyond ID, including a unique tie-breaker in the cursor/query design.

## REST Client examples

- Follow the complete unfiltered and filtered REST Client flow requirements in the [REST Client skill](../jnt-rest-client/SKILL.md).
- Keep the API's cursor behavior aligned with those examples: filters stay constant across a flow, and clients pass returned cursors through unchanged.

## Consistency

- Refactor existing endpoints using legacy pagination builders to `BuildCursor` when changing or touching their pagination contract.
- Update the endpoint's REST Client file and README whenever pagination parameters or response metadata change.
