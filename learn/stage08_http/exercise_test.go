package stage08_http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProfileHandler(t *testing.T) {
	for _, method := range []string{"GET", "POST", "DELETE"} {
		t.Run(method, func(t *testing.T) {
			w := httptest.NewRecorder()
			ProfileHandler(w, httptest.NewRequest(method, "/profile", nil))
			res := w.Result()
			defer res.Body.Close()
			if method != "GET" {
				if res.StatusCode != 405 {
					t.Fatal(res.StatusCode)
				}
				return
			}
			var p map[string]string
			if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/json" {
				t.Fatal(res.StatusCode, res.Header)
			}
			if err := json.NewDecoder(res.Body).Decode(&p); err != nil || p["name"] != "gopher" {
				t.Fatal(p, err)
			}
		})
	}
}
func TestAgeHandler(t *testing.T) {
	for _, tc := range []struct {
		query       string
		status, age int
	}{{"?age=42", 200, 42}, {"?age=0", 200, 0}, {"?age=150", 200, 150}, {"?age=-1", 400, 0}, {"?age=151", 400, 0}, {"?age=abc", 400, 0}, {"", 400, 0}} {
		t.Run(tc.query, func(t *testing.T) {
			w := httptest.NewRecorder()
			AgeHandler(w, httptest.NewRequest("GET", "/age"+tc.query, nil))
			if w.Code != tc.status {
				t.Fatal(w.Code)
			}
			if tc.status == 200 {
				var got map[string]int
				if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				n, ok := got["age"]
				if !ok || n != tc.age || w.Result().Header.Get("Content-Type") != "application/json" {
					t.Fatal(got, w.Header())
				}
			}
		})
	}
}
func TestWithRequestID(t *testing.T) {
	for _, id := range []string{"", "abc"} {
		calls := 0
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.WriteHeader(201)
			_, _ = w.Write([]byte("ok"))
		})
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-Request-ID", id)
		w := httptest.NewRecorder()
		WithRequestID(next).ServeHTTP(w, r)
		want := id
		if want == "" {
			want = "learning"
		}
		res := w.Result()
		res.Body.Close()
		if calls != 1 || res.StatusCode != 201 || res.Header.Get("X-Request-ID") != want || w.Body.String() != "ok" {
			t.Fatal(calls, res.StatusCode, res.Header, w.Body.String())
		}
	}
}
