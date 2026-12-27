---
name: jnt-rest-client
description: Use when creating or maintaining VS Code REST Client files for JNT Ops API endpoints.
---

# JNT Ops REST Client conventions

## Files and layout

- Store request files under `tests/rest-client/<module>.http`.
- Give a distinct workflow its own file when it makes the module file easier to scan, as with `scanner-history.http`.
- Keep each file ordered: shared variables, authentication, reads, create/update workflows, then destructive lifecycle examples.
- Separate sections with the project comment rule:

  ```http
  # ------------------------------------------------------------------------
  # SECTION NAME
  # ------------------------------------------------------------------------
  ```

- Put a blank line between requests and between a request header and its JSON body. Keep each request's `###` marker so VS Code REST Client recognizes it.

## Authentication and variables

- Include a login request when protected endpoints are demonstrated. Capture its access token with a named request and `{{login.response.body.$.access_token}}`.
- Add `Authorization: Bearer {{accessToken}}` to every protected request; leave public login requests unauthenticated.
- Capture IDs and one-time values from named responses. Use those variables for follow-up requests rather than hard-coding created IDs.
- Keep stable seeded IDs only when the example explicitly identifies them as seed data.
- Use fixed example usernames/emails when that is the project convention; explain that an existing account may need cleanup before replaying a create example.

## Lists and cursor pagination

- For each paginated collection that supports filters, provide two complete flows:
  - Unfiltered: first page, next page using the first response's `meta.next_cursor`, and previous page using the next response's `meta.prev_cursor`.
  - Filtered: first page, next page, and previous page using one representative search/filter set.
- Keep all search and filter parameters unchanged across pages in a flow. Only the `cursor` value changes.
- Use named requests and capture cursors from response JSON. Treat cursors as opaque; never assemble or decode them in REST Client files.
- Label each request clearly as unfiltered or filtered and keep requests runnable in order.
- When the endpoint has no meaningful filters, provide the unfiltered three-request flow and say a filtered flow does not apply.
- Follow the [cursor pagination skill](../jnt-cursor-pagination/SKILL.md) for API query and response contract details.

## Request examples

- Match JSON field names, required fields, validation rules, permissions, status codes, and endpoint behavior to the implementation.
- Add examples for create, get-by-ID, full update, partial update, and supported lifecycle operations.
- Show a successful workflow in executable order. For example, create before capturing/using its ID; soft delete before restore; log in as a newly created account before changing its password.
- For role changes, distinguish complete replacement from incremental `add_role_ids` and `remove_role_ids` requests.
- Keep requests as plain HTTP calls. Do not use REST Client script blocks or embedded assertions.
- Avoid examples that silently depend on hard-coded IDs created by a previous request.

## Documentation

- Update `tests/rest-client/README.md` when adding a file, endpoint, permission, query parameter, or lifecycle flow.
- Describe development credentials and configuration defaults accurately; never put production secrets in request files.
