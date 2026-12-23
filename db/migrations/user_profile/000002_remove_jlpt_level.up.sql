-- Remove JLPT preference from user profiles.
-- This migration runs after user_profile/000001_create_user_profiles.up.sql.

ALTER TABLE user_profiles
    DROP COLUMN IF EXISTS jlpt_level;