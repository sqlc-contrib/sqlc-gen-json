// Package sqlc provides the sqlc codegen plugin entry point and
// configuration parsing for sqlc-gen-json.
package sqlc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strings"
)

// PluginName is the name under which this plugin is typically registered
// in sqlc.yaml.
const PluginName = "json"

const (
	defaultFilename = "generate_request.json"
	defaultIndent   = "  "
	// CompactIndentSentinel disables indentation when used as the value of
	// the "indent" option, producing a single-line JSON document.
	CompactIndentSentinel = "-"
)

// Options holds plugin-specific options decoded from the JSON payload that
// sqlc sends in GenerateRequest.PluginOptions.
type Options struct {
	// Filename is the name of the JSON file emitted in the response.
	// Defaults to "generate_request.json".
	Filename string `json:"filename,omitempty"`
	// Indent is the per-level indent string passed to protojson. Defaults
	// to two spaces. The sentinel "-" disables indentation entirely.
	Indent string `json:"indent,omitempty"`
	// UseProtoNames toggles protojson's UseProtoNames: when true, fields
	// are emitted with their proto (snake_case) names instead of the
	// default lowerCamelCase JSON names.
	UseProtoNames bool `json:"use_proto_names,omitempty"`
	// EmitDefaults toggles protojson's EmitDefaultValues: when true,
	// scalar fields with their zero value are included in the output.
	EmitDefaults bool `json:"emit_defaults,omitempty"`
}

// ParseOptions decodes the JSON plugin options payload. Unknown fields and
// trailing tokens are rejected to catch typos in sqlc.yaml. Defaults are
// applied for any option left unset, and Filename/Indent are validated.
func ParseOptions(data []byte) (Options, error) {
	var opts Options
	if trimmed := bytes.TrimSpace(data); len(trimmed) > 0 {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&opts); err != nil {
			return opts, fmt.Errorf("decode plugin options: %w", err)
		}
		if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			return opts, fmt.Errorf("decode plugin options: unexpected trailing data")
		}
	}
	opts.applyDefaults()
	if err := opts.Validate(); err != nil {
		return opts, err
	}
	return opts, nil
}

// Validate checks that Filename is a safe relative path and Indent is either
// CompactIndentSentinel or whitespace-only.
func (o Options) Validate() error {
	if strings.TrimSpace(o.Filename) == "" {
		return fmt.Errorf("plugin option %q must not be empty", "filename")
	}
	slashed := filepath.ToSlash(o.Filename)
	if filepath.IsAbs(o.Filename) || strings.HasPrefix(slashed, "/") {
		return fmt.Errorf("plugin option %q must be a relative path, got %q", "filename", o.Filename)
	}
	clean := path.Clean(slashed)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("plugin option %q escapes output directory: %q", "filename", o.Filename)
	}
	if o.Indent != CompactIndentSentinel {
		for _, r := range o.Indent {
			if r != ' ' && r != '\t' {
				return fmt.Errorf("plugin option %q must contain only spaces or tabs (or %q), got %q", "indent", CompactIndentSentinel, o.Indent)
			}
		}
	}
	return nil
}

func (o *Options) applyDefaults() {
	if o.Filename == "" {
		o.Filename = defaultFilename
	}
	if o.Indent == "" {
		o.Indent = defaultIndent
	}
}

// ResolvedIndent returns the indent string to pass to protojson.
// CompactIndentSentinel maps to the empty string (no indentation).
func (o Options) ResolvedIndent() string {
	if o.Indent == CompactIndentSentinel {
		return ""
	}
	return o.Indent
}
