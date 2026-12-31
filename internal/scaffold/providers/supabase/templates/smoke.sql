create table if not exists public.crake_smoke (
  id integer primary key,
  message text not null
);

alter table public.crake_smoke enable row level security;
revoke all on table public.crake_smoke from public, anon, authenticated;
grant select on table public.crake_smoke to anon;

drop policy if exists "Read the smoke fixture" on public.crake_smoke;
create policy "Read the smoke fixture"
  on public.crake_smoke for select to anon
  using (id = 1);

insert into public.crake_smoke (id, message) values (1, 'crake-ready')
on conflict (id) do nothing;
