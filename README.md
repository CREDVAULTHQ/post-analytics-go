# Post Analytics SDK for Go

CredVault Post Analytics is a hosted analytics service for developers and businesses. This Go client sends server-side events to your Post project.

## Install

```sh
go get github.com/credvaulthq/post-analytics-go@v0.1.1
```

## Send an event

```go
client, err := postanalytics.New(os.Getenv("POST_PROJECT_API_KEY"), os.Getenv("POST_ANALYTICS_HOST"), nil)
if err != nil { return err }
err = client.Capture(ctx, postanalytics.Event{
    Event: "invoice_paid", DistinctID: customer.ID,
    Properties: map[string]any{"amount": invoice.Amount},
})
```

The client uses Go's `net/http`. Set `POST_ANALYTICS_HOST` to your Post deployment (default: `https://post.credvault.net`). Keep project credentials on the server. See the included `LICENSE` for package terms.
