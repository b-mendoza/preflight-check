-- A local reset can keep cluster-level roles.
do $$
begin
  if not exists (select 1 from pg_roles where rolname = 'agent_limited') then
    create role agent_limited;
  end if;
end;
$$;

alter role agent_limited login connection limit 5;
alter role agent_limited set statement_timeout = '5s';
alter role agent_limited set search_path = pg_catalog, public, snapshots;

create schema snapshots;
grant usage, create on schema snapshots to agent_limited;
grant usage on schema public to agent_limited;

create table public.customers (
  id bigint generated always as identity primary key,
  email text not null,
  plan text not null,
  status text not null,
  is_active boolean not null,
  deleted_at timestamptz
);

create table public.payments (
  id bigint generated always as identity primary key,
  customer_id bigint not null references public.customers (id),
  amount_cents integer not null check (amount_cents > 0)
);

alter table public.customers enable row level security;
alter table public.payments enable row level security;

grant select, insert, update, delete on public.customers, public.payments to agent_limited;

create policy agent_customers on public.customers
  for all to agent_limited using (true) with check (true);
create policy agent_payments on public.payments
  for all to agent_limited using (true) with check (true);

create table public.session_events (
  event_id uuid primary key default gen_random_uuid(),
  session_id text not null,
  event_type text not null check (event_type in (
    'user_prompt_submitted', 'pre_tool_use', 'post_tool_use', 'judge_verdict', 'mcp_result'
  )),
  "timestamp" timestamptz not null default now(),
  intent_text text,
  sql_text text,
  verdict text check (verdict in ('allow', 'deny')),
  reason text,
  affected_row_count bigint check (affected_row_count >= 0),
  sample_rows jsonb,
  committed boolean
);

alter table public.session_events enable row level security;

grant select on public.session_events to anon;
grant select, insert on public.session_events to agent_limited;

create policy read_session_events on public.session_events
  for select to anon, agent_limited using (true);
create policy agent_insert_session_events on public.session_events
  for insert to agent_limited with check (true);

alter publication supabase_realtime add table public.session_events;
