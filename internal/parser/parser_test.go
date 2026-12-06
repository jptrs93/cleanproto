package parser

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jptrs93/cleanproto/internal/ir"
)

func parseTestProto(t *testing.T, protoSource string) error {
	t.Helper()
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "demo.proto")
	if err := os.WriteFile(protoPath, []byte(protoSource), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}
	optionsPath := filepath.Join(dir, "options.proto")
	if err := os.WriteFile(optionsPath, []byte(optionsProtoSource), 0o644); err != nil {
		t.Fatalf("write options proto: %v", err)
	}
	p := Parser{ImportPaths: []string{dir}}
	_, err := p.Parse(context.Background(), []string{"demo.proto"})
	return err
}

func TestParseGoValueFromFieldOptions(t *testing.T) {
	const protoSource = `syntax = "proto3";

package demo;

import "options.proto";

option go_package = "demo";

message Child {
  int32 count = 1;
}

message Parent {
  Child child = 1 [(cp.go_value) = true];
}
`

	dir := t.TempDir()
	protoPath := filepath.Join(dir, "demo.proto")
	if err := os.WriteFile(protoPath, []byte(protoSource), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}
	optionsPath := filepath.Join(dir, "options.proto")
	if err := os.WriteFile(optionsPath, []byte(optionsProtoSource), 0o644); err != nil {
		t.Fatalf("write options proto: %v", err)
	}

	p := Parser{ImportPaths: []string{dir}}
	files, err := p.Parse(context.Background(), []string{"demo.proto"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	field := files[0].Messages[1].Fields[0]
	if !field.GoValue {
		t.Fatalf("expected cp.go_value to set ir.Field.GoValue")
	}
}

func TestParseGoTypePackageLocalCustomType(t *testing.T) {
	const protoSource = `syntax = "proto3";

package demo;

import "options.proto";

option go_package = "demo";

message Parent {
  int32 status = 1 [(cp.go_type) = "StatusCode"];
}
`

	dir := t.TempDir()
	protoPath := filepath.Join(dir, "demo.proto")
	if err := os.WriteFile(protoPath, []byte(protoSource), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}
	optionsPath := filepath.Join(dir, "options.proto")
	if err := os.WriteFile(optionsPath, []byte(optionsProtoSource), 0o644); err != nil {
		t.Fatalf("write options proto: %v", err)
	}

	p := Parser{ImportPaths: []string{dir}}
	files, err := p.Parse(context.Background(), []string{"demo.proto"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	field := files[0].Messages[0].Fields[0]
	if field.GoType != "StatusCode" {
		t.Fatalf("expected package-local cp.go_type to be preserved, got %q", field.GoType)
	}
}

func TestParseRejectsQualifiedCustomGoType(t *testing.T) {
	const protoSource = `syntax = "proto3";

package demo;

import "options.proto";

option go_package = "demo";

message Parent {
  int32 status = 1 [(cp.go_type) = "otherpkg.StatusCode"];
}
`

	err := parseTestProto(t, protoSource)
	if err == nil || !strings.Contains(err.Error(), `unsupported cp.go_type "otherpkg.StatusCode"`) {
		t.Fatalf("expected qualified cp.go_type validation error, got %v", err)
	}
}

func TestParseRejectsInvalidGoValueUsage(t *testing.T) {
	cases := []struct {
		name  string
		field string
	}{
		{name: "Scalar", field: `int32 count = 1 [(cp.go_value) = true];`},
		{name: "Repeated", field: `repeated Child child = 1 [(cp.go_value) = true];`},
		{name: "Map", field: `map<string, Child> child = 1 [(cp.go_value) = true];`},
		{name: "GoType", field: `Child child = 1 [(cp.go_type) = "time.Time", (cp.go_value) = true];`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			imports := "import \"options.proto\";\n"
			protoSource := `syntax = "proto3";

package demo;

` + imports + `
option go_package = "demo";

message Child {
  int32 count = 1;
}

message Parent {
  ` + tc.field + `
}
`
			err := parseTestProto(t, protoSource)
			if err == nil || !strings.Contains(err.Error(), "cp.go_value only applies to singular non-native message fields") {
				t.Fatalf("expected cp.go_value validation error, got %v", err)
			}
		})
	}
}

func TestParseCompressionFromMethodOptions(t *testing.T) {
	const protoSource = `syntax = "proto3";

package demo;

import "options.proto";

option go_package = "demo";

service DemoService {
	 rpc GetAutoV1(cp.Empty) returns (cp.Empty);
	 rpc GetAlwaysV1(cp.Empty) returns (cp.Empty) {
	   option (cp.compression) = COMPRESSION_MODE_ALWAYS;
	 }
	 rpc GetNeverV1(cp.Empty) returns (cp.Empty) {
	   option (cp.compression) = COMPRESSION_MODE_NEVER;
	 }
}
`

	dir := t.TempDir()
	protoPath := filepath.Join(dir, "demo.proto")
	if err := os.WriteFile(protoPath, []byte(protoSource), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}
	optionsPath := filepath.Join(dir, "options.proto")
	if err := os.WriteFile(optionsPath, []byte(optionsProtoSource), 0o644); err != nil {
		t.Fatalf("write options proto: %v", err)
	}

	p := Parser{ImportPaths: []string{dir}}
	files, err := p.Parse(context.Background(), []string{"demo.proto"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if len(files[0].Services) != 1 {
		t.Fatalf("expected 1 service, got %d", len(files[0].Services))
	}
	methods := files[0].Services[0].Methods
	if len(methods) != 3 {
		t.Fatalf("expected 3 methods, got %d", len(methods))
	}

	if methods[0].CompressionMode != 0 {
		t.Fatalf("expected auto compression mode, got %d", methods[0].CompressionMode)
	}
	if methods[1].CompressionMode != 1 {
		t.Fatalf("expected always compression mode, got %d", methods[1].CompressionMode)
	}
	if methods[2].CompressionMode != 2 {
		t.Fatalf("expected never compression mode, got %d", methods[2].CompressionMode)
	}
}

func TestParseURLFromMethodOptions(t *testing.T) {
	const protoSource = `syntax = "proto3";

package demo;

import "options.proto";

option go_package = "demo";

service DemoService {
	 rpc GetBooksV1(cp.Empty) returns (cp.Empty) {
	   option (cp.url) = "/v1/library/books";
	 }
}
`

	dir := t.TempDir()
	protoPath := filepath.Join(dir, "demo.proto")
	if err := os.WriteFile(protoPath, []byte(protoSource), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}
	optionsPath := filepath.Join(dir, "options.proto")
	if err := os.WriteFile(optionsPath, []byte(optionsProtoSource), 0o644); err != nil {
		t.Fatalf("write options proto: %v", err)
	}

	p := Parser{ImportPaths: []string{dir}}
	files, err := p.Parse(context.Background(), []string{"demo.proto"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	methods := files[0].Services[0].Methods
	if methods[0].URL != "/v1/library/books" {
		t.Fatalf("expected URL override, got %q", methods[0].URL)
	}
}

func TestParseMultipartResponseFromMethodOptions(t *testing.T) {
	const protoSource = `syntax = "proto3";

package demo;

import "options.proto";

option go_package = "demo";

message Head {
  string id = 1;
}

message Body {
  bytes blob = 1;
}

message HeadBodyRes {
  Head head = 1;
  Body body = 2;
}

service DemoService {
	 rpc GetPlainV1(cp.Empty) returns (HeadBodyRes);
	 rpc GetPartsV1(cp.Empty) returns (HeadBodyRes) {
	   option (cp.multipart_response) = true;
	   option (cp.compression) = COMPRESSION_MODE_NEVER;
	 }
}
`

	dir := t.TempDir()
	protoPath := filepath.Join(dir, "demo.proto")
	if err := os.WriteFile(protoPath, []byte(protoSource), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}
	optionsPath := filepath.Join(dir, "options.proto")
	if err := os.WriteFile(optionsPath, []byte(optionsProtoSource), 0o644); err != nil {
		t.Fatalf("write options proto: %v", err)
	}

	p := Parser{ImportPaths: []string{dir}}
	files, err := p.Parse(context.Background(), []string{"demo.proto"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	methods := files[0].Services[0].Methods
	if len(methods) != 2 {
		t.Fatalf("expected 2 methods, got %d", len(methods))
	}
	if methods[0].MultipartResponse {
		t.Fatalf("expected GetPlainV1 to default to non-multipart")
	}
	if !methods[1].MultipartResponse {
		t.Fatalf("expected GetPartsV1 to be multipart")
	}
}

func TestParseHttpMethodFromMethodOptions(t *testing.T) {
	const protoSource = `syntax = "proto3";

package demo;

import "options.proto";

option go_package = "demo";

service DemoService {
	 rpc Static(cp.Empty) returns (cp.Empty) {
	   option (cp.go_custom) = true;
	   option (cp.url) = "/";
	   option (cp.http_method) = HTTP_METHOD_ANY;
	 }
	 rpc Rill(cp.Empty) returns (cp.Empty) {
	   option (cp.go_custom) = true;
	   option (cp.url) = "/rill/{path...}";
	   option (cp.http_method) = HTTP_METHOD_ANY;
	 }
	 rpc Books(cp.Empty) returns (cp.Empty) {
	   option (cp.http_method) = HTTP_METHOD_DELETE;
	 }
}
`

	dir := t.TempDir()
	protoPath := filepath.Join(dir, "demo.proto")
	if err := os.WriteFile(protoPath, []byte(protoSource), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}
	optionsPath := filepath.Join(dir, "options.proto")
	if err := os.WriteFile(optionsPath, []byte(optionsProtoSource), 0o644); err != nil {
		t.Fatalf("write options proto: %v", err)
	}

	p := Parser{ImportPaths: []string{dir}}
	files, err := p.Parse(context.Background(), []string{"demo.proto"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	methods := files[0].Services[0].Methods
	if methods[1].HTTPMethod != ir.HTTPMethodAny {
		t.Fatalf("expected HTTP_METHOD_ANY, got %v", methods[1].HTTPMethod)
	}
	route, err := methods[1].Route()
	if err != nil {
		t.Fatalf("Route: %v", err)
	}
	if route.Pattern() != "/rill/{path...}" || !route.Wildcard {
		t.Fatalf("unexpected route %+v", route)
	}
	route, err = methods[2].Route()
	if err != nil {
		t.Fatalf("Route: %v", err)
	}
	if route.Pattern() != "DELETE /books" {
		t.Fatalf("unexpected route %+v", route)
	}
}

func TestParseRejectsRouteMisuse(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "verbless name",
			body: `rpc Rill(cp.Empty) returns (cp.Empty);`,
			want: "cp.http_method",
		},
		{
			name: "wildcard without custom",
			body: `rpc GetThingV1(cp.Empty) returns (cp.Empty) { option (cp.url) = "/v1/thing/{id}"; }`,
			want: "requires cp.go_custom",
		},
		{
			name: "any with body",
			body: `rpc Rill(Req) returns (cp.Empty) { option (cp.go_custom) = true; option (cp.url) = "/rill/{path...}"; option (cp.http_method) = HTTP_METHOD_ANY; }`,
			want: "requires cp.Empty input",
		},
		{
			name: "conflicting patterns",
			body: `rpc Get(cp.Empty) returns (cp.Empty) { option (cp.go_custom) = true; }
	 rpc Rill(cp.Empty) returns (cp.Empty) { option (cp.go_custom) = true; option (cp.url) = "/rill/{path...}"; option (cp.http_method) = HTTP_METHOD_ANY; }`,
			want: "conflicts with pattern \"GET /\"",
		},
		{
			name: "invalid pattern",
			body: `rpc GetThingV1(cp.Empty) returns (cp.Empty) { option (cp.go_custom) = true; option (cp.url) = "/v1/thing/{"; }`,
			want: "rpc GetThingV1",
		},
		{
			name: "bad enum value",
			body: `rpc GetThingV1(cp.Empty) returns (cp.Empty) { option (cp.http_method) = 9; }`,
			want: "",
		},
	}
	for _, tc := range tests {
		protoSource := `syntax = "proto3";

package demo;

import "options.proto";

option go_package = "demo";

message Req {
  string id = 1;
}

service DemoService {
	 ` + tc.body + `
}
`
		err := parseTestProto(t, protoSource)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: error = %v, want containing %q", tc.name, err, tc.want)
		}
	}
}

func TestParseNativeNumberTypesOn64BitKinds(t *testing.T) {
	for _, kind := range []string{"uint64", "sint64", "fixed64", "sfixed64"} {
		src := `syntax = "proto3";
package demo;
import "options.proto";
option go_package = "demo";
message Wide {
  ` + kind + ` number = 1 [(cp.js_type) = "number", (cp.ts_type) = "number"];
  ` + kind + ` big = 2 [(cp.js_type) = "bigint", (cp.ts_type) = "bigint"];
  repeated ` + kind + ` numbers = 3 [(cp.js_type) = "number", (cp.ts_type) = "number"];
}
`
		if err := parseTestProto(t, src); err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
	}
	for _, field := range []string{
		`uint64 value = 1 [(cp.js_type) = "Date"];`,
		`uint64 value = 1 [(cp.ts_type) = "Date"];`,
		`uint64 value = 1 [(cp.js_type) = "LocalDate"];`,
		`uint32 value = 1 [(cp.js_type) = "number"];`,
	} {
		src := `syntax = "proto3";
package demo;
import "options.proto";
option go_package = "demo";
message Wide {
  ` + field + `
}
`
		err := parseTestProto(t, src)
		if err == nil || !strings.Contains(err.Error(), "unsupported cp.") {
			t.Fatalf("%s: expected unsupported native type error, got %v", field, err)
		}
	}
}

func TestParseGoUnvalidatedFromMethodOptions(t *testing.T) {
	const protoSource = `syntax = "proto3";

package demo;

import "options.proto";

option go_package = "demo";

message Req {
  string id = 1;
}

service DemoService {
	 rpc PostPlainV1(Req) returns (cp.Empty);
	 rpc PostUncheckedV1(Req) returns (cp.Empty) {
	   option (cp.go_unvalidated) = true;
	 }
	 rpc PostCustomV1(Req) returns (cp.Empty) {
	   option (cp.go_custom) = true;
	   option (cp.go_unvalidated) = false;
	 }
}
`

	dir := t.TempDir()
	protoPath := filepath.Join(dir, "demo.proto")
	if err := os.WriteFile(protoPath, []byte(protoSource), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}
	optionsPath := filepath.Join(dir, "options.proto")
	if err := os.WriteFile(optionsPath, []byte(optionsProtoSource), 0o644); err != nil {
		t.Fatalf("write options proto: %v", err)
	}

	p := Parser{ImportPaths: []string{dir}}
	files, err := p.Parse(context.Background(), []string{"demo.proto"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	methods := files[0].Services[0].Methods
	if len(methods) != 3 {
		t.Fatalf("expected 3 methods, got %d", len(methods))
	}
	if methods[0].GoUnvalidated {
		t.Fatalf("expected PostPlainV1 to default to a validated request")
	}
	if !methods[1].GoUnvalidated {
		t.Fatalf("expected PostUncheckedV1 to be unvalidated")
	}
	if methods[2].GoUnvalidated || !methods[2].GoCustom {
		t.Fatalf("expected PostCustomV1 to be custom and validated, got %+v", methods[2])
	}
}
