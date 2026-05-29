# everything-sdk-go

Pure Go port of the Everything SDK IPC client which does not load or wrap `Everything32.dll` / `Everything64.dll`.

It talks to the running Everything process with the same `WM_COPYDATA` protocol just like the official SDK.

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    everything "github.com/fakeboboliu/everything-sdk-go"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    results, err := everything.Query(ctx, "ext:go;mp4", nil)
    if err != nil {
        log.Fatal(err)
    }

    for _, item := range results.Items {
        fmt.Println(item.FullPathName())
    }
}
```

Request extra fields with IPC v2:

```go
opts := everything.DefaultQueryOptions
opts.MaxResults = 100
opts.Sort = everything.SortDateModifiedDescending
opts.RequestFlags = everything.RequestFileName |
    everything.RequestPath | everything.RequestSize | everything.RequestDateModified

results, err := everything.Query(context.Background(), "ext:go;mp4", &opts)
```

When passing a non-nil `QueryOptions`, values are sent as-is. Start from `DefaultQueryOptions` unless you intentionally want protocol zero values such as `MaxResults = 0` or `RequestFlags = 0`.

The package also exposes SDK-style stateful functions such as `Everything_SetSearchW`, `Everything_QueryW`, `Everything_GetNumResults`, and `Everything_GetResultFullPathNameW` for code that is closer to the C SDK shape.

## Performance

Benchmarking shows no significant difference between this pure Go implementation and an SDK wrapper (~42ms on my computer), but you can use pure Go now.

To archive the best performance, only query with the Everything window closed, or the query latency could be 20% higher.
