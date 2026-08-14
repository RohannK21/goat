// Package collector validates metric target names and URLs.
package collector

import (
	"fmt"
	"net/url"
	"strings"
)

func (t TargetConfig) Validate() error {
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("target name cannot be empty")
	}
	parsed, err := url.ParseRequestURI(t.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("target %q has invalid HTTP URL %q", t.Name, t.URL)
	}
	return nil
}
