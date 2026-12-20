package main

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// postTickets sends a JSON request without opening a network listener.
func postTickets(handler http.Handler, language, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/tickets", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if language != "" {
		req.Header.Set("Accept-Language", language)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// TestBookings follows one time slot across clients, including failed attempts.
func TestBookings(t *testing.T) {
	router, err := newRouter(7)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		// preference is the client's Accept-Language header.
		preference string
		// body is the request payload.
		body string
		// tag is the language selected from the catalog.
		tag string
		// status is the expected HTTP status code.
		status int
		// want is the complete JSON response.
		want string
	}{
		{
			preference: "ja-JP", body: `{"count":0}`, tag: "ja", status: 400,
			want: `{"code":"INVALID_COUNT","message":"購入枚数を正しく入力してください。"}`,
		},
		{
			preference: "en", body: `{"count":`, tag: "en", status: 400,
			want: `{"code":"INVALID_COUNT","message":"Enter a valid number of tickets."}`,
		},
		{
			body: `{"count":2}`, tag: "zh-CN", status: 200,
			want: `{"code":"BOOKED","count":2,"message":"预订成功，共 2 张门票。"}`,
		},
		{
			preference: "en-US", body: `{"count":2}`, tag: "en", status: 200,
			want: `{"code":"BOOKED","count":2,"message":"You booked 2 tickets."}`,
		},
		{
			preference: "en;q=0.2,ja-JP", body: `{"count":2}`, tag: "ja", status: 200,
			want: `{"code":"BOOKED","count":2,"message":"チケットを2枚予約しました。"}`,
		},
		{
			preference: "fr", body: `{"count":2}`, tag: "zh-CN", status: 409,
			want: `{"code":"NOT_ENOUGH_TICKETS","remaining":1,"message":"余票不足，仅剩 1 张。"}`,
		},
		{
			preference: "en", body: `{"count":2}`, tag: "en", status: 409,
			want: `{"code":"NOT_ENOUGH_TICKETS","remaining":1,"message":"Only 1 ticket left."}`,
		},
		{
			preference: "ja", body: `{"count":2}`, tag: "ja", status: 409,
			want: `{"code":"NOT_ENOUGH_TICKETS","remaining":1,"message":"残り1枚です。"}`,
		},
		{
			preference: "en", body: `{"count":1}`, tag: "en", status: 200,
			want: `{"code":"BOOKED","count":1,"message":"You booked 1 ticket."}`,
		},
		{
			preference: "en", body: `{"count":1}`, tag: "en", status: 409,
			want: `{"code":"NOT_ENOUGH_TICKETS","remaining":0,"message":"Sold out."}`,
		},
	} {
		rec := postTickets(router, tc.preference, tc.body)
		if rec.Code != tc.status || rec.Header().Get("Content-Language") != tc.tag {
			t.Fatalf(
				"request %s (%q): got %d %v, want %d %s",
				tc.body,
				tc.preference,
				rec.Code,
				rec.Header(),
				tc.status,
				tc.tag,
			)
		}
		if got := rec.Header().Get("Vary"); got != "Accept-Language" {
			t.Fatalf("Vary = %q, want Accept-Language", got)
		}
		var got, want map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
			t.Fatal(err)
		}
		if !maps.Equal(got, want) {
			t.Fatalf(
				"request %s (%q): got %s, want %s",
				tc.body,
				tc.preference,
				rec.Body,
				tc.want,
			)
		}
	}
}

// TestLastTicket ensures simultaneous requests cannot oversell a single ticket.
func TestLastTicket(t *testing.T) {
	router, err := newRouter(1)
	if err != nil {
		t.Fatal(err)
	}

	statuses := make(chan int, 12)
	for i := range cap(statuses) {
		language := []string{"en", "zh-CN", "ja"}[i%3]
		go func() {
			statuses <- postTickets(router, language, `{"count":1}`).Code
		}()
	}
	var booked int
	for range cap(statuses) {
		switch status := <-statuses; status {
		case http.StatusOK:
			booked++
		case http.StatusConflict:
		default:
			t.Errorf("unexpected status %d", status)
		}
	}
	if booked != 1 {
		t.Fatalf("got %d successful bookings for one ticket", booked)
	}
}
