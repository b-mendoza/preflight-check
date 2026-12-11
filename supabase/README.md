# Demo database

Use a new Supabase project for this demo. Do not use a production project.

## Set up the project

1. Create the project in the Supabase dashboard. Copy its project reference.
2. From the repository root, run `supabase login` and `supabase link --project-ref <project-ref>`.
3. Run `supabase db push --remote --include-seed` once to apply the migration and load the seed.
4. Connect to the project as the database administrator with `psql`. Run `\password agent_limited` and enter a new password at the prompts.
5. Give the judge a database URL for `agent_limited`, not the administrator. Use a direct or session-mode connection. Get the database URL environment variable name from `docs/contracts.md` (ACT-913).

Never share the `service_role` key, the OpenAI key, or the Supabase token. Do not put passwords in the repository. The anon key can read all session events. Put only demo data in those events. The role timeout is a login default. The judge must enforce its own query time limit.

## Reset the demo data

Stop the judge before each reset. Connect as the database administrator with `psql` from the repository root. Run:

```sql
\set ON_ERROR_STOP on
begin;
truncate table public.payments, public.customers, public.session_events restart identity;
\i supabase/seed.sql
commit;
```

Drop any unwanted tables in `snapshots` by hand. Keep the `snapshots` schema.

After the event, disconnect the judge and run `\password agent_limited` again. End any old sessions that still use `agent_limited`.
