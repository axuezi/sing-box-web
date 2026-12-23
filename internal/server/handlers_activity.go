package server

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/axuezi/sing-box-web/internal/flows"
	"github.com/axuezi/sing-box-web/internal/store"
)

type activityDayView struct {
	Day   string            `json:"day"`
	First string            `json:"first"`
	Last  string            `json:"last"`
	Sites []store.DailySite `json:"sites"`
}

func (s *Server) handleUserActivity(w http.ResponseWriter, r *http.Request) {
	id, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	u, err := s.opts.Store.GetUser(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "no such user")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	days := 30
	if raw := r.URL.Query().Get("days"); raw != "" {
		days, err = strconv.Atoi(raw)
		if err != nil || days < 1 || days > 400 {
			writeError(w, http.StatusBadRequest, "bad_request", "days must be between 1 and 400")
			return
		}
	}
	sort := r.URL.Query().Get("sort")
	if sort != "" && sort != "conns" && sort != "bytes" {
		writeError(w, http.StatusBadRequest, "bad_request", "sort must be conns or bytes")
		return
	}
	now := time.Now().In(time.Local)
	today := now.Format(time.DateOnly)
	from := now.AddDate(0, 0, 1-days).Format(time.DateOnly)
	activity, err := s.opts.Store.UserActivity(ctx, id, from, today)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	sites, err := s.opts.Store.UserDailySites(ctx, id, from, today, sort == "bytes")
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	since, err := s.opts.Store.GetSetting(ctx, "user_activity_since")
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	started, _ := strconv.ParseInt(since, 10, 64)
	if u.CreatedAt.Unix() > started {
		started = u.CreatedAt.Unix()
	}
	enabled, err := s.opts.Store.GetSetting(ctx, flows.SettingKey)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	byDay := map[string]store.DailyActivity{}
	for _, a := range activity {
		byDay[a.Day] = a
	}
	bySiteDay := map[string][]store.DailySite{}
	for _, a := range sites {
		bySiteDay[a.Day] = append(bySiteDay[a.Day], a)
	}
	out := make([]activityDayView, 0, days)
	for i := 0; i < days; i++ {
		day := now.AddDate(0, 0, -i).Format(time.DateOnly)
		row := activityDayView{Day: day, Sites: []store.DailySite{}}
		if a, ok := byDay[day]; ok {
			row.First = time.Unix(a.FirstAt, 0).In(time.Local).Format(time.TimeOnly)
			row.Last = time.Unix(a.LastAt, 0).In(time.Local).Format(time.TimeOnly)
		}
		if v := bySiteDay[day]; len(v) > 0 {
			row.Sites = v
		}
		out = append(out, row)
	}
	healthy := false
	var lastRun time.Time
	if s.opts.Collector != nil {
		var collectErr error
		lastRun, collectErr = s.opts.Collector.Status()
		healthy = collectErr == nil && !lastRun.IsZero() && time.Since(lastRun) < 3*time.Minute
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"days": out, "today": today, "timezone": now.Format("MST (UTC-07:00)"),
		"since":         time.Unix(started, 0).In(time.Local).Format(time.RFC3339),
		"flows_enabled": enabled == "1", "flows_available": s.opts.Flows != nil, "site_keep_days": flows.KeepDays,
		"collector_healthy": healthy, "last_collection": lastRun,
	})
}
