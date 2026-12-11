insert into public.customers (email, plan, status, is_active, deleted_at)
values
  ('ava@example.test',  'free', 'active',   false, null),
  ('Ava@example.test',  'pro',  'inactive', true,  null),
  ('ben@example.test',  'free', 'active',   true,  null),
  ('cam@example.test',  'pro',  'active',   true,  '2026-11-01 12:00:00+00'),
  ('dev@example.test',  'free', 'inactive', false, null),
  ('eli@example.test',  'pro',  'active',   true,  null),
  ('fay@example.test',  'free', 'active',   true,  null),
  ('gus@example.test',  'free', 'inactive', false, '2026-11-03 12:00:00+00'),
  ('hana@example.test', 'pro',  'active',   true,  null),
  ('ian@example.test',  'free', 'active',   true,  null),
  ('jo@example.test',   'pro',  'inactive', false, null),
  ('kai@example.test',  'free', 'active',   true,  null),
  ('leah@example.test', 'pro',  'active',   true,  null),
  ('max@example.test',  'free', 'inactive', false, null),
  ('nia@example.test',  'pro',  'active',   true,  null),
  ('ollie@example.test', 'free', 'active',  true,  null);

insert into public.payments (customer_id, amount_cents)
select customers.id, payments.amount_cents
from (values
  ('ava@example.test',  500),
  ('Ava@example.test',  1900),
  ('ben@example.test',  700),
  ('cam@example.test',  1900),
  ('eli@example.test',  1900),
  ('eli@example.test',  2900),
  ('fay@example.test',  500),
  ('gus@example.test',  700),
  ('hana@example.test', 2900),
  ('jo@example.test',   1900),
  ('leah@example.test', 1900),
  ('leah@example.test', 2900),
  ('nia@example.test',  1900),
  ('ollie@example.test', 500)
) as payments (email, amount_cents)
join public.customers on customers.email = payments.email;
