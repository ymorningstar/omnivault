# omnivault

**Your files, sharded and sealed.** A single Go binary + installable React PWA that encrypts every chunk before it leaves memory, spreads Reed-Solomon shards across local/S3/R2/B2/WebDAV backends, and streams video back over HTTP 206 byte ranges without decrypting the whole file.

![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)
[![CI](https://github.com/ymorningstar/omnivault/actions/workflows/ci.yml/badge.svg)](https://github.com/ymorningstar/omnivault/actions/workflows/ci.yml)
![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8.svg)
![React PWA](https://img.shields.io/badge/ui-React%2019%20PWA-61DAFB.svg)
![Reed-Solomon](https://img.shields.io/badge/parity-Reed--Solomon%204%2B2-success.svg)
![HTTP 206](https://img.shields.io/badge/streaming-HTTP%20206-brightgreen.svg)
![WebDAV](https://img.shields.io/badge/protocol-WebDAV-2E7D32.svg)
![Zero knowledge](https://img.shields.io/badge/encryption-XChaCha20--Poly1305-success.svg)

![Live Demo](docs/demo.gif)

*Real capture: PIN unlock, encrypted file list, a video preview served through the range reader, shard stats, and the full Arabic RTL layout.*

---

## Architecture

```mermaid
flowchart LR
    pwa["React 19 PWA<br/>EN / AR RTL"] -->|upload| api["Go HTTP server"]
    api --> split["chunk 4 MiB<br/>SHA-256 content hash"]
    split --> enc["XChaCha20-Poly1305<br/>Argon2id master key"]
    enc --> rs["Reed-Solomon 4+2"]
    rs --> local[("Local NAS")]
    rs --> s3[("S3 / R2 / B2")]
    rs --> dav[("WebDAV")]
    pwa -->|HTTP Range| range["encrypted range reader"]
    range --> rs
    rs --> decrypt["decrypt only requested chunks"]
    davmount["WebDAV mount"] --> range
```

- **Chunking + dedupe:** files are split into 4 MiB chunks and addressed by SHA-256. Re-uploading a chunk reuses its existing shard set.
- **Encryption:** Argon2id derives a 32-byte key from `OMNIVAULT_PASSPHRASE`; every chunk is sealed with XChaCha20-Poly1305 before storage. Filenames live in the local index, not in object keys.
- **Parity:** each encrypted chunk is encoded as 4 data + 2 parity shards. Losing any two shards still reconstructs the file; the shard index records backend + object key.
- **Streaming:** `GET /d/{id}` uses `http.ServeContent`, so `Range: bytes=start-end` returns 206 and the vault decrypts only chunks overlapping the window.
- **Backends:** local directory, any S3-compatible endpoint (R2, B2, MinIO), and WebDAV, distributed round-robin. A JSON config lists them; health is exposed over `/api/health`.
- **PWA:** installable manifest + service worker, file explorer, inline video/image/PDF preview, upload, PIN unlock, EN/AR RTL.

## Windows download

**[Download the OmniVault Windows installer](https://github.com/ymorningstar/omnivault/releases/latest)** (`OmniVault-Setup.exe`). It installs a Start-menu/desktop shortcut, asks for a vault passphrase on first run and protects it with Windows DPAPI, starts the Go server, shows the generated PIN, and opens the PWA. Uninstall is included; no tray icon yet.

## Quickstart

```bash
git clone https://github.com/ymorningstar/omnivault.git
cd omnivault
cd web && npm ci && npm run build && cd ..

export OMNIVAULT_PASSPHRASE='a long vault passphrase'
export OMNIVAULT_PIN='2468'          # set your own; no default is used in production
export OMNIVAULT_SECRET='random-session-secret'
go run ./cmd/omnivault -port 8088 -data data/shards -index data/index.json -ui web/dist
# http://127.0.0.1:8088
```

Upload a file, or use `curl`:

```bash
curl -c cookies -X POST localhost:8088/api/unlock -H 'content-type: application/json' -d '{"pin":"2468"}'
curl -b cookies -F 'file=@movie.mp4;type=video/mp4' localhost:8088/api/upload
curl -b cookies -H 'Range: bytes=0-1048575' -D - localhost:8088/d/<id> -o range.bin
```

### Multi-backend config

```json
[
  { "type": "local", "name": "nas", "root": "data/shards" },
  { "type": "s3", "name": "r2", "endpoint": "account.r2.cloudflarestorage.com", "bucket": "omnivault", "access_key": "...", "secret_key": "..." },
  { "type": "webdav", "name": "dav", "url": "https://dav.example.com/vault", "username": "...", "password": "..." }
]
```

`-config backends.json`. The local driver is always added as the first backend. Losing one backend never loses a file while any four of six shards remain.

### WebDAV

Mount `http://127.0.0.1:8088/webdav/` in Explorer/Finder. It is **read-only** by design: uploads and deletions go through the authenticated REST API, so a mounted client cannot corrupt the shard index.

## Tests

```bash
go test ./...          # crypto, chunk parity, range parser, upload/range/WebDAV e2e
cd web && npm run build
```

The server test uploads a 10,000-byte file, reads it fully, requests `bytes=100-199` and verifies the exact 206 body, lists the index, and fetches the same bytes over WebDAV. Reed-Solomon test blanks two shards before decoding. Crypto test rejects the wrong passphrase.

## Limitations, honestly

- **Telegram is catalogued but not wired.** MTProto requires `gotd/td` and account sessions; the current `storage.Telegram` returns an explicit error instead of pretending. S3/R2/B2 and WebDAV are real.
- **The index is an atomically-written encrypted-metadata JSON file, not SQLite.** It is not itself encrypted at rest; filenames and chunk keys are plaintext metadata. A future version should seal the index and/or move it to SQLite.
- **WebDAV is read-only.** Writes use the REST API. This is deliberate but not full WebDAV semantics.
- **Shard repair is verifiable but not scheduled.** `Service.Repair` reads every shard set; there is no background health monitor yet.
- **The PIN is a UI gate, not a second encryption layer.** The vault passphrase is the cryptographic boundary. Set a strong `OMNIVAULT_PIN` and `OMNIVAULT_SECRET`; the code does not ship a production default (the `2468` above is only the demo command).
- **No tray icon.** The NSIS installer and launcher are real, but the running server has no system-tray controls yet; stop it from Task Manager.
- **Shard placement is round-robin, not latency-aware.** Mirroring is synchronous; a slow backend slows upload.

## License

MIT © 2026 Youssif Abdelfattah.
