package article

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchExtractsPublisherText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Example story</title></head><body><article><h1>Example story</h1><p>This is a substantial paragraph of publisher reporting with enough detail for readability extraction to identify the article body.</p><p>A second paragraph adds context, evidence, and another complete sentence so the extracted document contains meaningful reporting.</p><p>A third paragraph concludes the report with additional facts and useful information for the reader.</p></article></body></html>`)
	}))
	defer server.Close()
	result, err := NewClient().Fetch(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Text, "substantial paragraph") || result.URL != server.URL {
		t.Fatalf("unexpected extraction: %#v", result)
	}
	if result.Outcome != "ok" || result.Duration <= 0 {
		t.Fatalf("unexpected extraction diagnostics: %#v", result)
	}
}

func TestFetchReportsPublisherFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "restricted", http.StatusForbidden)
	}))
	defer server.Close()
	if _, err := NewClient().Fetch(server.URL); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("expected 403 error, got %v", err)
	}
}
