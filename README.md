# mint-go

Official Go SDK for [Vylth Mint](https://mint.vylth.com) — the unified billing and metering engine for the Vylth ecosystem.

## Install

```bash
go get github.com/vylth/mint-go@latest
```

## Usage

```go
import "github.com/vylth/mint-go"

client := mint.New("https://api.mint.vylth.com", os.Getenv("MINT_API_KEY"))

// Track a usage event
err := client.TrackEvent(ctx, "api_request", customerID, map[string]interface{}{
    "count": 1,
})

// Get active subscription
sub, err := client.GetSubscription(ctx, customerID)

// Get current period usage
usage, err := client.GetUsage(ctx, customerID)
```

## License

AGPL-3.0
