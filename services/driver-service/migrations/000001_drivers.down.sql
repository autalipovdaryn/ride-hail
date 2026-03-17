begin;

-- 1. Самые зависимые таблицы
drop table if exists location_history;

-- 2. Зависят от drivers
drop table if exists driver_sessions;

-- 3. Индексы (можно не дропать отдельно — удалятся с таблицей)
drop index if exists idx_drivers_status;

-- 4. Основная таблица
drop table if exists drivers;

-- 5. Справочник
drop table if exists "driver_status";

commit;