-- Create API schema for PostgREST
CREATE SCHEMA IF NOT EXISTS api;

-- Create private schema for internal use
CREATE SCHEMA IF NOT EXISTS private;

-- Install extensions
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
