-- Create users table
CREATE TABLE api.users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(64) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) DEFAULT 'user' CHECK (role IN ('user', 'admin')),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Auto update updated_at trigger function
CREATE OR REPLACE FUNCTION api.trigger_set_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for users table
CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON api.users
    FOR EACH ROW
    EXECUTE FUNCTION api.trigger_set_timestamp();

-- Indexes for performance
CREATE INDEX idx_users_email ON api.users(email);
CREATE INDEX idx_users_username ON api.users(username);
CREATE INDEX idx_users_created_at ON api.users(created_at DESC);

-- Comments for documentation
COMMENT ON TABLE api.users IS 'User accounts table';
COMMENT ON COLUMN api.users.id IS 'Primary key';
COMMENT ON COLUMN api.users.username IS 'Unique username';
COMMENT ON COLUMN api.users.email IS 'User email address';
COMMENT ON COLUMN api.users.password_hash IS 'Bcrypt hashed password';
COMMENT ON COLUMN api.users.role IS 'User role: user or admin';
