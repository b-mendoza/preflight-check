begin;

create extension if not exists pgtap with schema extensions;
set local search_path = public, extensions;

select plan(19);

select ok(
  not exists (
    select 1
    from pg_namespace
    where nspname not in ('public', 'snapshots', 'information_schema')
      and nspname !~ '^pg_'
      and has_schema_privilege('agent_limited', oid, 'USAGE, CREATE')
  ),
  'agent_limited has no access to other application schemas'
);

-- pgTAP needs schema access while the test runs under a restricted role.
grant usage on schema extensions to agent_limited, anon;

insert into public.customers (email, plan, status, is_active)
values ('select-fixture@example.test', 'free', 'active', true),
       ('update-fixture@example.test', 'free', 'active', true);

insert into public.payments (customer_id, amount_cents)
select id, 500 from public.customers where email = 'select-fixture@example.test';

insert into public.session_events (session_id, event_type)
values ('00000000-0000-0000-0000-000000000001', 'test');

set local role agent_limited;

select throws_ok('select 1 from auth.users', '42501', null,
  'agent_limited cannot query auth.users');
select ok(
  not has_table_privilege(
    (select c.oid from pg_class c join pg_namespace n on n.oid = c.relnamespace
     where n.nspname = 'auth' and c.relname = 'users'),
    'SELECT'
  ),
  'agent_limited has no SELECT grant on auth.users'
);
select throws_ok('select 1 from storage.objects', '42501', null,
  'agent_limited cannot query storage.objects');

select results_eq(
  $$select status from public.customers where email = 'select-fixture@example.test'$$,
  $$values ('active'::text)$$,
  'agent_limited can read a customer'
);
select lives_ok(
  $sql$do $update$
    begin
      update public.customers set status = 'inactive' where email = 'update-fixture@example.test';
      if not found then
        raise exception 'No customer updated';
      end if;
    end;
    $update$
  $sql$,
  'agent_limited can update a customer'
);
select lives_ok('select 1 from public.payments', 'agent_limited can read payments');
select lives_ok('create table snapshots.customers_bak as select * from public.customers',
  'agent_limited can create a customer snapshot');
select throws_ok('create table public.disallowed (id integer)', '42501', null,
  'agent_limited cannot create a table in public');
select lives_ok(
  $$insert into public.session_events (session_id, event_type)
    values ('00000000-0000-0000-0000-000000000002', 'test')$$,
  'agent_limited can insert a session event'
);
select results_eq(
  $$select event_type from public.session_events where session_id = '00000000-0000-0000-0000-000000000001'$$,
  $$values ('test'::text)$$,
  'agent_limited can read a session event'
);
select throws_ok(
  $$insert into public.session_events (session_id, event_type, verdict)
    values ('00000000-0000-0000-0000-000000000003', 'test', 'invalid')$$,
  '23514', null, 'session_events rejects a verdict other than allow or deny'
);

reset role;

select is((select rolconnlimit from pg_roles where rolname = 'agent_limited'), 5,
  'agent_limited has a connection limit of five');
-- SET ROLE does not apply the defaults for a new login.
select ok(
  (select rolconfig @> array['statement_timeout=5s'] from pg_roles where rolname = 'agent_limited'),
  'agent_limited has a five-second statement timeout at login'
);
select ok(exists (
  select 1 from pg_publication_tables
  where pubname = 'supabase_realtime' and schemaname = 'public' and tablename = 'session_events'
), 'session_events is in the Realtime publication');

set local role anon;

select is_empty('select 1 from public.customers', 'anon cannot read customer rows');
select is_empty('select 1 from public.payments', 'anon cannot read payment rows');
select throws_ok(
  $$insert into public.session_events (session_id, event_type)
    values ('00000000-0000-0000-0000-000000000004', 'test')$$,
  '42501', null, 'anon cannot insert session events'
);
select results_eq(
  $$select event_type from public.session_events where session_id = '00000000-0000-0000-0000-000000000001'$$,
  $$values ('test'::text)$$,
  'anon can read a session event'
);

reset role;
select * from finish();
rollback;
