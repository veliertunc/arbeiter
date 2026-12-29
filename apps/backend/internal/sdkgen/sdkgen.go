// Package sdkgen writes the endpoint methods of the language SDKs from auth.Endpoints.
//
// Only the text between the BEGIN/END markers of each file is generated. Transport code,
// errors, and session handling around it are written by hand.
package sdkgen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/arbeiter/auth-platform/internal/auth"
)

const (
	beginMarker = "BEGIN GENERATED ENDPOINTS"
	endMarker   = "END GENERATED ENDPOINTS"
)

// File is an SDK file whose generated part differs from the API.
type File struct {
	Path    string // relative to the repository root, with forward slashes
	Content []byte
}

var targets = []struct {
	path   string
	render func([]operation) string
}{
	{"sdk/js/index.js", renderJS},
	{"sdk/js/index.d.ts", renderTypeScript},
	{"sdk/py/arbeiter_auth/client.py", renderPython},
	{"sdk/rs/src/lib.rs", renderRust},
	{"sdk/java/src/main/java/com/arbeiter/auth/AuthClient.java", renderJava},
	{"sdk/cpp/include/arbeiter_auth/client.hpp", renderCppHeader},
	{"sdk/cpp/src/client.cpp", renderCppSource},
	{"sdk/cpp/include/arbeiter_auth/c_api.h", renderCHeader},
	{"sdk/cpp/src/c_api.cpp", renderCSource},
	{"apps/docs/src/content/docs/api-reference.mdx", renderDocs},
}

// Paths lists the files with a generated part, relative to the repository root.
func Paths() []string {
	var out []string
	for _, target := range targets {
		out = append(out, target.path)
	}
	return out
}

// Stale returns the files that need to change, with their new content.
func Stale(root string) ([]File, error) {
	ops, err := operations(auth.Endpoints())
	if err != nil {
		return nil, err
	}
	var out []File
	for _, target := range targets {
		current, err := os.ReadFile(filepath.Join(root, target.path))
		if err != nil {
			return nil, err
		}
		updated, err := replaceGenerated(current, target.render(ops))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", target.path, err)
		}
		if !bytes.Equal(current, updated) {
			out = append(out, File{target.path, updated})
		}
	}
	return out, nil
}

// replaceGenerated swaps the lines between the markers and keeps the file's line endings.
func replaceGenerated(current []byte, generated string) ([]byte, error) {
	text := string(current)
	crlf := strings.Contains(text, "\r\n")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.Count(text, beginMarker) != 1 || strings.Count(text, endMarker) != 1 {
		return nil, fmt.Errorf("must contain %q and %q exactly once", beginMarker, endMarker)
	}
	begin, end := strings.Index(text, beginMarker), strings.Index(text, endMarker)
	if end < begin {
		return nil, fmt.Errorf("%q comes before %q", endMarker, beginMarker)
	}
	begin += strings.Index(text[begin:], "\n") + 1
	end = strings.LastIndex(text[:end], "\n") + 1
	text = text[:begin] + generated + text[end:]
	if crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return []byte(text), nil
}

// operation is an endpoint resolved into SDK arguments.
type operation struct {
	auth.Endpoint
	path []pathPart
	args []argument // path arguments, then body fields
}

type pathPart struct {
	literal string
	arg     string // set instead of literal
}

type argument struct {
	name     string // snake_case; also the JSON key of body fields
	body     bool
	optional bool
}

func (op operation) hasBody() bool { return op.Body != nil }

func (op operation) bodyArgs(optional bool) []argument {
	var out []argument
	for _, arg := range op.args {
		if arg.body && arg.optional == optional {
			out = append(out, arg)
		}
	}
	return out
}

var pathArguments = map[string]string{"org": "organization_id", "user": "user_id", "session": "session_id", "provider": "provider"}

var (
	placeholder = regexp.MustCompile(`\{(\w+)\}`)
	snakeCase   = regexp.MustCompile(`^[a-z]+(_[a-z]+)*$`)
)

func operations(endpoints []auth.Endpoint) ([]operation, error) {
	var out []operation
	names := map[string]bool{}
	for _, endpoint := range endpoints {
		label := endpoint.Method + " " + endpoint.Path
		if !snakeCase.MatchString(endpoint.Name) || names[endpoint.Name] {
			return nil, fmt.Errorf("%s: needs a unique snake_case SDK name, has %q", label, endpoint.Name)
		}
		names[endpoint.Name] = true
		op := operation{Endpoint: endpoint}
		last := 0
		for _, match := range placeholder.FindAllStringSubmatchIndex(endpoint.Path, -1) {
			name, ok := pathArguments[endpoint.Path[match[2]:match[3]]]
			if !ok {
				return nil, fmt.Errorf("%s: name path argument %q in sdkgen.pathArguments", label, endpoint.Path[match[2]:match[3]])
			}
			op.path = append(op.path, pathPart{literal: endpoint.Path[last:match[0]]}, pathPart{arg: name})
			op.args = append(op.args, argument{name: name})
			last = match[1]
		}
		if last < len(endpoint.Path) {
			op.path = append(op.path, pathPart{literal: endpoint.Path[last:]})
		}
		if endpoint.Body != nil {
			fields, err := bodyArguments(reflect.TypeOf(endpoint.Body))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", label, err)
			}
			op.args = append(op.args, fields...)
		}
		seen := map[string]bool{}
		for i, arg := range op.args {
			if seen[arg.name] {
				return nil, fmt.Errorf("%s: argument %q appears twice", label, arg.name)
			}
			seen[arg.name] = true
			if i > 0 && op.args[i-1].optional && !arg.optional {
				return nil, fmt.Errorf("%s: required argument %q follows an optional one", label, arg.name)
			}
		}
		out = append(out, op)
	}
	return out, nil
}

func bodyArguments(body reflect.Type) ([]argument, error) {
	var out []argument
	for i := range body.NumField() {
		field := body.Field(i)
		if field.Tag.Get("sdk") == "-" {
			continue
		}
		name, options, _ := strings.Cut(field.Tag.Get("json"), ",")
		if !snakeCase.MatchString(name) {
			return nil, fmt.Errorf("field %s needs a snake_case json name", field.Name)
		}
		if field.Type.Kind() != reflect.String {
			return nil, fmt.Errorf("field %s is a %s; the SDK generator only supports strings so far", field.Name, field.Type)
		}
		out = append(out, argument{name: name, body: true, optional: options == "omitempty"})
	}
	return out, nil
}
