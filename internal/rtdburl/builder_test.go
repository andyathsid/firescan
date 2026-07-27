package rtdburl

import (
	"net/url"
	"testing"
)

func TestBuild(t *testing.T) {
	tests := []struct {
		name        string
		databaseURL string
		path        string
		parameters  url.Values
		want        string
	}{
		{
			name:        "regional root",
			databaseURL: "https://example-default-rtdb.asia-southeast1.firebasedatabase.app",
			path:        "/",
			want:        "https://example-default-rtdb.asia-southeast1.firebasedatabase.app/.json",
		},
		{
			name:        "regional trailing slash and nested path",
			databaseURL: "https://example-default-rtdb.asia-southeast1.firebasedatabase.app/",
			path:        "/status/user-123",
			want:        "https://example-default-rtdb.asia-southeast1.firebasedatabase.app/status/user-123.json",
		},
		{
			name:        "existing suffix and encoded parameters",
			databaseURL: "https://example.firebaseio.com",
			path:        "typing/chat-1.json",
			parameters:  url.Values{"auth": {"a+b/c?"}, "key": {"AIza value"}, "orderBy": {`"$key"`}},
			want:        "https://example.firebaseio.com/typing/chat-1.json?auth=a%2Bb%2Fc%3F&key=AIza+value&orderBy=%22%24key%22",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder, err := New(tt.databaseURL)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			got, err := builder.Build(tt.path, tt.parameters)
			if err != nil {
				t.Fatalf("Build() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Build() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewRejectsMissingAndMalformedDatabaseURLs(t *testing.T) {
	tests := []string{
		"",
		"http://example.firebaseio.com",
		"https://example.invalid",
		"https://example.firebaseio.com/path",
		"https://example.firebaseio.com?key=secret",
	}

	for _, databaseURL := range tests {
		t.Run(databaseURL, func(t *testing.T) {
			if _, err := New(databaseURL); err == nil {
				t.Errorf("New(%q) returned nil error", databaseURL)
			}
		})
	}
}
