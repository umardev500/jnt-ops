# REST Client requests

These requests use the VS Code REST Client extension. Start the API with `go run ./cmd/api` and make sure the configured PostgreSQL database is available. Open `hello.http`, then select **Send Request** above either request.

The hello request checks that `GET /api/hello` returns HTTP 200 and the expected JSON greeting.
