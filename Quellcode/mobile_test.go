package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestMobileReadOnly(t *testing.T) {
	c := &Controller{}
	if e := c.demoCycleN(1); e != nil {
		t.Fatal(e)
	}
	h := mobileHandler(c, "secret")
	for _, tc := range []struct {
		method, path, token, addr string
		code                      int
	}{{"GET", "/api/v1/snapshot", "", "192.168.1.3:123", 401}, {"POST", "/api/v1/snapshot", "secret", "192.168.1.3:123", 405}, {"GET", "/api/v1/snapshot", "secret", "8.8.8.8:123", 403}, {"GET", "/api/v1/snapshot?phase=1", "secret", "192.168.1.3:123", 200}, {"GET", "/", "secret", "127.0.0.1:123", 200}} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.RemoteAddr = tc.addr
		if tc.token != "" {
			r.SetBasicAuth("battery", tc.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatalf("%s: %d != %d", tc.path, w.Code, tc.code)
		}
		if w.Code == 200 && tc.path != "/" {
			var v View
			if json.Unmarshal(w.Body.Bytes(), &v) != nil || !v.Demo || len(v.Points) == 0 || v.Path != "" {
				t.Fatal("snapshot")
			}
		}
	}
}
