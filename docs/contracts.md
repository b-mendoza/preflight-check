# Preflight Check contracts

This document defines the shared contracts for ACT-913.

## Hook event

L4 sends one JSON object per event to `POST /hooks`. The server returns HTTP `204` with no body after it stores the event. It returns `400` for invalid input and `503` if it cannot store the event. Ingest records the event. It does not give permission to run SQL.

| Field         | Type           | Presence                                                        | Meaning                                                                                 |
| ------------- | -------------- | --------------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| `session_id`  | Text           | Required                                                        | Opaque Claude Code session ID. Use the same value in the hook, judge, and MCP requests. |
| `event_type`  | Text enum      | Required                                                        | `user_prompt_submitted`, `pre_tool_use`, or `post_tool_use`.                            |
| `intent_text` | Text           | Required for `user_prompt_submitted`; otherwise omit            | Prompt text the user submitted.                                                         |
| `tool_name`   | Text           | Required for `pre_tool_use` and `post_tool_use`; otherwise omit | Tool name as reported by Claude Code.                                                   |
| `sql_text`    | Text           | Required for SQL tool calls in both tool events; otherwise omit | Original SQL text from the tool input.                                                  |
| `timestamp`   | Timestamp text | Required                                                        | Time of the event in RFC 3339 UTC with a `Z` suffix.                                    |

Omit optional JSON fields when they do not apply. Do not send JSON null for them. Send the prompt event before a tool call that uses that intent. Use one active prompt per session for the demo. Do not treat a hook event as proof that a change committed.

## Judge

L2 owns `POST /judge`. Send one JSON object with the same input fields as the [MCP SQL tool](#mcp-sql-tool). The server uses the most recent stored prompt for `session_id` in timestamp order. If two prompts have the same timestamp, the event with the greater `event_id` in ascending text order wins. If there is no prompt, the judge denies the request.

The judge uses the dry-run result and the prompt intent to get an OpenAI verdict. The server always rolls back the preview transaction. It records `judge_verdict` and returns HTTP `200` with the response below for either decision. It returns `400` for invalid input and `503` if it cannot record the verdict. If the dry run or the model fails, the decision is `deny`.

| Field                | Type                        | Presence | Meaning                                                                                                                |
| -------------------- | --------------------------- | -------- | ---------------------------------------------------------------------------------------------------------------------- |
| `decision`           | Text enum                   | Required | `allow` or `deny`. An `allow` is not a commit or permission for a later request.                                       |
| `reason`             | Text                        | Required | Plain words that explain the decision.                                                                                 |
| `affected_row_count` | Nonnegative integer or null | Required | Total number of rows affected by the dry run. Null means unknown. Zero means no rows.                                  |
| `sample_rows`        | Array of JSON objects       | Required | Up to five affected rows or objects with only their primary-key columns. Use an empty array if no sample is available. |
| `suggestion`         | Text                        | Required | Next action for the agent in plain words. For example, take a snapshot first.                                          |

Use column names as keys in each row object. Use primary-key objects when full rows are not safe to show. Show only synthetic demo data in samples. Use the same five-row cap for samples in storage and on the live page.

## Session events

L5 provides `public.session_events` and publishes its inserts to Supabase Realtime. The Go server inserts one row per accepted hook event, recorded preview verdict, or recorded MCP result. Rows are append-only. L6 loads and subscribes to inserts for the selected `session_id`. It uses `event_id` to remove duplicates and sorts by ascending `timestamp`, then by ascending `event_id` text. The page role can read demo events but cannot write them.

| Column               | Type                     | Presence | Meaning                                                                                              |
| -------------------- | ------------------------ | -------- | ---------------------------------------------------------------------------------------------------- |
| `event_id`           | UUID                     | Required | Database-generated ID for one event row.                                                             |
| `session_id`         | Text                     | Required | Claude Code session ID used to group events.                                                         |
| `event_type`         | Text enum                | Required | `user_prompt_submitted`, `pre_tool_use`, `post_tool_use`, `judge_verdict`, or `mcp_result`.          |
| `timestamp`          | Timestamp with time zone | Required | Time of the hook event or server result. Display it in RFC 3339 UTC with a `Z` suffix.               |
| `intent_text`        | Text                     | Optional | Prompt text on prompt events, or the intent the judge used on result events.                         |
| `sql_text`           | Text                     | Optional | Original SQL text on SQL tool events and result events.                                              |
| `verdict`            | Text enum                | Optional | `allow` or `deny` on result events.                                                                  |
| `reason`             | Text                     | Optional | Plain words that explain the verdict on result events.                                               |
| `affected_row_count` | Nonnegative integer      | Optional | Total dry-run count for a preview or denial. On a commit, use the actual count.                      |
| `sample_rows`        | JSON array of objects    | Optional | Up to five rows or primary-key objects, as defined in [Judge](#judge). On a commit, use actual rows. |
| `committed`          | Boolean                  | Optional | `true` for a confirmed commit and `false` for a confirmed denial. Null before an MCP result.         |

Store null in optional columns that do not apply. Require `intent_text` on prompt rows. Require `sql_text` on rows for SQL tool calls and on both result event types. Require `verdict`, `reason`, and `sample_rows` on both result event types. Store a null count when the count is unknown. Use an empty array when a result has no sample. For `mcp_result`, use `allow` with `true` only after a commit. Use `deny` with `false` when the server confirms that it did not commit. L5 owns snapshot storage. The page reads session events, not snapshots.

## MCP SQL tool

L3 owns `POST /mcp`. Use stateless MCP Streamable HTTP with JSON responses and no event stream. Advertise one tool, `execute_sql`, through `tools/list`. Use `tools/call` to run it. Return the result object below in `structuredContent` and as JSON text in the tool's text content. A denial is a tool result, not a protocol error. Accept MCP notifications with HTTP `202` and no body. Return `405` for `GET /mcp`.

| Input field  | Type | Presence | Meaning                                                  |
| ------------ | ---- | -------- | -------------------------------------------------------- |
| `session_id` | Text | Required | Claude Code session ID, not an MCP transport session ID. |
| `sql_text`   | Text | Required | Original SQL text the agent wrote.                       |

| Output field | Type                  | Presence | Meaning                                                                         |
| ------------ | --------------------- | -------- | ------------------------------------------------------------------------------- |
| `status`     | Text enum             | Required | `committed` or `denied`.                                                        |
| `rows`       | Array of JSON objects | Required | Actual affected rows or their primary-key objects on a commit. Empty on denial. |
| `reason`     | Text                  | Required | Plain words that explain why the server committed or denied the change.         |

Use the judge in-process for each write. L2 supplies an evaluator that accepts the tool input below the transport layer. It returns the judge response, the full assessed row set for an `allow`, or an error if it cannot supply a result. L1 passes that evaluator to L3. Resolve the intent as in [Judge](#judge). Do not accept a caller's verdict or reuse a preview verdict. Use the limited database role for the dry run and the write. Permit only one supported statement that changes rows in approved demo tables. Reject statements with effects that rollback cannot undo.

Commit only after a fresh `allow` for the same SQL and affected row set. Keep the full row set available for this check. Do not compare only the sample. Roll back if the actual change differs from what the judge assessed, or if the server cannot confirm a match. Record a denial before returning `denied`. Store a commit event in the same transaction as the write. Return `committed` only after the database confirms the commit. If the outcome is unknown, return an MCP tool error. Do not retry the write automatically or report it as denied.

## Environment variables

| Name                        | Type                    | Presence                                        | Meaning                                                                        |
| --------------------------- | ----------------------- | ----------------------------------------------- | ------------------------------------------------------------------------------ |
| `LIMITED_DATABASE_URL`      | Database connection URL | Required on the Go server                       | Connects as the limited database role. Keep it private.                        |
| `VITE_SUPABASE_URL`         | HTTPS URL               | Required at page build                          | Identifies the Supabase project for the page.                                  |
| `VITE_SUPABASE_ANON_KEY`    | Text                    | Required at page build                          | Gives the page anonymous read access to demo events only.                      |
| `OPENAI_API_KEY`            | Secret text             | Required on the Go server                       | Authenticates the judge to OpenAI. Keep it private.                            |
| `GO_SERVER_PUBLIC_BASE_URL` | HTTPS origin            | Required for the deployed demo clients          | Base URL for the hook and MCP clients. Append the path from [Router](#router). |
| `PREFLIGHT_API_TOKEN`       | Secret text             | Required on the Go server and both demo clients | Shared bearer token for all Go routes. See [Router](#router). Keep it private. |

Expose only the two page build values to the browser. Use only synthetic prompts, SQL, and row data in the demo. Never include credentials in an event or result.

## Router

L1 creates one shared Go HTTP router. Use the standard library `ServeMux`. Each Go endpoint package exposes one exported function named `RegisterRoutes`. It takes the shared router and the dependencies for that package. L1 constructs those dependencies and calls each registration function once at startup. Each package registers only its own method and path. No package starts its own HTTP listener.

| Owner | Method | Path     | Purpose                                           |
| ----- | ------ | -------- | ------------------------------------------------- |
| L1    | `POST` | `/hooks` | Store a hook event for L4.                        |
| L2    | `POST` | `/judge` | Preview a change and return a verdict.            |
| L3    | `POST` | `/mcp`   | Serve MCP and enforce the verdict before a write. |

L1 exposes these routes over HTTPS.

All three routes require one shared bearer token. Each request sends the header `Authorization: Bearer <token>`, where the token is the value of `PREFLIGHT_API_TOKEN` from [Environment variables](#environment-variables). L1 checks the token in one shared check before any route handler runs. The check compares the token in constant time. A missing or wrong token gets HTTP `401` with no body, and the server stores nothing. L4 sets the header in the hook config. The MCP client config sets the same header for `/mcp`. Rotate the token after the event, so the old value stops working. A session ID groups events. It does not authenticate a client. L6 reads from Supabase and does not use the Go router.
