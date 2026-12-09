# GO libraries

## webhook/testdata

To generate the test files use:

```bash
go generate ./...
```

Work against local khulnasoft-server:

```bash
go work init
go work use .
go work use ../../khulnasoft-server
```

Then run the webhook tests:

```bash
go test github.com/khulnasoft/khulnasoft-server/gateway/webhook -count 1 -timeout 2m
```
