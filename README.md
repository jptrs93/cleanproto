# cleanproto

A minimal proto3 generator that generates clean, fast, readable code, supporting natural native types for things like timestamps.

Currently supports Go, JavaScript, and TypeScript.

Go models use `Maybe[T]` for explicit presence, value slices/maps for messages, and named pointer-based choice structs for oneofs; JavaScript and TypeScript represent a oneof as a nested object holding the one selected alternative. This changes the generated Go API; see [the mapping and migration guide](MIGRATION.md) for the Go, JS, and TS oneof shapes.

| Language | Models | Client stubs | Server stubs | Server-streaming RPC | Client-streaming RPC | Bidi-streaming RPC |
| --- | --- | --- | --- | --- | --- | --- |
| Go | Yes | Yes | Yes | Yes | Yes | Yes |
| JavaScript | Yes | Yes | No | Yes (client) | Yes (client) | Yes (client) |
| TypeScript | Yes | Yes | No | No | Yes (client) | Yes (client) |

## Install
```
 go install github.com/jptrs93/cleanproto/cmd/cleanproto@v1.25.0
```

## Usage
```
cleanproto -proto_path ../protos -go.out ./apigen/go -js.out ./apigen/js -ts.out ./apigen/ts example.proto
```

| Option | Required | Description | Default |
| --- | --- | --- | --- |
| `-proto_path <dir>` | No | Proto import path. Repeatable. | `.` |
| `-go.out <dir>` | One of `-go.out`, `-js.out`, `-ts.out` is required | Output directory for generated Go files. | none |
| `-go.jsontags <style>` | No | Go JSON tags style. Supported: `snake`. | none |
| `-go.ctxtype <type>` | No | Go server auth context type for handler interface, verifyAuth return, post-auth middleware, and audit callback when server stubs are generated. | `context.Context` |
| `-go.client` | No | Generate Go client stubs in `client.gen.go` using `<ServiceBase>Capi` names, e.g. `LibraryService` -> `LibraryCapi`. | `false` |
| `-go.server` | No | Generate Go server mux stubs in `mux.gen.go` when services exist. Set `-go.server=false` for client-only/model-only Go output. | `true` |
| `-go.json` | No | Generated Go mux also speaks JSON, chosen per request from `Content-Type` and `Accept`. Unary RPCs only. Requires `-go.server`, and implies `-go.jsontags snake` when no style is set. | `false` |
| `-js.out <dir>` | One of `-go.out`, `-js.out`, `-ts.out` is required | Output directory for generated JavaScript files. | none |
| `-ts.out <dir>` | One of `-go.out`, `-js.out`, `-ts.out` is required | Output directory for generated TypeScript files. | none |

Positional args: one or more `.proto` files to generate.

> [!IMPORTANT]
> Go, JavaScript, and TypeScript output are self-contained for protobuf wire encoding. Go emits a `util.gen.go`, JS emits a `runtime.js`, and TS emits a `runtime.ts` (minimal protobuf readers/writers) alongside `model.*`, with no external protobuf runtime dependency.

### Native type support

`cleanproto` provides options so you can direct it to generate more natural native types for certain field types. This doesn't change the on-wire byte representation, but conversion to the native type gets baked into the generated decode/encode functions. For example.

```protobuf
   google.protobuf.Timestamp timestamp = 1 [(cp.js_type) = "Date", (cp.go_type) = "time.Time"];
```

This generates `Date` in JavaScript and `Maybe[time.Time]` in Go, preserving the protobuf message's presence.

#### Go

| Native type option | Supported wire types |
| --- | --- |
| `cp.go_type = "time.Time"` | `google.protobuf.Timestamp`, `int32`, `int64` |
| `cp.go_type = "time.Duration"` | `google.protobuf.Duration`, `int32`, `int64` |
| `cp.go_type = "github.com/google/uuid.UUID"` | `bytes` |
| `cp.go_type = "StatusCode"` | package-local custom Go types for primitive scalar and `bytes` fields; generated encode/decode casts through the field's normal Go wire type |

#### JavaScript

| Native type option | Supported wire types |
| --- | --- |
| `cp.js_type = "Date"` | `google.protobuf.Timestamp`, `int32`, `int64` |
| `cp.js_type = "number"` | `int32`, `int64`, `uint64`, `sint64`, `fixed64`, `sfixed64`, `google.protobuf.Timestamp`, `google.protobuf.Duration` |
| `cp.js_type = "bigint"` | `int32`, `int64`, `uint64`, `sint64`, `fixed64`, `sfixed64`, `google.protobuf.Timestamp`, `google.protobuf.Duration` |

#### TypeScript

| Native type option | Supported wire types |
| --- | --- |
| `cp.ts_type = "Date"` | `google.protobuf.Timestamp`, `int32`, `int64` |
| `cp.ts_type = "number"` | `int32`, `int64`, `uint64`, `sint64`, `fixed64`, `sfixed64`, `google.protobuf.Timestamp`, `google.protobuf.Duration` |
| `cp.ts_type = "bigint"` | `int32`, `int64`, `uint64`, `sint64`, `fixed64`, `sfixed64`, `google.protobuf.Timestamp`, `google.protobuf.Duration` |

> [!NOTE]
> Native type conversion is standardized and may lose precision when the proto wire type is less precise than the selected native type. For example, if the native JavaScript type is `Date` but the wire type is `int32`, then values are converted to and from epoch seconds to fit `int32` precision. With `int64`, `Date`/`time.Time` values are converted to and from epoch milliseconds.
>
> A 64-bit integer field (`int64`, `uint64`, `sint64`, `fixed64`, `sfixed64`, including repeated fields and map values) is a `bigint` in JavaScript and TypeScript unless `cp.js_type = "number"` or `cp.ts_type = "number"` is set. A field represented as a `number` is guarded by `Number.MAX_SAFE_INTEGER`: encoding throws when the value is outside the safe integer range, and decoding throws when the wire value does not fit, instead of silently losing precision. Map values take no option and stay `bigint`.

### Additional options

| Option | Effect |
| --- | --- |
| `cp.go_value = true` | Represent a singular message as a value, materializing absent input as its zero value. |
| `cp.go_slice_ptr = true` | Use pointer elements for repeated messages; the default is `[]T`. |
| `(buf.validate.oneof).required = true` | Generate a mandatory choice value and validate exactly one selected alternative. |
| `cp.go_encode = false` | Keep the field in generated Go models, but skip writing it during Go encoding. |
| `cp.go_ignore = true` | Omit the field completely from generated Go models and their encode/decoding. |
| `cp.js_encode = false` | Keep the field in generated JavaScript models, but skip writing it during JS encoding. |
| `cp.js_ignore = true` | Omit the field completely from generated JavaScript models and their encode/decoding. |
| `cp.ts_encode = false` | Keep the field in generated TypeScript models, but skip writing it during TS encoding. |
| `cp.ts_ignore = true` | Omit the field completely from generated TypeScript models and their encode/decoding. |
| `cp.json_ignore = true` | Keep the field in generated Go models but force a `json:"-"` struct tag so it is omitted by JSON marshalling. |
| `cp.compression = COMPRESSION_MODE_ALWAYS` | Always attempt gzip response compression for this RPC when the client accepts it, even if global `MinSize` would skip it. For server-streaming RPCs, this is the only mode that enables gzip. |
| `cp.compression = COMPRESSION_MODE_NEVER` | Never gzip responses for this RPC. When omitted, the default is `COMPRESSION_MODE_AUTO`, which uses the global mux compression config. |
| `cp.multipart_response = true` | Send the response message's fields as a sequence of independently decodable parts, one frame each, flushed after each, so the first part reaches the client before the later ones are computed. See [Multipart responses](#multipart-responses). |
| `cp.go_unvalidated = true` | Hand the decoded request of this RPC to the Go handler without running its generated `Validate()`. The handler is then responsible for validating the request. |



## Example (models only)

Proto (`audit.proto`):

```proto
syntax = "proto3";

package demo;

import "options.proto";
import "google/protobuf/duration.proto";
import "google/protobuf/timestamp.proto";

option go_package = "demo";

message AuditEvent {
  int64 occurred_at = 1 [(cp.go_type) = "time.Time"];
  google.protobuf.Duration timeout = 2 [(cp.go_type) = "time.Duration", (cp.js_type) = "bigint", (cp.ts_type) = "number"];
  bytes request_id = 3 [(cp.go_type) = "github.com/google/uuid.UUID"];
  int64 actor_id = 4 [(cp.js_type) = "bigint"];
  google.protobuf.Timestamp synced_at = 5 [(cp.js_type) = "number"];
}
```

Generate:

```bash
cleanproto \
  -go.out ./gen/go \
  -js.out ./gen/js \
  -ts.out ./gen/ts \
  audit.proto
```

<details>
<summary>Show Go model and usage</summary>

```go
type AuditEvent struct {
    OccurredAt time.Time
    Timeout    Maybe[time.Duration]
    RequestID  uuid.UUID
    ActorID    int64
    SyncedAt   Maybe[time.Time]
    // Private unknown-field storage omitted.
}

m := AuditEvent{Timeout: Maybe[time.Duration]{Value: 0, Present: true}}
b, err := m.EncodeChecked()
// Handle err, then send b. DecodeAuditEvent(b) restores Timeout as present.
```

Generated codecs retain unknown fields, preserve present zero values, and expose
`Validate`, `EncodeChecked`, and the panicking convenience method `Encode`.
See [the complete Go mapping](MIGRATION.md) for presence and choice semantics.

</details>

<details>
<summary>Show JavaScript output</summary>

```js
/**
 * @typedef {Object} AuditEvent
 * @property {bigint} occurredAt
 * @property {bigint} timeout
 * @property {Uint8Array} requestId
 * @property {bigint} actorId
 * @property {number} syncedAt
 */
/**
 * @typedef {Object} ApiErr
 * @property {number} code
 * @property {string} displayErr
 * @property {string} internalErr
 */
import { Reader, Writer } from './runtime.js';

export function writeAuditEvent(message, writer) {
    if (message.occurredAt !== undefined && message.occurredAt !== null && message.occurredAt !== 0n) {
        writer.uint32(tag(1, WIRE.VARINT)).int64(message.occurredAt.toString());
    }
    if (message.timeout !== undefined && message.timeout !== null && message.timeout !== 0n) {
        writer.uint32(tag(2, WIRE.LDELIM)).fork();
        writeDurationFromBigInt(message.timeout, writer);
        writer.ldelim();
    }
    if (message.requestId && message.requestId.length > 0) {
        writer.uint32(tag(3, WIRE.LDELIM)).bytes(message.requestId);
    }
    if (message.actorId !== undefined && message.actorId !== null && message.actorId !== 0n) {
        writer.uint32(tag(4, WIRE.VARINT)).int64(message.actorId.toString());
    }
    if (message.syncedAt !== undefined && message.syncedAt !== null && message.syncedAt !== 0) {
        writer.uint32(tag(5, WIRE.LDELIM)).fork();
        writeTimestampFromMillis(message.syncedAt, writer);
        writer.ldelim();
    }
}

export function encodeAuditEvent(message) {
    const writer = Writer.create();
    writeAuditEvent(message, writer);
    return writer.finish();
}

function decodeAuditEventMessage(reader, length) {
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = {occurredAt: 0n, timeout: 0n, requestId: new Uint8Array(0), actorId: 0n, syncedAt: 0 };
    while (reader.pos < end) {
        const tag = reader.uint32();
        switch (tag >>> 3) {
            case 1: {
                message.occurredAt = readInt64BigInt(reader, "int64");
                break;
            }
            case 2: {
                message.timeout = decodeDurationBigIntMessage(reader, reader.uint32());
                break;
            }
            case 3: {
                message.requestId = reader.bytes();
                break;
            }
            case 4: {
                message.actorId = readInt64BigInt(reader, "int64");
                break;
            }
            case 5: {
                message.syncedAt = decodeTimestampMillisMessage(reader, reader.uint32());
                break;
            }
            default:
                reader.skipType(tag & 7);
        }
    }
    return message;
}

export function decodeAuditEvent(buffer) {
    const reader = Reader.create(new Uint8Array(buffer));
    return decodeAuditEventMessage(reader);
}

```

</details>

<details>
<summary>Show TypeScript output</summary>

```ts
import { Reader, Writer } from './runtime';
import type { Reader as PBReader, Writer as PBWriter } from './runtime';

export interface AuditEvent {
  occurredAt: bigint;
  timeout: number;
  requestId: Uint8Array;
  actorId: bigint;
  syncedAt: Date;
}
export interface ApiErr {
  code: number;
  displayErr: string;
  internalErr: string;
}

export function writeAuditEvent(message: AuditEvent, writer: Writer): void {
  if (message.occurredAt !== undefined && message.occurredAt !== null && message.occurredAt !== 0n) {
    writer.uint32(tag(1, WIRE.VARINT)).int64(message.occurredAt.toString());
  }
  if (message.timeout !== undefined && message.timeout !== null) {
    writer.uint32(tag(2, WIRE.LDELIM)).fork();
    writeDuration(message.timeout, writer);
    writer.ldelim();
  }
  if (message.requestId && message.requestId.length > 0) {
    writer.uint32(tag(3, WIRE.LDELIM)).bytes(message.requestId);
  }
  if (message.actorId !== undefined && message.actorId !== null && message.actorId !== 0n) {
    writer.uint32(tag(4, WIRE.VARINT)).int64(message.actorId.toString());
  }
  if (message.syncedAt !== undefined && message.syncedAt !== null) {
    writer.uint32(tag(5, WIRE.LDELIM)).fork();
    writeTimestamp(message.syncedAt, writer);
    writer.ldelim();
  }
}

export function encodeAuditEvent(message: AuditEvent): Uint8Array {
  const writer = Writer.create();
  writeAuditEvent(message, writer);
  return writer.finish();
}

function decodeAuditEventMessage(reader: Reader, length?: number): AuditEvent {
  const end = length === undefined ? reader.len : reader.pos + length;
  const message: AuditEvent = {occurredAt: 0n, timeout: 0, requestId: new Uint8Array(0), actorId: 0n, syncedAt: new Date(0) };
  while (reader.pos < end) {
    const tag = reader.uint32();
    switch (tag >>> 3) {
      case 1: {
        message.occurredAt = readInt64BigInt(reader, "int64");
        break;
      }
      case 2: {
        message.timeout = decodeDurationMessage(reader, reader.uint32());
        break;
      }
      case 3: {
        message.requestId = reader.bytes();
        break;
      }
      case 4: {
        message.actorId = readInt64BigInt(reader, "int64");
        break;
      }
      case 5: {
        message.syncedAt = decodeTimestampMessage(reader, reader.uint32());
        break;
      }
      default:
        reader.skipType(tag & 7);
    }
  }
  return message;
}

export function decodeAuditEvent(buffer: ArrayBuffer): AuditEvent {
  const reader = Reader.create(new Uint8Array(buffer));
  return decodeAuditEventMessage(reader);
}

```

</details>

## Example (server stubs)

`cleanproto` also generates Go server stubs and JavaScript client calling code when your proto includes a `service`.

Proto (`example/library.proto`):

```proto
syntax = "proto3";

package example;

import "options.proto";

option go_package = "example";

message Book {
  string id = 1;
  string title = 2;
  string author = 3;
}

message Library {
  string id = 1;
  string name = 2;
  repeated Book books = 3;
}

message GetBookReq {
  string id = 1;
}

message CheckoutBookReq {
  string library_id = 1;
  string book_id = 2;
}

service LibraryService {
  rpc GetLibraryV1(cp.Empty) returns (Library);
  rpc GetLibraryBookV1(GetBookReq) returns (Book);
  rpc PostLibraryBook_CheckoutV1(CheckoutBookReq) returns (cp.Empty);
}
```

- HTTP verb mapping comes from the RPC name prefix: `Get`, `Post`, `Put`, `Patch`, and `Delete` map to `GET`, `POST`, `PUT`, `PATCH`, and `DELETE`.
- A trailing `V1` becomes the `/v1` URL prefix.
- The first CamelCase segment after the verb becomes slash-separated path parts, so `GetLibraryBookV1` maps to `/v1/library/book`.
- Additional `_`-separated suffix segments become kebab-case suffixes, so `PostLibraryBook_CheckoutV1` maps to `/v1/library/book-checkout`.
- `cp.url` replaces the derived path, and `cp.http_method` replaces the derived verb (or, with `HTTP_METHOD_ANY`, drops it). See [Custom routes and wildcards](#custom-routes-and-wildcards).

Generate:

```bash
cleanproto \
  -go.out ./gen/go \
  -js.out ./gen/js \
  example/library.proto
```

This writes `model.gen.go`, `encode.gen.go`, `mux.gen.go`, `mux_util.gen.go`, and `util.gen.go` for Go, plus `model.js` and `capi.js` for JavaScript. The checked-in example outputs in this repo live under `example/testdata/gen`.

<details>
<summary>Show Go mux output</summary>

```go
package example

import (
    "context"
    "net/http"
)

type HandlerFunc = func(context.Context, http.ResponseWriter, *http.Request)
type MiddlewareFunc func(next HandlerFunc) HandlerFunc

type VerifyAuthFunc func(context.Context, http.ResponseWriter, *http.Request, AccessPolicy) (context.Context, error)

type PostAuthHandlerFunc func(context.Context, http.ResponseWriter, *http.Request)
type PostAuthMiddlewareFunc func(next PostAuthHandlerFunc) PostAuthHandlerFunc

type AuditFunc func(context.Context, string, error, any, any)

type MuxConfig struct {
    VerifyAuth          VerifyAuthFunc
    Audit               AuditFunc
    MaxRequestBodySize  *int
    Compression         *CompressionOptions
    Middlewares         []MiddlewareFunc
    PostAuthMiddlewares []PostAuthMiddlewareFunc
}

func ApplyMiddlewares(h HandlerFunc, middlewares ...MiddlewareFunc) http.HandlerFunc {
    for _, m := range middlewares {
        h = m(h)
    }
    return func(w http.ResponseWriter, r *http.Request) {
        h(r.Context(), w, r)
    }
}

func ApplyPostAuthMiddlewares(h PostAuthHandlerFunc, middlewares ...PostAuthMiddlewareFunc) PostAuthHandlerFunc {
    for _, m := range middlewares {
        h = m(h)
    }
    return h
}

type ServerHandler interface {
    GetLibraryV1(context.Context) (*Library, error)
    GetLibraryBookV1(context.Context, *GetBookReq) (*Book, error)
    PostLibraryBookCheckoutV1(context.Context, *CheckoutBookReq) error
}

func CreateMux(h ServerHandler, config *MuxConfig) *http.ServeMux {
    if config == nil {
        config = &MuxConfig{}
    }
    verifyAuth := config.VerifyAuth
    if verifyAuth == nil {
        verifyAuth = func(ctx context.Context, _ http.ResponseWriter, _ *http.Request, _ AccessPolicy) (context.Context, error) {
            return ctx, nil
        }
    }
    m := http.NewServeMux()
    postAuthHandlerGetLibraryV1 := ApplyPostAuthMiddlewares(func(authCtx context.Context, w http.ResponseWriter, r *http.Request) {
        res, err := h.GetLibraryV1(authCtx)
        Respond(authCtx, r, w, res, err)
    }, config.PostAuthMiddlewares...)
    routeHandlerGetLibraryV1 := ApplyMiddlewares(func(ctx context.Context, w http.ResponseWriter, r *http.Request) {
        authCtx, err := verifyAuth(ctx, w, r, AccessPolicy{})
        if err != nil {
            HandleReqErr(ctx, err, r, w)
            return
        }
        postAuthHandlerGetLibraryV1(authCtx, w, r)
    }, config.Middlewares...)
    m.HandleFunc("GET /v1/library", func(w http.ResponseWriter, r *http.Request) {
        w = WrapResponseCompression(w, r, config.Compression, compressionModeAuto, false)
        defer CloseResponseCompression(r.Context(), w)
        routeHandlerGetLibraryV1(w, r)
    })
    postAuthHandlerGetLibraryBookV1 := ApplyPostAuthMiddlewares(func(authCtx context.Context, w http.ResponseWriter, r *http.Request) {
        req, err := decodeWithMaxBodySize(r, config.MaxRequestBodySize, DecodeGetBookReq)
        if err != nil {
            HandleReqErr(authCtx, err, r, w)
            return
        }
        res, err := h.GetLibraryBookV1(authCtx, req)
        Respond(authCtx, r, w, res, err)
    }, config.PostAuthMiddlewares...)
    routeHandlerGetLibraryBookV1 := ApplyMiddlewares(func(ctx context.Context, w http.ResponseWriter, r *http.Request) {
        authCtx, err := verifyAuth(ctx, w, r, AccessPolicy{})
        if err != nil {
            HandleReqErr(ctx, err, r, w)
            return
        }
        postAuthHandlerGetLibraryBookV1(authCtx, w, r)
    }, config.Middlewares...)
    m.HandleFunc("GET /v1/library/book", func(w http.ResponseWriter, r *http.Request) {
        w = WrapResponseCompression(w, r, config.Compression, compressionModeAuto, false)
        defer CloseResponseCompression(r.Context(), w)
        routeHandlerGetLibraryBookV1(w, r)
    })
    postAuthHandlerPostLibraryBookCheckoutV1 := ApplyPostAuthMiddlewares(func(authCtx context.Context, w http.ResponseWriter, r *http.Request) {
        req, err := decodeWithMaxBodySize(r, config.MaxRequestBodySize, DecodeCheckoutBookReq)
        if err != nil {
            HandleReqErr(authCtx, err, r, w)
            return
        }
        err := h.PostLibraryBookCheckoutV1(authCtx, req)
        if err != nil {
            HandleReqErr(authCtx, err, r, w)
            return
        }
        w.WriteHeader(http.StatusNoContent)
    }, config.PostAuthMiddlewares...)
    routeHandlerPostLibraryBookCheckoutV1 := ApplyMiddlewares(func(ctx context.Context, w http.ResponseWriter, r *http.Request) {
        authCtx, err := verifyAuth(ctx, w, r, AccessPolicy{})
        if err != nil {
            HandleReqErr(ctx, err, r, w)
            return
        }
        postAuthHandlerPostLibraryBookCheckoutV1(authCtx, w, r)
    }, config.Middlewares...)
    m.HandleFunc("POST /v1/library/book-checkout", func(w http.ResponseWriter, r *http.Request) {
        w = WrapResponseCompression(w, r, config.Compression, compressionModeAuto, false)
        defer CloseResponseCompression(r.Context(), w)
        routeHandlerPostLibraryBookCheckoutV1(w, r)
    })
    return m
}
```

</details>

- To use the Go stubs, you just implement the generated handler interface and pass it to `CreateMux`.
- For a proto file with one service, the Go server surface remains `ServerHandler` and `CreateMux`; for multiple services, cleanproto generates one `<ServiceName>Handler` interface and one `Create<ServiceName>Mux` function per service.
- A minimal `main.go` can look like this:

```go
package main

import (
    "context"
    "log"
    "net/http"

    "your/module/gen/go/example"
)

type server struct{}

func (server) GetLibraryV1(context.Context) (*example.Library, error) {
    return &example.Library{Name: "City Library"}, nil
}

func (server) GetLibraryBookV1(_ context.Context, req *example.GetBookReq) (*example.Book, error) {
    return &example.Book{ID: req.ID, Title: "Example Book", Author: "A. Writer"}, nil
}

func (server) PostLibraryBookCheckoutV1(context.Context, *example.CheckoutBookReq) error {
    return nil
}

func main() {
    mux := example.CreateMux(server{}, nil)
    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

- `cp.Empty` from `options.proto` is the special empty message type; when used as a request or response it becomes no request body or no response body in the generated server/client surface.
- `cp.go_custom = true` switches a Go handler into custom mode so the generated interface method receives `*http.Request` and `http.ResponseWriter` directly, while still optionally decoding the protobuf request first. It is required for wildcard and `HTTP_METHOD_ANY` routes, see [Custom routes and wildcards](#custom-routes-and-wildcards).
- `cp.go_unvalidated = true` makes the generated Go mux pass the decoded request of that RPC to the handler without calling its generated `Validate()`, and the generated Go client send it without validating it. The handler is then responsible for validating the request. Responses are validated as usual, and the option applies to unary, `cp.go_custom`, streaming and multipart RPCs alike.
- `VerifyAuthFunc` now receives `http.ResponseWriter` in addition to the request and policy, so auth code can attach it to a custom auth context or perform lower-level HTTP integration when needed.
- `MuxConfig.PostAuthMiddlewares` runs after `VerifyAuthFunc` succeeds and receives the authenticated context type, making it a good place for user-scoped rate limits and other auth-aware transport hooks.
- Generated Go muxes can gzip responses through `MuxConfig.Compression`. `CompressionOptions.MinSize` defaults to disabled when omitted, and `CompressionOptions.Level` defaults to `gzip.DefaultCompression`.
- `cp.compression` on an RPC overrides the global decision: `COMPRESSION_MODE_ALWAYS` forces gzip when the client accepts it, `COMPRESSION_MODE_NEVER` disables it, and the default `COMPRESSION_MODE_AUTO` uses the global `MinSize` threshold for unary RPCs.
- Server-streaming RPCs only gzip when `cp.compression = COMPRESSION_MODE_ALWAYS`. Streaming `COMPRESSION_MODE_AUTO` behaves like disabled compression, `CompressionOptions.MinSize` is ignored once a compressed stream starts, and aborted compressed streams terminate without a final gzip trailer so clients can still detect a broken stream.

### Custom routes and wildcards

Every RPC becomes one `http.ServeMux` registration, `"<VERB> <path>"`, so a route is whatever ServeMux accepts. Two method options adjust the derived route:

- `cp.url` sets the path. It must start with `/` and may use ServeMux pattern syntax: `/v1/thing/{id}` (one segment), `/rill/{path...}` (the rest of the path), `/rill/` (subtree), `/v1/thing/{$}` (exact).
- `cp.http_method` sets the verb (`HTTP_METHOD_GET` … `HTTP_METHOD_DELETE`) or, with `HTTP_METHOD_ANY`, registers the path without one so every method reaches the handler. When it is set the RPC name need not start with a verb; the path then derives from the whole name unless `cp.url` is given.

```proto
service LibraryService {
  rpc Static(cp.Empty) returns (cp.Empty) {
    option (cp.go_custom) = true;
    option (cp.url) = "/";
    option (cp.http_method) = HTTP_METHOD_ANY;
  }
  rpc Rill(cp.Empty) returns (cp.Empty) {
    option (cp.go_custom) = true;
    option (cp.url) = "/rill/{path...}";
    option (cp.http_method) = HTTP_METHOD_ANY;
    option (cp.compression) = COMPRESSION_MODE_NEVER;
  }
}
```

```go
m.HandleFunc("/", ...)
m.HandleFunc("/rill/{path...}", ...)
```

Rules, all enforced when the contract is parsed:

- A route is a **wildcard** when its path has a `{name}` or `{name...}` segment or ends in `/` (a subtree, `/` itself included). Wildcard routes and `HTTP_METHOD_ANY` routes require `cp.go_custom = true`: the handler reads the match through `r.PathValue("name")` or `r.URL.Path`. `HTTP_METHOD_ANY` also requires `cp.Empty` input.
- Wildcard routes get no Go, JS, or TS client method, since nothing typed can call them.
- An RPC whose name has no verb prefix and no `cp.http_method` is an error rather than a silently dropped route.
- Every service's patterns are registered into a scratch `http.ServeMux` at generation time, so an invalid pattern or a conflict between two RPCs fails generation with ServeMux's own message instead of panicking when the server starts. ServeMux precedence applies: `GET /v1/healthz` beats `/`, and `/rill/{path...}` beats `/`, but `/rill/{path...}` conflicts with `GET /` because each is more specific on a different axis, so a catch-all that must coexist with an `ANY` wildcard has to be `ANY` itself.

### JSON request and response bodies

`-go.json` makes the generated Go mux speak JSON in addition to protobuf. Nothing else changes: routes, validation, auth, audit, and compression are untouched, and the generated Go/JS/TS clients still send and receive protobuf only. Without the flag the generated output is byte-for-byte what it was before, and `encoding/json` is not imported.

Negotiation is per request, and the two directions are independent:

- Request body is parsed as JSON when `Content-Type` is `application/json` (or any `+json` suffix type), and as protobuf otherwise.
- Response body is JSON when `Accept` lists `application/json` (or a `+json` type), and protobuf otherwise. A wildcard `Accept: */*` gets protobuf, so existing clients are unaffected.

So a caller may POST protobuf and ask for JSON back, or the reverse.

```
curl -H 'Content-Type: application/json' -H 'Accept: application/json' \
     -d '{"id":"abc"}' https://host/v1/library/book
```

Details worth knowing:

- **Unary only.** Client-, server-, and bidirectional-streaming RPCs stay uvarint-length-prefixed protobuf regardless of headers, and a mid-stream failure reports as protobuf.
- **Error bodies follow `Accept` too.** A JSON caller gets `ApiErr` as JSON with the same status code.
- **`cp.go_encode = false` implies no JSON either.** Under `-go.json` such a field is tagged `json:"-"`, so a field deliberately kept off the protobuf wire (`ApiErr.internal_err` being the motivating case) cannot reach clients through JSON. Without `-go.json`, JSON tags are just a convenience for your own marshalling and the field is left alone.
- **Field names come from the JSON tags**, hence `-go.json` implying `-go.jsontags snake`; otherwise Go field names such as `ID` and `CreatedAt` would end up in response bodies.
- **`bytes` fields are standard base64 strings**, which is both what `encoding/json` does and what canonical protobuf JSON specifies. Note that a `bytes` field holding UTF-8 text is still base64 rather than a readable string.
- **`cp.go_type` decides the JSON shape.** A field mapped to `time.Time` marshals as RFC3339 and `time.Duration` as an integer nanosecond count, regardless of the underlying proto type. These do not match `cp.js_type` mappings, so JSON is not a route to interop with the generated JS/TS clients.
- **Enums are integers**, not names.
- **An empty JSON body decodes to the zero message**, matching how protobuf decodes zero bytes. Malformed JSON is a `400`, and `MuxConfig.MaxRequestBodySize` is enforced before parsing.

### Client streaming

Declare a client-streaming RPC with `stream` on the request: `rpc PostX(stream Req) returns (Resp);`. The client sends a sequence of uvarint-length-prefixed protobuf frames (`Content-Type: application/protobuf-stream`); the server reads frames lazily, then returns a single response after the request stream ends. Restrictions:

- Input message cannot be `cp.Empty`.
- HTTP verb must be `Post`/`Put`/`Patch`/`Delete` (no `Get`, since GET has no request body).
- Incompatible with `cp.go_custom`.

Generated surfaces:

- Go handler: `PostX(ctx, iter.Seq2[*Req, error]) (*Resp, error)` (or `error` for `cp.Empty` response). Ranging over the iterator decodes the next frame; per-message `Validate()` runs automatically when generated. `MuxConfig.MaxRequestBodySize` is interpreted as a per-frame cap rather than a total body limit.
- JS client: `await capi.postX(asyncIterableOfReq, { signal })`. The client uses `fetch` with a `ReadableStream` request body and `duplex: 'half'`, which requires HTTPS + HTTP/2 and a runtime with streaming uploads (Chrome/Edge, recent Safari/Firefox, Node 18+).
- TS client: same shape, typed as `(stream: AsyncIterable<Req>, opts?: { signal?: AbortSignal }) => Promise<Resp>`.

### Bidirectional streaming

Declare a bidi RPC with `stream` on both sides: `rpc PostX(stream Req) returns (stream Resp);`. Both directions use uvarint-length-prefixed protobuf frames over a single full-duplex HTTP request. Restrictions:

- Neither input nor output may be `cp.Empty`.
- HTTP verb must be `Post`/`Put`/`Patch`/`Delete`.
- Incompatible with `cp.go_custom`.

Generated surfaces:

- Go handler: `PostX(ctx, iter.Seq2[*Req, error]) iter.Seq2[*Resp, error]`. The request iterator is hot — yields are interleaved with the response iterator. Handler authors who want true bidi (rather than drain-then-respond) typically spawn a goroutine to range over the request iterator while the response iterator pulls from a channel; the codegen cannot enforce this shape.
- JS/TS client: returns `AsyncIterable<Resp>` directly (not a `Promise`), so the caller can start iterating responses before the request stream has fully drained. Requires the same `duplex: 'half'` runtime support as client streaming.

Deployment caveats:

- **Reverse-proxy buffering will break bidi.** nginx defaults `proxy_request_buffering on` and `proxy_buffering on`; both must be disabled (or use a proxy that streams natively). Same applies to Cloud Run / API Gateway / App Engine — verify the deployment surface supports full-duplex streaming before relying on bidi.
- **No late HTTP error codes.** Once the handler yields its first response frame, the HTTP status is committed to `200`. Subsequent request-decode or validation errors are logged and the connection closes mid-stream — they can't surface as `4xx`. If clean error reporting matters, model errors in the response message (e.g. a `oneof { Resp ok; ErrInfo err; }`).
- **Browser bidi requires HTTPS + HTTP/2.** `duplex: 'half'` is not available over plain `http://` in browsers. Node 18+ undici supports it over both HTTP/1.1 and HTTP/2.
- `MuxConfig.MaxRequestBodySize` is a per-frame cap (same as client streaming); there is no total-body cap on bidi streams.

### Multipart responses

Protobuf has no fixed-arity multi-response concept — an RPC returns exactly one
message, optionally `stream`-prefixed. `cp.multipart_response = true` reinterprets
the response message so that its **fields are the parts**, in field-number order:

```proto
message BookDetailRes {
  Book book = 1;     // part 1
  Library library = 2;  // part 2
}

rpc GetLibraryBook_DetailV1(GetBookReq) returns (BookDetailRes) {
  option (cp.multipart_response) = true;
  option (cp.compression) = COMPRESSION_MODE_NEVER;
}
```

The body is one uvarint-length-prefixed frame per part, the same framing server
streaming uses, flushed after each — multipart is a server stream with a
statically known, heterogeneous, fixed-length type sequence. Content type is
`application/protobuf-parts`, distinct from `application/protobuf-stream` so a
bounded part sequence cannot be mistaken for an unbounded one. There is no
`Content-Length`: a length header would require knowing every part's size up
front, which is exactly the constraint that makes early delivery impossible.

Restrictions:

- Every field of the response message must be a non-repeated message. Scalars
  have no self-delimiting encoding, so they cannot be an independently decodable
  part, and `cp.go_ignore` on a part is rejected.
- Field numbers must be contiguous from 1, and there must be at least two of
  them (one part is a unary RPC).
- **No two parts may share a message type.** Parts are returned positionally, so
  same-typed parts would be silently swappable at every call site.
- Incompatible with `stream` on either side, with `cp.go_custom`, and with
  `cp.audit` (the audit hook takes a single response value).
- `cp.compression` must be `COMPRESSION_MODE_NEVER`; a compressor buffers and
  would defeat the flush between parts.

Generated surfaces:

- Go handler: `GetX(ctx, *Req) (func() (*Part1, error), func() (*Part2, error))`.
  The mux calls the thunks in order, once each, writing and flushing between
  them, so a part may read state the previous one computed. There is no `error`
  return: part 1 runs before anything is committed so its failure is still a
  status code, while every later part can only abort — the signature encodes
  that boundary.
- Go client: `GetX(ctx, *Req) (func() (*Part1, error), func() (*Part2, error), func())`.
  The request is issued lazily on the first thunk, so transport, status and
  decode errors all surface from part 1. The trailing `func()` closes the body
  and is a no-op if no thunk ran, so abandoning after part 1 is just returning.
- An absent part is a zero-length frame, decoding to `(nil, nil)`.
- **No JS/TS client.** Multipart methods are skipped by those generators rather
  than erroring, so one multipart RPC does not stop a contract from generating a
  JS client; calling the method is a missing-function error.

Deployment caveats:

- **Reverse-proxy buffering defeats the whole point.** A proxy that buffers the
  response reads the full body and re-emits it, so the client receives every
  part at once no matter what the origin did. `SetPartsHeaders` sets
  `X-Accel-Buffering: no` and `Cache-Control: no-cache, no-transform`, which
  nginx respects; Traefik needs the route kept out of any `buffering` middleware
  and `responseForwarding.flushInterval` set.
- **Failure after part 1 aborts the response.** The status code is already spent,
  so `PartsWriter.Abort` logs and panics with `http.ErrAbortHandler`, dropping
  the connection without the terminating chunk. Unlike a stream — where an early
  end is indistinguishable from a legitimate one — the client knows the part
  count statically, so it reports the short body as an error rather than an
  absent trailing part.

<details>
<summary>Show JavaScript output</summary>

```js
// model.js

/**
 * @typedef {Object} Book
 * @property {string} id
 * @property {string} title
 * @property {string} author
 */
/**
 * @typedef {Object} Library
 * @property {string} id
 * @property {string} name
 * @property {Book[]} books
 */
/**
 * @typedef {Object} GetBookReq
 * @property {string} id
 */
/**
 * @typedef {Object} CheckoutBookReq
 * @property {string} libraryId
 * @property {string} bookId
 */
import { Reader, Writer } from './runtime.js';

export function encodeGetBookReq(message) {
    const writer = Writer.create();
    writeGetBookReq(message, writer);
    return writer.finish();
}

export function decodeBook(buffer) {
    const reader = Reader.create(new Uint8Array(buffer));
    return decodeBookMessage(reader);
}

export function decodeLibrary(buffer) {
    const reader = Reader.create(new Uint8Array(buffer));
    return decodeLibraryMessage(reader);
}

export function encodeCheckoutBookReq(message) {
    const writer = Writer.create();
    writeCheckoutBookReq(message, writer);
    return writer.finish();
}

// capi.js

import {
  decodeBook,
  decodeLibrary,
  encodeCheckoutBookReq,
  encodeGetBookReq,
} from './model.js';

export class Capi {
  constructor(baseURL = '', headerProvider = null, errorHandler = null) {
    this.baseURL = baseURL;
    this.headerProvider = headerProvider == null ? () => ({}) : headerProvider;
    this.errorHandler = errorHandler == null ? async (response) => { throw new Error(`HTTP ${response.status}`); } : errorHandler;
  }

  async #request(path, { method = 'GET', body } = {}) {
    const headers = this.headerProvider() || {};
    headers['Accept'] = 'application/x-protobuf';
    if (body !== undefined) {
      headers['Content-Type'] = 'application/x-protobuf';
    }
    return fetch(`${this.baseURL}${path}`, { method, headers, body, credentials: 'include' });
  }

  async getLibraryV1() {
    const response = await this.#request('/library/v1', { method: 'GET' });
    if (!response.ok) {
      return this.errorHandler(response);
    }
    return decodeLibrary(await response.arrayBuffer());
  }

  async getLibraryBookV1(payload) {
    const response = await this.#request('/library/book/v1', { method: 'GET', body: encodeGetBookReq(payload) });
    if (!response.ok) {
      return this.errorHandler(response);
    }
    return decodeBook(await response.arrayBuffer());
  }

  async postLibraryBook_CheckoutV1(payload) {
    const response = await this.#request('/library/book-checkout-v1', { method: 'POST', body: encodeCheckoutBookReq(payload) });
    if (!response.ok) {
      return this.errorHandler(response);
    }
    await response.arrayBuffer();
  }
}
```

</details>

## Notes
- Go retains unknown fields on ordinary messages; native conversions and map-entry envelopes have the limits described in [the migration guide](MIGRATION.md). JS/TS still skip unknown fields.
- Go, JS, and TS support named oneofs without automatic flattening: Go as a pointer-based choice struct, JS/TS as a `<Message><Oneof>Oneof` object with exactly one alternative property set.
- `cp.<lang>_ignore = true` takes precedence over `cp.<lang>_encode = false` for that language, since ignored fields are omitted entirely.

## Todo
- Add options to indicate server or client side like `cp.go_server_only`.
- Only generate `Decode`/`Encode` methods actually used by a side. For example, a server does not need to decode its response types, only encode them.
- Update generated client calling code so it only adds auth headers in alignment with access policies when defined.
- In the utils code added to support generated code, strip out any helper functions that are not actually used.
