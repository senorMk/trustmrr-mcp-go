# trustmrr-mcp-go

Local MCP server for the [TrustMRR](https://trustmrr.com) API — your API key never leaves your machine.

<p>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT" /></a>
</p>

Connects any MCP-compatible AI client to TrustMRR, giving your assistant access to startup marketplace listings, financial metrics, and deal analysis. Runs locally via stdio transport — no remote server, no token forwarding.

**Highlights**
- Your API key stays on your device — no third-party server in the middle
- Single binary, no runtime dependencies
- Works with Claude Code, Cursor, VS Code, GitHub Copilot, Gemini CLI, and any MCP-compatible tool

---

## Why local?

Existing TrustMRR MCP servers run as remote HTTP services — you send your Bearer token to a third-party server on every request. This Go version runs on your machine and calls the TrustMRR API directly, so your credentials are never exposed to an intermediary.

---

## Getting Started

### 1. Create an API key

Sign in to [TrustMRR](https://trustmrr.com) and generate an API key from your account settings.

### 2. Build the binary

```bash
go build -o trustmrr-mcp .
```

### 3. Configure your AI tool

<details>
<summary>Claude Code CLI</summary>

```bash
claude mcp add trustmrr -- env TRUSTMRR_API_KEY=YOUR_API_KEY /path/to/trustmrr-mcp
```
</details>

<details>
<summary>GitHub Copilot (VS Code)</summary>

Add to `.vscode/mcp.json`:

```json
{
  "servers": {
    "trustmrr": {
      "type": "stdio",
      "command": "/path/to/trustmrr-mcp",
      "env": {
        "TRUSTMRR_API_KEY": "YOUR_API_KEY"
      }
    }
  }
}
```
</details>

<details>
<summary>Cursor</summary>

Add to your MCP settings:

```json
{
  "mcpServers": {
    "trustmrr": {
      "command": "/path/to/trustmrr-mcp",
      "env": {
        "TRUSTMRR_API_KEY": "YOUR_API_KEY"
      }
    }
  }
}
```
</details>

<details>
<summary>Gemini CLI</summary>

Create or edit `~/.gemini/settings.json`:

```json
{
  "mcpServers": {
    "trustmrr": {
      "command": "/path/to/trustmrr-mcp",
      "env": {
        "TRUSTMRR_API_KEY": "YOUR_API_KEY"
      }
    }
  }
}
```
</details>

<details>
<summary>.mcp.json (generic)</summary>

```json
{
  "mcpServers": {
    "trustmrr": {
      "command": "/path/to/trustmrr-mcp",
      "env": {
        "TRUSTMRR_API_KEY": "YOUR_API_KEY"
      }
    }
  }
}
```
</details>

### Other clients

This server follows the standard MCP protocol and works with any client that supports stdio transport.

---

## Available Tools

### list_startups

Search, filter, and sort startup listings on TrustMRR.

| Parameter | Type | Description |
|-----------|------|-------------|
| `page` | number | Page number for pagination (starts at 1) |
| `limit` | number | Results per page (1–50) |
| `sort` | string | Sort order: `revenue`, `price`, `growth`, `listing_date`, `best_deal` |
| `onSale` | boolean | Filter to startups currently on sale |
| `category` | string | Filter by startup category |
| `xHandle` | string | Filter by X/Twitter handle |
| `minRevenue` | number | Minimum revenue (USD) |
| `maxRevenue` | number | Maximum revenue (USD) |
| `minMrr` | number | Minimum MRR (USD) |
| `maxMrr` | number | Maximum MRR (USD) |
| `minGrowth` | number | Minimum growth percentage |
| `maxGrowth` | number | Maximum growth percentage |
| `minPrice` | number | Minimum listing price (USD) |
| `maxPrice` | number | Maximum listing price (USD) |

All parameters are optional.

### get_startup

Retrieve full details for a specific startup including MRR, revenue, growth, pricing, and metadata.

| Parameter | Type | Description |
|-----------|------|-------------|
| `slug` | string | **Required.** The URL slug identifier (e.g. `my-saas-app`) |

---

## Example Prompts

- What startups are currently on sale with MRR above $5k?
- Show me the fastest growing SaaS startups listed right now
- Get me the details on the startup "example-saas"
- What's the best deal on a startup under $50k?

---

## License

MIT
