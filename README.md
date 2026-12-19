# fbb-client

CLI client for [FBB](https://github.com/mniokok/FBB) — the privacy-focused
VPN/mesh service. Built in Go on top of the `fbbd` onion-routing protocol.

> [!IMPORTANT]
> **Status: prototype (M3).** CLI only; GUI/TUI and the pool-list fetch come
> later.

## Usage

```sh
fbb -config config.json -payload "hello"
```

The client reads a JSON config describing the path (hop addresses + DH public
keys) and an api key, builds a Tor-style circuit (ephemeral X25519 keys per
hop, HKDF-derived circuit keys), and sends the payload through the entry hop.

## Configuration

`config.json` holds the real server IPs and is **gitignored**; see
`config.example.json` for the format (fictional IPs `203.0.113.x`):

```json
{
  "api_key": "your-api-key-here",
  "path": [
    { "address": "203.0.113.10:9001", "dhpub": "..." },
    { "address": "203.0.113.11:9002", "dhpub": "..." },
    { "address": "203.0.113.12:9003", "dhpub": "..." }
  ]
}
```

- `api_key`: billing identifier (no personal data); sent in the circuit's
  CREATE cell. The server accepts it but does not log it (no-logs by
  architecture).
- `path`: ordered hops, entry first. `dhpub` is the hop's 32-byte X25519
  public key, hex-encoded.

## Privacy notes

- Each circuit uses fresh ephemeral keys (forward secrecy per circuit).
- The client chooses the path (host does not learn the circuit mapping).
- Fixed-size cells + cover traffic keep wire activity uniform.

## License

AGPL-3.0 — see [LICENSE](LICENSE).

## AI assistance

Developed with AI assistance (model: Qwen4-35B-A3B); design, review and
maintenance directed by the repository owner.