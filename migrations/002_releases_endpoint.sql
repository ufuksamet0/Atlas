-- Phase 4: track active endpoint per release for Traefik export.
ALTER TABLE releases ADD COLUMN IF NOT EXISTS endpoint TEXT NOT NULL DEFAULT '';
