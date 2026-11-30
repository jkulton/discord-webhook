# discord-webhook

A tiny CLI tool for invoking [Discord webhooks](https://docs.discord.com/developers/resources/webhook) to send single-channel messages.

```
git clone github.com/jkulton/discord-webhook && cd discord-webhook
go build .

./discord-webhook --help
Usage of ./discord-webhook:
  --content string
        Content for message
  --timeout duration
        Time limit for the request, such as 500ms or 30s (default 10s)
  --webhook-url string
        URL for messaging webhook
```
