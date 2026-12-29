package repository

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"starter/config"
)

func TestLocalFiles(t *testing.T) {
	ctx := t.Context()
	key := uuid.NewString()
	store := LocalFiles{Directory: ".file-test-" + key}
	defer os.RemoveAll(store.Directory)
	if err := store.Put(ctx, "../bad", nil); err == nil {
		t.Fatal("accepted path")
	}
	if err := store.Put(ctx, key, []byte("original")); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, key, []byte("replacement")); err == nil {
		t.Fatal("overwrote content")
	}
	body, err := store.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(body)
	body.Close()
	if err != nil || string(data) != "original" {
		t.Fatalf("%q %v", data, err)
	}
	for range 2 {
		if err := store.Delete(ctx, key); err != nil {
			t.Fatal(err)
		}
	}
}

func TestS3Files(t *testing.T) {
	key := uuid.NewString()
	ctx := t.Context()
	requests := make(chan string, 6)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/private/"+key || !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			t.Error("missing signed path-style request")
		}
		requests <- r.Method
		switch r.Method {
		case "PUT":
			b, err := io.ReadAll(r.Body)
			if err != nil || string(b) != "payload" {
				t.Error("invalid payload")
			}
		case "GET":
			io.WriteString(w, "payload")
		case "DELETE":
			w.WriteHeader(204)
		}
	}))
	defer server.Close()
	store := NewS3Files(config.Files{Endpoint: server.URL, Region: "us-east-1", Bucket: "private", AccessKey: "test", SecretKey: "test"})
	if err := store.Put(ctx, key, []byte("payload")); err != nil {
		t.Fatal(err)
	}
	body, err := store.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(body)
	body.Close()
	if err != nil || string(data) != "payload" {
		t.Fatalf("%q %v", data, err)
	}
	if err := store.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 3 || <-requests != "PUT" || <-requests != "GET" || <-requests != "DELETE" {
		t.Fatal("unexpected requests")
	}
}
