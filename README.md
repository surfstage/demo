# demo

A tiny Go package that turns titles into URL slugs: `slug.Make("Hello, World!")` is `"hello-world"`.

This is the demo repository for [SurfStage](https://surfstage.co), a Mac app for GitHub. Its issues and pull requests are here to be opened, reviewed and fixed in the app, and to show up in its screenshots.

| Title | Slug |
| --- | --- |
| `Hello, World!` | `hello-world` |
| `Café au lait` | `cafe-au-lait` |
| `Go 1.22 is out` | `go-122-is-out` |

```go
slug.Make("Café au lait")          // "cafe-au-lait"
slug.MakeMax("A very long title", 10) // "a-very"
```

```sh
go test ./...
```
Made by Surfstage
Edited in SurfStage (test, will be closed).