-- Drop trigger
DROP TRIGGER IF EXISTS set_updated_at ON api.users;

-- Drop function
DROP FUNCTION IF EXISTS api.trigger_set_timestamp();

-- Drop table
DROP TABLE IF EXISTS api.users;
