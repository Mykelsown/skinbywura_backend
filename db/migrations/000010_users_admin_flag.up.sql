-- Owner accounts can open the admin dashboard. Granted with cmd/makeadmin, never through the API.
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_admin BOOLEAN NOT NULL DEFAULT false;
