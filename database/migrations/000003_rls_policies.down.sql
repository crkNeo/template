-- Drop policies
DROP POLICY IF EXISTS anonymous_users_insert ON api.users;
DROP POLICY IF EXISTS authenticated_users_select ON api.users;
DROP POLICY IF EXISTS users_update_own ON api.users;
DROP POLICY IF EXISTS users_delete_own ON api.users;

-- Revoke permissions
REVOKE ALL ON api.users FROM anonymous, authenticated_user;
REVOKE USAGE ON SCHEMA api FROM anonymous, authenticated_user;
REVOKE ALL ON SEQUENCE api.users_id_seq FROM anonymous, authenticated_user;

-- Disable RLS
ALTER TABLE api.users DISABLE ROW LEVEL SECURITY;

-- Drop roles (optional, commented out for safety)
-- DROP ROLE IF EXISTS anonymous;
-- DROP ROLE IF EXISTS authenticated_user;
