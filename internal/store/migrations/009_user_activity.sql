-- Observation times are never reconstructed from historical byte totals.
CREATE TABLE user_activity_daily (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  day TEXT NOT NULL,
  first_at INTEGER NOT NULL,
  last_at INTEGER NOT NULL,
  PRIMARY KEY (user_id, day)
) WITHOUT ROWID;
CREATE INDEX user_activity_day ON user_activity_daily(day);

-- Stable account identity, independent of username changes. Populated only
-- by new attributed flow deltas; old name-only data cannot be safely backfilled.
CREATE TABLE user_sites_daily (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  day TEXT NOT NULL,
  site TEXT NOT NULL,
  up INTEGER NOT NULL DEFAULT 0,
  down INTEGER NOT NULL DEFAULT 0,
  conns INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, day, site)
) WITHOUT ROWID;
CREATE INDEX user_sites_day ON user_sites_daily(day);
INSERT INTO settings(key, value) VALUES ('user_activity_since', strftime('%s', 'now'));
