# Code Design Decisions
This document explains why we wrote parts of the code in a specific way.

## Interface check
Go does not make a type declare which interfaces it implements. A type implements an interface if it has all the methods of that interface. If a method is missing or has the wrong signature, the error shows only where the code uses the type as that interface. That place can be far from the type.

The line below makes the compiler check the type at the place where we define it:

```go
var _ UserStore = (*StubUserStore)(nil)
```

- `(*StubUserStore)(nil)` is a nil pointer of type `*StubUserStore`. It uses no memory.
- `var _ UserStore =` assigns that pointer to a `UserStore` variable. If `*StubUserStore` does not have all the `UserStore` methods, the build fails.
- `_` discards the value. The line has no effect when the program runs.

We use this check for each store: `StubUserStore`, `StubProductStore` and both `DbStore` types.

## Generics instead of `any`
`assert.JSONResponse` in `internal/assert` uses a type parameter:

```go
func JSONResponse[T any](expected T, body *bytes.Buffer, t testing.TB)
```

We prefer this to `expected any` for two reasons:
1. **The compiler knows the type.** The function uses `var received T` to decode the response body into the same type as `expected`. With `any`, the function cannot know which type to decode into.
2. **Each call has one type.** All values of type `T` in one call must have the same type. With `any`, the compiler accepts a mix of types, for example a `string` and an `int`, and the error shows only when the test runs.

## `json.NewEncoder`/`json.NewDecoder` in handlers, `json.Marshal`/`json.Unmarshal` in tests
Both pairs convert between Go values and JSON:
- **Encode** and **Marshal** convert a Go value to JSON.
- **Decode** and **Unmarshal** convert JSON to a Go value, for example a struct.

The difference is where the JSON goes or comes from:

| Function | Input | Output |
|---|---|---|
| `json.Marshal(v)` | Go value | `[]byte` |
| `json.Unmarshal(data, &v)` | `[]byte` | Go value |
| `json.NewEncoder(w).Encode(v)` | Go value | writes to an `io.Writer` |
| `json.NewDecoder(r).Decode(&v)` | reads from an `io.Reader` | Go value |

**Handlers use Encoder and Decoder.** `http.ResponseWriter` is an `io.Writer` and `r.Body` is an `io.Reader`. Thus we connect them directly and do not keep a `[]byte` in the middle:

```go
json.NewDecoder(r.Body).Decode(&user)
json.NewEncoder(w).Encode(user)
```

**Tests use Marshal and Unmarshal.**

*Request body: `Marshal`.* The request body in a test is a fixed value, not a stream. `Marshal` gives us that value as a `[]byte`, and `bytes.NewReader(body)` makes it the `io.Reader` that `httptest.NewRequest` needs. `Encode` into a `bytes.Buffer` also works and gives the same result. But `Encode` is for writing to a stream, and the test has no stream.

*Response body: `Unmarshal`.* The test files do not call `Unmarshal` directly. `assert.JSONResponse` in `internal/assert` calls it, and it uses `json.Unmarshal(body.Bytes(), &received)` for two reasons:
1. `Unmarshal` fails if there is data after the JSON value. `Decode` reads only the first JSON value and ignores the rest. Thus, if a handler writes two JSON values by mistake, `Unmarshal` fails the test and `Decode` can let it pass.
2. `body.Bytes()` does not consume the buffer. When the test fails, `body.String()` in the error message still shows the full response. `Decode` reads from the buffer and empties it, so the error message would show an empty or partial body.

**Why `Decode` and `Unmarshal` need a pointer (`&user`).** Go passes each argument as a copy. If we pass `user`, the function fills its own copy and our `user` does not change. If we pass `&user`, the function writes into our `user`. `Encode` and `Marshal` only read the value, so a copy is enough.
