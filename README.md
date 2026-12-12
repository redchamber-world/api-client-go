# RedChamber World API client for Go

The official RedChamber World API client for Go: the module `redchamber.world/api-client-go`.

## Installation

This library is on GitHub:

```bash
go get redchamber.world/api-client-go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    redchamber "redchamber.world/api-client-go"
)

func main() {
    client, err := redchamber.NewClient(os.Getenv("REDCHAMBER_API_KEY"), nil)
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // List your worlds
    listWorlds, err := client.Worlds.ListWorlds(ctx, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("%+v\n", *listWorlds)

    // Search public worlds
    searchWorlds, err := client.Worlds.SearchWorlds(ctx, "example", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("%+v\n", *searchWorlds)

    // List your store sales
    listSales, err := client.Store.ListSales(ctx, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("%+v\n", *listSales)
}
```

A call returns a pointer to one of the structs of `types.go`. A call that sends a body takes it as one of those structs, by value. A field you may leave out is a pointer: `nil` leaves it out, and a `false`, `0` or `""` you set is sent.

## Authentication

Every call needs an API key: create one in the [developer portal](https://redchamber.world/developer). The client sends it in
the `X-API-Key` header; the samples read it from the environment variable `REDCHAMBER_API_KEY`.
Each call needs one of the key's scopes. The library's groups, as the API's description words them:

- `client.Worlds` — Your worlds, and public world search (worlds:read)
- `client.Assets` — Your asset library (content:read)
- `client.Store` — Your store listings (content:read) and sales (analytics:read)
- `client.Projects` — Import, check and publish your projects, and follow their releases (projects:write). Every call of the group needs that scope — reading a job, a check or the releases too — and the key's owner must have verified their e-mail address and age; a test key never holds it, so it is served to live keys only. The key acts as its owner: it imports new projects as theirs and publishes their own, reads and checks every project they work on, and pulls, updates from a ZIP file, sends to the review and makes live where their role in the project allows.

## Error Handling

A call the API refuses gives one of the library's errors. Each is a `RedChamberError` and carries
the API's own sentence, the answer's status code and — when the API names one — its error code:
`AuthenticationError` (401), `RateLimitError` (429), `ValidationError` (422, with each field's
fault), and `RedChamberError` itself for every other refusal.

Every error also has `RetryAfter` — the seconds the answer's `Retry-After` header says to wait, or `nil` — and `Body`, the answer's JSON body as data, or `nil`: every fact the API sends with a refusal is read from it.

```go
package main

import (
    "context"
    "errors"
    "fmt"
    "log"
    "os"

    redchamber "redchamber.world/api-client-go"
)

func main() {
    client, err := redchamber.NewClient(os.Getenv("REDCHAMBER_API_KEY"), nil)
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    result, err := client.Worlds.ListWorlds(ctx, nil, nil)
    if err != nil {
        var authErr *redchamber.AuthenticationError
        var rateErr *redchamber.RateLimitError
        var validationErr *redchamber.ValidationError

        if errors.As(err, &authErr) {
            log.Println("Invalid API key")
        } else if errors.As(err, &rateErr) {
            log.Printf("Rate limited: %s", rateErr.Message)
        } else if errors.As(err, &validationErr) {
            for _, fault := range validationErr.Errors {
                log.Printf("%s: %s", fault.Field, fault.Message)
            }
        } else {
            log.Printf("Refused: %v", err)
        }
        return
    }
    fmt.Printf("%+v\n", *result)
}
```

An answer that is not what this version of the library expects gives a `RedChamberError` that says so, with what did not fit as its cause (`errors.Unwrap`).

## Documentation

The API's documentation: [https://redchamber.world/developer/documentation](https://redchamber.world/developer/documentation)

## License

RedChamber World API Client License — see the LICENSE file.
