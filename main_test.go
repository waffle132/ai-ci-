package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()

	healthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("状态码应为 200，实际 %d", rec.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal("解析响应失败:", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status 应为 ok，实际 %s", body["status"])
	}
	if body["version"] == "" {
		t.Fatal("version 不应该为空")
	}
}

func TestPing(t *testing.T) {
	req := httptest.NewRequest("GET", "/ping", nil)
	rec := httptest.NewRecorder()

	pingHandler(rec, req)

	if rec.Body.String() != "pong" {
		t.Fatalf("应返回 pong，实际 %s", rec.Body.String())
	}
}
