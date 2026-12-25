# veida-mcp-go — Streamable HTTP MCP & OpenAI `/api/v1` Go Client for Veida AI

Unlimited free AI image generator. Sign in with Google to make pictures and edit your own photos on Veida AI Image v1 with no limit and no card.

`veida-mcp-go` is a zero-dependency Go library for connecting Go AI agents and backend services to [Veida AI](https://veida.ai/)'s hosted Streamable HTTP MCP server (`https://veida.ai/api/mcp`) and OpenAI-compatible REST API (`https://veida.ai/api/v1`) across all 14 live image models.

## Paid Unlimited Multi-Model Plans

Flat-rate unlimited subscriptions on https://veida.ai/pricing cover commercial, watermark-free image generation and photo editing with zero per-image credit metering:

- **Basic ($14.99/mo):** Unlimited GPT Image 2.5 and GPT Image 2.6 up to 2K (1 concurrent slot, 2 on yearly).
- **Plus ($24.99/mo) · Pro ($89.99/mo) · Max ($149.99/mo):** Unlimited generation and editing across all 14 flagship models up to 4K (2 / 4 / 8 concurrent slots).

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	veidamcp "github.com/Kirandai/veida-mcp-go"
)

func main() {
	client := veidamcp.NewClient("")
	tools, _ := client.ListTools(context.Background())
	fmt.Println("Discovered Veida MCP tools:", len(tools))
}
```

## Official Reference Links

- Home ([Veida AI](https://veida.ai/)): https://veida.ai/
- Pricing & Unlimited Plans: https://veida.ai/pricing
- Hosted MCP & OpenAI API Guide: https://veida.ai/mcp · https://veida.ai/api/mcp/guide
- Flagship Models: https://veida.ai/image/nano-banana-3 · https://veida.ai/image/gpt-image-2-6 · https://veida.ai/image/gpt-image-2-5 · https://veida.ai/image/seedream-5-5
- Nano Banana API: https://veida.ai/image/nano-banana-api
- Machine-Readable Docs: https://veida.ai/llms.txt · https://veida.readthedocs.io/en/latest/

## License

MIT
