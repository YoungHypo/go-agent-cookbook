# Chapter 8: Subscriptions

Subscriptions turn the client–server relationship from pull to push.
Instead of polling a resource repeatedly, the client subscribes once
and the server notifies it whenever the data changes.

## Flow

```
client.Subscribe(URI)
      ↓
server background loop updates data
      ↓
server.ResourceUpdated(URI)   ← SDK fans this out to all subscribers
      ↓
ClientOptions.ResourceUpdatedHandler fires on every subscribed client
      ↓
client.Unsubscribe(URI)       ← stop receiving notifications
```

## Run

```bash
go run ./08-subscriptions/
```

## Key APIs

| API | Description |
|-----|-------------|
| `ServerOptions.SubscribeHandler` | Called when a client subscribes (use for auth checks) |
| `ServerOptions.UnsubscribeHandler` | Called when a client unsubscribes |
| `server.ResourceUpdated(ctx, params)` | Notify all subscribers that a resource changed |
| `ClientOptions.ResourceUpdatedHandler` | Fires on the client when a subscribed resource changes |
| `session.Subscribe(ctx, params)` | Subscribe to a resource URI |
| `session.Unsubscribe(ctx, params)` | Unsubscribe from a resource URI |
