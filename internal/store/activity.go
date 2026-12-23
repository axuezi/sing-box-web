package store

import "context"

// DailyActivity holds observed sample times, not inferred session boundaries.
type DailyActivity struct {
	Day             string
	FirstAt, LastAt int64
}

// DailySite is one site's observed traffic and new connections for a day.
type DailySite struct {
	Day   string `json:"-"`
	Site  string `json:"site"`
	Up    int64  `json:"up"`
	Down  int64  `json:"down"`
	Conns int64  `json:"conns"`
}

// UserActivity returns persisted observations for a stable account ID.
func (s *Store) UserActivity(ctx context.Context, id int64, from, to string) ([]DailyActivity, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT day, first_at, last_at FROM user_activity_daily WHERE user_id = ? AND day >= ? AND day <= ? ORDER BY day DESC`, id, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DailyActivity{}
	for rows.Next() {
		var r DailyActivity
		if err := rows.Scan(&r.Day, &r.FirstAt, &r.LastAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UserDailySites returns at most ten sites per day, with deterministic ties.
// Unknown users and unattributed destinations never enter these rankings.
func (s *Store) UserDailySites(ctx context.Context, id int64, from, to string, byBytes bool) ([]DailySite, error) {
	order := "conns DESC, (up + down) DESC, site ASC"
	if byBytes {
		order = "(up + down) DESC, conns DESC, site ASC"
	}
	rows, err := s.db.QueryContext(ctx, `SELECT day, site, up, down, conns FROM (
 SELECT day, site, up, down, conns, ROW_NUMBER() OVER (PARTITION BY day ORDER BY `+order+`) AS rank
 FROM user_sites_daily WHERE user_id = ? AND day >= ? AND day <= ?
 ) WHERE rank <= 10 ORDER BY day DESC, rank`, id, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DailySite{}
	for rows.Next() {
		var r DailySite
		if err := rows.Scan(&r.Day, &r.Site, &r.Up, &r.Down, &r.Conns); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
