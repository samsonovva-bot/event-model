-- 1. Проверяем, куда именно подключен SQL-клиент
select
    current_database() as current_database,
    current_user as current_user,
    current_schema() as current_schema;

-- 2. Смотрим search_path
show search_path;

-- 3. Ищем все таблицы с именем users во всех схемах
select
    schemaname,
    tablename
from pg_tables
where tablename = 'users'
order by schemaname, tablename;

-- 4. Ищем users как relation через системные каталоги
select
    n.nspname as schema_name,
    c.relname as relation_name,
    c.relkind as relation_type
from pg_class c
join pg_namespace n on n.oid = c.relnamespace
where c.relname = 'users'
order by n.nspname;

-- 5. Проверяем, доступна ли таблица без указания схемы
select count(*) as users_count_plain
from users;

-- 6. Проверяем, доступна ли таблица явно из public
select count(*) as users_count_public
from public.users;

-- 7. Смотрим структуру public.users
select
    column_name,
    data_type,
    is_nullable,
    column_default
from information_schema.columns
where table_schema = 'public'
  and table_name = 'users'
order by ordinal_position;

-- 8. Смотрим ограничения таблицы public.users
select
    tc.constraint_name,
    tc.constraint_type
from information_schema.table_constraints tc
where tc.table_schema = 'public'
  and tc.table_name = 'users'
order by tc.constraint_type, tc.constraint_name;

-- 9. Проверяем права на таблицу public.users
select
    grantee,
    table_schema,
    table_name,
    privilege_type
from information_schema.role_table_grants
where table_schema = 'public'
  and table_name = 'users'
order by grantee, privilege_type;

-- 10. Пробуем простой чтение-запрос в том виде, как делает приложение
select
    id,
    name,
    age,
    email,
    phone,
    quantity_event,
    experience,
    role,
    created_at,
    updated_at
from public.users
order by id asc
limit 5;