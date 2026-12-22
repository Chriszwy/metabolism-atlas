package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type localTest func(*http.Request) (*http.Response, error)

func (f localTest) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestStudySession(t *testing.T) {
	for provider, destination := range endpoints {
		t.Run(provider, func(t *testing.T) {
			s := newBridge("127.0.0.1:45123", []byte("<head></head>"))
			origin := "http://" + s.host
			req := func(method, path, body, src string, want int) string {
				r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				if src != "" {
					r.Header.Set("Origin", src)
				}
				w := httptest.NewRecorder()
				s.ServeHTTP(w, r)
				if w.Code != want || strings.Contains(w.Body.String(), "mock-secret") {
					t.Fatalf("unexpected status or secret in response for %s, status %d", path, w.Code)
				}
				return w.Body.String()
			}
			api := func(op, body string, want int) string { return req("POST", s.path+"api/"+op, body, origin, want) }
			status := func() string { return req("GET", s.path+"api/status", "", "", 200) }
			const q = `{"question":"两个碳去了哪里？","history":[{"role":"user","content":"TCA"}],"context":"Page: Citric acid cycle"}`
			if !strings.Contains(req("GET", s.path, "", "", 200), "atlas-local-service") {
				t.Fatal("missing flag")
			}
			req("GET", "/", "", "", 403)
			req("POST", s.path+"api/configure", "{}", "https://example.org", 403)
			api("ask", q, 409)
			api("configure", `{"provider":"Example","model":"model","key":"mock-secret"}`, 400)
			api("configure", `{"provider":"`+provider+`","model":"test","key":"mock-secret"}`, 200)
			if !strings.Contains(status(), provider) {
				t.Fatal("provider missing")
			}
			api("ask", `{"question":"x","context":"x","history":[{"role":"system","content":"x"}]}`, 400)
			called := 0
			s.client.Transport = localTest(func(r *http.Request) (*http.Response, error) {
				called++
				if r.Method != "POST" || r.URL.String() != destination || r.Header.Get("Authorization") != "Bearer mock-secret" {
					t.Fatal("wrong provider routing")
				}
				var body obj
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["model"] != "test" || len(body["messages"].([]any)) != 3 {
					t.Fatal("wrong payload")
				}
				if provider == "OpenAI" && body["store"] != false {
					t.Fatal("missing storage opt-out")
				}
				if provider == "DeepSeek" && body["thinking"] == nil {
					t.Fatal("missing config")
				}
				code := 200
				answer := `{"choices":[{"message":{"content":"测试回答"},"finish_reason":"length"}]}`
				if called == 2 {
					code = 401
					answer = "mock-secret"
				}
				return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(answer))}, nil
			})
			v := api("ask", q, 200)
			if !strings.Contains(v, "测试回答") || !strings.Contains(v, `"partial":true`) {
				t.Fatal("answer lost")
			}
			api("ask", q, 502)
			api("disconnect", "{}", 200)
			if strings.TrimSpace(status()) != "{}" {
				t.Fatal("disconnect failed")
			}
			api("ask", q, 409)
			if called != 2 {
				t.Fatal("unexpected request count")
			}
		})
	}
}
