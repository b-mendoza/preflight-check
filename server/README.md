# Go server

## Run locally

You can start the server without `PREFLIGHT_API_TOKEN`.
From the repository root, run `go -C server run ./cmd/server`.
Send `GET /health` with `curl -si localhost:3000/health`.
The server returns HTTP 200 and `ok`. The route does not use the database.

Run the tests with `go -C server test -race ./...`.

## Vercel settings

Keep Root Directory at the repository root. The root `vercel.json` defines
the `backend` service with root `server/`. It sends `/health`, `/hooks`,
`/judge`, and `/mcp` to that service. Add each new server route there.
The service uses the `container` runtime. Vercel builds `server/Dockerfile`.
Build the image locally with `docker build -t preflight-server server`.
Keep the default build command.

- `PORT`: Use the port that Vercel sets. The local default is `3000`.
- `PREFLIGHT_API_TOKEN`: Set the shared bearer token to enable protected routes.
  Keep it private.
- `LIMITED_DATABASE_URL`: Leave this unset if you do not need database access.
  For database access, use the URL for the limited database role on the
  Supabase session pooler (port `5432`).

Use the session pooler for IPv4 egress from Vercel. The Supabase direct
endpoint requires IPv6. Do not use the transaction pooler (port `6543`).

## Route registration

Give each feature a `RegisterRoutes(mux *http.ServeMux, ...)` function. Pass its
dependencies as parameters. Call each function with the protected mux from
`router.New` before the server starts. Serve only the handler from `router.New`.
Use method patterns such as `POST /judge`.

If `PREFLIGHT_API_TOKEN` is not set, the server logs one warning at startup.
All requests except `GET /health` return HTTP 503.

To use a protected route, send `Authorization: Bearer <token>`.
Use the value of `PREFLIGHT_API_TOKEN` as the token. The handler checks the token
before it sends the request to the protected mux.
