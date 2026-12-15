# omnivault — Engineering Specification

Status: working core, v0.1.0.

## Crypto
Argon2id (t=3, 64 MiB, p=1) + 16-byte salt → 32-byte key. XChaCha20-Poly1305, 24-byte nonce prepended. Wrong key/tamper returns ErrAuth. Salt stored in `vault.salt` beside the index.

## Chunking/RS
4 MiB plaintext chunks; SHA-256 content address. Encrypted length = plaintext + 24 nonce + 16 tag. Reed-Solomon 4 data + 2 parity; shards stored at `chunks/{hash}/shard-{i}`. Any 4 shards reconstruct; test blanks 2.

## Index
Atomic JSON (`index.json.tmp` → rename), file records with id/name/size/mime/created/chunks, chunk→shard locations. Dedupe: chunk hash reuse. (Documented divergence: not SQLite yet.)

## Service
Upload chunks, encrypts, RS-encodes, distributes shards round-robin, updates index. ReadAt decrypts only overlapping chunks and copies slices. Reader implements ReadSeeker for ServeContent. Repair reads each shard set.

## Server
- PIN unlock: constant-time compare, HMAC-SHA256 cookie with 12 h expiry, HttpOnly/SameSite=Strict.
- `/api/files`, `/api/stats`, `/api/health`, `/api/upload`, `/api/unlock`.
- `/d/{id}`: ServeContent with content-type, accept-ranges; automatic 206/HEAD.
- `/webdav/`: x/net/webdav with read-only custom FS (root + files, Stat/OpenFile/Readdir); no writes.
- PWA static server.

## Backends
Driver interface Put/Get/Delete/Health. Local with traversal guard; S3 minio client; WebDAV gowebdav. Telegram stub errors explicitly (MTProto not compiled).

## Tests
Crypto roundtrip/wrong key; chunk split; RS parity recovery; range parser inclusive/open/invalid; HTTP upload/full/206/list; WebDAV GET.

## Limits
No Telegram MTProto, index not encrypted SQLite, read-only WebDAV, no scheduled repair, no desktop installer/tray.
