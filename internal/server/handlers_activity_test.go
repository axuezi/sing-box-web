package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/axuezi/sing-box-web/internal/store"
)

func TestUserDailyActivityEndpoint(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u := &store.User{Name: "example-user", SubToken: "example-token", ResetDay: 1}
	if err := e.st.SaveUsers(ctx, []*store.User{u}, nil); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/users/%d/activity", u.ID)
	if r := e.do("GET", path, ""); r.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated: %d", r.Code)
	}
	cookie, _ := e.login()
	for _, suffix := range []string{"?days=0", "?days=401", "?days=x", "?sort=invalid"} {
		if r := e.do("GET", path+suffix, "", withCookie(cookie)); r.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d", suffix, r.Code)
		}
	}
	if r := e.do("GET", "/api/users/9999/activity", "", withCookie(cookie)); r.Code != http.StatusNotFound {
		t.Fatalf("missing: %d", r.Code)
	}
	now := time.Now()
	if err := e.st.AddTraffic(ctx, []store.TrafficDelta{{Kind: "user", Key: fmt.Sprint(u.ID), Day: now.Format(time.DateOnly), From: now.Add(-time.Minute), To: now, Location: time.Local, Up: 10}}); err != nil {
		t.Fatal(err)
	}
	if err := e.st.AddFlows(ctx, []store.FlowRow{{UserID: u.ID, User: u.Name, Hour: now.Format("2006-01-02 15"), Site: "example.com", Conns: 3, Down: 100}}); err != nil {
		t.Fatal(err)
	}
	r := e.do("GET", path+"?days=7&sort=conns", "", withCookie(cookie))
	if r.Code != http.StatusOK {
		t.Fatalf("read: %d %s", r.Code, r.Body)
	}
	var body struct {
		Days    []activityDayView `json:"days"`
		Today   string            `json:"today"`
		Since   string            `json:"since"`
		Enabled bool              `json:"flows_enabled"`
		Healthy bool              `json:"collector_healthy"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Days) != 7 || body.Today != now.Format(time.DateOnly) || body.Days[0].First != now.Format(time.TimeOnly) || body.Days[0].Last != now.Format(time.TimeOnly) || len(body.Days[0].Sites) != 1 || body.Days[0].Sites[0].Site != "example.com" || body.Since == "" || body.Enabled || body.Healthy {
		t.Fatalf("body: %+v", body)
	}
	if body.Days[1].First != "" || len(body.Days[1].Sites) != 0 {
		t.Fatalf("invented history: %+v", body.Days[1])
	}
}
