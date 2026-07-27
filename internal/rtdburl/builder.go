package rtdburl

import (
	"fmt"
	"net/url"
	"strings"
)

// Builder creates RTDB REST endpoints from one explicit, validated database URL.
type Builder struct {
	base string
}

// New validates the configured Firebase Realtime Database URL once per command.
func New(databaseURL string) (Builder, error) {
	if databaseURL == "" {
		return Builder{}, fmt.Errorf("databaseURL must be set before running RTDB commands")
	}

	u, err := url.ParseRequestURI(databaseURL)
	if err != nil {
		return Builder{}, fmt.Errorf("invalid databaseURL: %w", err)
	}
	if u.Scheme != "https" {
		return Builder{}, fmt.Errorf("databaseURL must use https")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Port() != "" {
		return Builder{}, fmt.Errorf("databaseURL must contain only an https Firebase database host")
	}
	if u.Path != "" && u.Path != "/" {
		return Builder{}, fmt.Errorf("databaseURL must not include a path")
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !(strings.HasSuffix(host, ".firebaseio.com") || strings.HasSuffix(host, ".firebasedatabase.app")) {
		return Builder{}, fmt.Errorf("databaseURL must target a firebaseio.com or firebasedatabase.app host")
	}

	u.Host = host
	u.Path = ""
	return Builder{base: strings.TrimSuffix(u.String(), "/")}, nil
}

// Build normalizes an RTDB path and adds its JSON suffix and encoded parameters.
func (b Builder) Build(path string, parameters url.Values) (string, error) {
	if b.base == "" {
		return "", fmt.Errorf("databaseURL must be set before running RTDB commands")
	}

	normalizedPath := "/" + strings.TrimLeft(path, "/")
	if normalizedPath == "/" {
		normalizedPath = "/.json"
	} else if !strings.HasSuffix(normalizedPath, ".json") {
		normalizedPath += ".json"
	}

	endpoint := b.base + normalizedPath
	if encoded := parameters.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}
	return endpoint, nil
}
