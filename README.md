# forge-plugin-searxng

Tools plugin for [SearXNG](https://docs.searxng.org/), providing privacy-respecting web search and page fetching to the Forge agent.

## Capabilities

| Capability | Supported |
|---|---|
| Tools | yes |
| Async execution | no |

## Configuration

```hcl
plugin "searxng" {
  address     = "http://localhost:8080"        # default
  timeout     = 30                             # seconds; default
  max_results = 10                             # default
  tools       = ["web_search", "web_fetch"]   # default; omit to enable both
}
```

| Field | Type | Default | Description |
|---|---|---|---|
| `address` | string | `http://localhost:8080` | SearXNG server URL |
| `timeout` | int | `30` | HTTP request timeout in seconds |
| `max_results` | int | `10` | Maximum results returned by `web_search` |
| `tools` | list | `["web_search", "web_fetch"]` | Tools to enable |

## Tools

### `web_search`

Query the SearXNG instance and return matching results.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `query` | string | yes | Search query |
| `num_results` | int | no | Override `max_results` for this call |
| `categories` | string | no | Comma-separated categories (e.g. `"general,news"`) |
| `language` | string | no | Language code (default: `"en"`) |

Returns an array of results, each with `title`, `url`, `content` snippet, and `engine`.

### `web_fetch`

Fetch a URL and return its content as plain text (HTML is automatically converted).

| Parameter | Type | Required | Description |
|---|---|---|---|
| `url` | string | yes | URL to fetch |

Returns `url`, `status_code`, `content_type`, and `content`.
