-- Enable Row Level Security
ALTER TABLE api.users ENABLE ROW LEVEL SECURITY;

-- Create roles for PostgREST
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'anonymous') THEN
        CREATE ROLE anonymous;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'authenticated_user') THEN
        CREATE ROLE authenticated_user;
    END IF;
END
$$;

-- Grant usage on schema
GRANT USAGE ON SCHEMA api TO anonymous, authenticated_user;

-- Grant permissions on users table
GRANT SELECT ON api.users TO authenticated_user;
GRANT INSERT ON api.users TO anonymous;  -- For registration
GRANT UPDATE, DELETE ON api.users TO authenticated_user;

-- Grant sequence usage for auto-increment
GRANT USAGE, SELECT ON SEQUENCE api.users_id_seq TO anonymous, authenticated_user;

-- Policy: Anonymous can insert (register)
CREATE POLICY anonymous_users_insert ON api.users
    FOR INSERT
    TO anonymous
    WITH CHECK (true);

-- Policy: Authenticated users can view all users
CREATE POLICY authenticated_users_select ON api.users
    FOR SELECT
    TO authenticated_user
    USING (true);

-- Policy: Users can only update their own data
CREATE POLICY users_update_own ON api.users
    FOR UPDATE
    TO authenticated_user
    USING (id = current_setting('request.jwt.claim.user_id', true)::int)
    WITH CHECK (id = current_setting('request.jwt.claim.user_id', true)::int);

-- Policy: Users can only delete their own account
CREATE POLICY users_delete_own ON api.users
    FOR DELETE
    TO authenticated_user
    USING (id = current_setting('request.jwt.claim.user_id', true)::int);
