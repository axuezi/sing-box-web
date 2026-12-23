package store

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestDailyActivitySamples(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "activity.db")
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	u := &User{Name: "sample-user", SubToken: "sample-token", ResetDay: 1}
	if err := s.SaveUsers(ctx, []*User{u}, nil); err != nil {
		t.Fatal(err)
	}
	loc := time.FixedZone("UTC+8", 8*3600)
	first := time.Date(2026, 12, 22, 8, 1, 0, 0, loc)
	last := time.Date(2026, 12, 22, 23, 59, 0, 0, loc)
	next := last.Add(time.Minute)
	add := func(at time.Time, up int64) {
		t.Helper()
		d := TrafficDelta{Kind: "user", Key: strconv.FormatInt(u.ID, 10), Day: at.Format(time.DateOnly), Hour: at.Format("2006-01-02 15"), From: at.Add(-time.Minute), To: at, Location: loc, Up: up}
		if err := s.AddTraffic(ctx, []TrafficDelta{d}); err != nil {
			t.Fatal(err)
		}
	}
	// Out-of-order samples preserve min/max, midnight belongs to the observed day.
	add(last, 20)
	add(first, 10)
	add(next, 5)
	add(next.Add(time.Hour), 0)
	// Imported totals have no sample time and must not invent activity.
	if err := s.AddTraffic(ctx, []TrafficDelta{{Kind: "user", Key: strconv.FormatInt(u.ID, 10), Day: "2026-12-21", Up: 99}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rows, err := s.UserActivity(ctx, u.ID, "2026-12-01", "2026-12-31")
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	if rows[0].Day != "2026-12-23" || rows[0].FirstAt != next.Unix() || rows[0].LastAt != next.Unix() || rows[1].FirstAt != first.Unix() || rows[1].LastAt != last.Unix() {
		t.Fatalf("wrong boundaries: %+v", rows)
	}
	if err := s.PruneTraffic(ctx, "2026-12-23", "2026-12-23 00"); err != nil {
		t.Fatal(err)
	}
	rows, err = s.UserActivity(ctx, u.ID, "2026-12-01", "2026-12-31")
	if err != nil || len(rows) != 1 {
		t.Fatalf("prune: %+v %v", rows, err)
	}
	if err := s.SaveUsers(ctx, nil, []int64{u.ID}); err != nil {
		t.Fatal(err)
	}
	rows, err = s.UserActivity(ctx, u.ID, "2026-12-01", "2026-12-31")
	if err != nil || len(rows) != 0 {
		t.Fatalf("delete: %+v %v", rows, err)
	}
}

func TestDailySitesIdentityRankingAndLifecycle(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := &User{Name: "sample-a", SubToken: "token-a", ResetDay: 1}
	b := &User{Name: "sample-b", SubToken: "token-b", ResetDay: 1}
	if err := s.SaveUsers(ctx, []*User{a, b}, nil); err != nil {
		t.Fatal(err)
	}
	add := func(id int64, name, day, site string, conns, down int64) {
		t.Helper()
		if err := s.AddFlows(ctx, []FlowRow{{UserID: id, User: name, Hour: day + " 08", Site: site, Conns: conns, Down: down}}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 12; i++ {
		add(a.ID, a.Name, "2026-12-22", fmt.Sprintf("site-%02d.example", i), int64(i+1), int64(100-i))
	}
	add(a.ID, a.Name, "2026-12-22", "site-00.example", 1, 1000)
	add(a.ID, a.Name, "2026-12-23", "today.example", 1, 1)
	add(b.ID, b.Name, "2026-12-22", "other.example", 999, 9999)
	add(0, a.Name, "2026-12-22", "unknown.example", 9999, 99999)
	byConns, err := s.UserDailySites(ctx, a.ID, "2026-12-22", "2026-12-23", false)
	if err != nil || len(byConns) != 11 || byConns[0].Site != "today.example" || byConns[1].Site != "site-11.example" {
		t.Fatalf("connections: %+v %v", byConns, err)
	}
	byBytes, err := s.UserDailySites(ctx, a.ID, "2026-12-22", "2026-12-22", true)
	if err != nil || len(byBytes) != 10 || byBytes[0].Site != "site-00.example" || byBytes[0].Conns != 2 || byBytes[0].Down != 1100 {
		t.Fatalf("bytes: %+v %v", byBytes, err)
	}
	a.Name = "renamed"
	if err := s.SaveUsers(ctx, []*User{a}, nil); err != nil {
		t.Fatal(err)
	}
	add(a.ID, a.Name, "2026-12-22", "site-00.example", 20, 1)
	byConns, err = s.UserDailySites(ctx, a.ID, "2026-12-22", "2026-12-22", false)
	if err != nil || byConns[0].Site != "site-00.example" || byConns[0].Conns != 22 {
		t.Fatalf("rename: %+v %v", byConns, err)
	}
	if err := s.PruneFlows(ctx, "2026-12-23 00"); err != nil {
		t.Fatal(err)
	}
	rows, err := s.UserDailySites(ctx, a.ID, "2026-12-01", "2026-12-31", false)
	if err != nil || len(rows) != 1 {
		t.Fatalf("prune: %+v %v", rows, err)
	}
	if err := s.ClearFlows(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err = s.UserDailySites(ctx, a.ID, "2026-12-01", "2026-12-31", false)
	if err != nil || len(rows) != 0 {
		t.Fatalf("clear: %+v %v", rows, err)
	}
	add(a.ID, a.Name, "2026-12-23", "example.com", 1, 10)
	if err := s.SaveUsers(ctx, nil, []int64{a.ID}); err != nil {
		t.Fatal(err)
	}
	// Buffered rows for a deleted account must not restore its daily records.
	add(a.ID, a.Name, "2026-12-23", "example.com", 1, 10)
	rows, err = s.UserDailySites(ctx, a.ID, "2026-12-01", "2026-12-31", false)
	if err != nil || len(rows) != 0 {
		t.Fatalf("delete: %+v %v", rows, err)
	}
}
