CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE legal_entities (
  uuid UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  name VARCHAR(255) UNIQUE NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS ix_legal_entities_deleted_at ON legal_entities(deleted_at);