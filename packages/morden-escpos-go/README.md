# morden-escpos-go

MIT-licensed Go ESC/POS driver. The JSON job and template contract matches
[`morden-node-escpos`](../morden-node-escpos): the same `PrintJobJSON` files
and `{{variable}}` templates render to the same bytes (see `testdata/golden`).

Browser transports are intentionally absent. USB, serial, TCP 9100, device-path,
and memory adapters are included.

Preferred entry points:

- `RenderJobToBytes` / `RenderJobJSON`
- `RenderTemplateToBytes` / `RenderTemplateJSON`
- `NewPrinter` plus an `Adapter` when you already have a device

Regenerate TypeScript goldens after changing the Node driver:

```bash
pnpm exec tsx packages/morden-node-escpos/scripts/generate-go-goldens.ts
```
