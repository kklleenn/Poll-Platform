-- Удаление индексов
DROP INDEX IF EXISTS idx_users_created_at;
DROP INDEX IF EXISTS idx_users_role;
DROP INDEX IF EXISTS idx_users_login;

-- Удаление таблицы
DROP TABLE IF EXISTS users;
