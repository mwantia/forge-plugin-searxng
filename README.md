# Forge Plugin - SearXNG

Tools plugin for [SearXNG](https://docs.searxng.org/), providing privacy-respecting web search and page fetching to the Forge agent.

## Capabilities

| Capability | Supported |
|---|---|
| Tools | yes |
| Async execution | no |

## Configuration

```hcl
plugin "searxng" "searxng" {
  address            = "http://localhost:8080"
  max_results        = 10
  max_body_bytes     = 5242880   # 5 MB; limits raw HTTP response size
  max_content_length = 50000     # chars; truncates extracted text before returning to the LLM

  http {
    timeout    = "30s"
    user_agent = "forge-searxng/0.1"

    transport {
      timeout = "10s"   # response header timeout
    }
  }
}
```

| Field | Type | Default | Description |
|---|---|---|---|
| `address` | string | `http://localhost:8080` | SearXNG server URL |
| `max_results` | int | `10` | Maximum results returned by `web_search` |
| `max_body_bytes` | int64 | `5242880` | Hard cap on raw HTTP response body size (bytes) |
| `max_content_length` | int | `50000` | Maximum extracted text length (chars); `0` = unlimited |
| `http.timeout` | string | `"30s"` | Total request timeout (parsed as Go duration) |
| `http.user_agent` | string | `"forge-searxng/0.1"` | User-Agent header sent on all requests |
| `http.transport.timeout` | string | `"10s"` | Response header timeout (parsed as Go duration) |

## Tools

### `web_search`

Query the SearXNG instance and return matching results.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `query` | string | yes | Search query |
| `num_results` | int | no | Override `max_results` for this call |
| `categories` | string | no | Search category: `general`, `news`, `it`, `science` |
| `time_range` | string | no | Limit to: `day`, `week`, `month`, `year` |
| `language` | string | no | Language code (default: `"en"`); one of `en`, `de` |

Returns `query`, `number_of_results`, and `results` — an array of objects each with `title`, `url`, `content` snippet, and `engine`.

### `web_fetch`

Fetch a URL and return its main readable content, stripped of navigation, ads, and boilerplate (via [go-readability](https://github.com/go-shiori/go-readability)).

| Parameter | Type | Required | Description |
|---|---|---|---|
| `url` | string | yes | Full URL to fetch (`https://` or `http://`) |

Returns:

| Field | Type | Description |
|---|---|---|
| `url` | string | The fetched URL |
| `status_code` | int | HTTP status code |
| `content_type` | string | Response Content-Type header |
| `title` | string | Page title (when available) |
| `content` | string | Extracted article text |
| `truncated` | bool | `true` if content was cut at `max_content_length` |
