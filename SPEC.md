## 1. State Contract & Timings

### Statuses

- Database (`masters.status`, `slaves.status`) and HTTP API: `online` | `offline`.
- In-memory on `master`: `unknown` | `online` | `offline`. On startup, `current_status = unknown` and `synced_status = unknown` (initial state is never fetched from the backend).

### Timings & Thresholds

| Parameter                             | Value            | Purpose                                                                       |
| ------------------------------------- | ---------------- | ----------------------------------------------------------------------------- |
| Slave ping interval (`master`)        | `5s`             | Local slave reachability check                                                |
| Slave offline timeout (`master`)      | `15s` (`3 × 5s`) | Anti-flapping timeout since `last_heartbeat` before marking a slave `offline` |
| Sync + heartbeat interval (`master`)  | `60s`            | Sends `PATCH /api/v1/slaves/statuses` (always, even with an empty array)      |
| Master liveness check tick (`server`) | `30s`–`60s`      | Background goroutine scanning stale masters                                   |
| Master liveness timeout (`server`)    | `3m`             | 3 missed heartbeats before cascading `offline` to master and its slaves       |

### Identifiers

- `masters.device_id` and `slaves.device_id` (`CHAR(36)`, UUID v4) are generated and persisted via `shared::config::get_device_id()` and used consistently across `master`, `slave`, HTTP API, and the database.
- Each `device_group` has at most one `master` (`UNIQUE KEY uq_masters_device_group (device_group_id)`).
- `workspace_id` is never accepted in the request body — it is always resolved from the authenticated API key.

---

## 2. Implementation Roadmap

### Stage 1. Database Schema & Migration (`server/migrations/`)

![Database Schema](./db.png)

#### Migration (Goose)

```sql
-- +goose Up
CREATE TABLE workspaces (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name       VARCHAR(128) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE workspace_memberships (
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    workspace_id BIGINT UNSIGNED NOT NULL,
    user_id      BIGINT UNSIGNED NOT NULL,
    role         VARCHAR(32) NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT chk_workspace_membership_role CHECK (role IN ('owner', 'member')),
    UNIQUE KEY uq_workspace_memberships_workspace_user (workspace_id, user_id),
    KEY idx_workspace_memberships_user (user_id),
    FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE device_groups (
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    workspace_id BIGINT UNSIGNED NOT NULL,
    name         VARCHAR(128) NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    KEY idx_device_groups_workspace (workspace_id),
    FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
);

CREATE TABLE masters (
    id                BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    device_group_id   BIGINT UNSIGNED NOT NULL,
    device_id         CHAR(36) NOT NULL,
    name              VARCHAR(128) NOT NULL,
    status            ENUM('online', 'offline') NOT NULL DEFAULT 'offline',
    last_heartbeat_at DATETIME NULL,
    created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    UNIQUE KEY uq_masters_device_group (device_group_id),
    UNIQUE KEY uq_masters_device_id (device_id),
    KEY idx_masters_liveness (status, last_heartbeat_at),
    FOREIGN KEY (device_group_id) REFERENCES device_groups(id) ON DELETE CASCADE
);

CREATE TABLE api_keys (
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    workspace_id BIGINT UNSIGNED NOT NULL,
    key_hash     BINARY(32) NOT NULL,
    key_prefix   VARCHAR(16) NOT NULL,
    note         VARCHAR(255) NOT NULL DEFAULT '',
    revoked_at   DATETIME NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    UNIQUE KEY uq_api_keys_key_hash (key_hash),
    KEY idx_api_keys_workspace_id (workspace_id),
    FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
);

CREATE TABLE slaves (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    master_id  BIGINT UNSIGNED NOT NULL,
    device_id  CHAR(36) NOT NULL,
    status     ENUM('online', 'offline') NOT NULL DEFAULT 'offline',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    UNIQUE KEY uq_slaves_master_device (master_id, device_id),
    KEY idx_slaves_master_status (master_id, status),
    FOREIGN KEY (master_id) REFERENCES masters(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS slaves;
DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS masters;
DROP TABLE IF EXISTS device_groups;
DROP TABLE IF EXISTS workspace_memberships;
DROP TABLE IF EXISTS workspaces;
```

Database layer requirements:

- `api_keys.key_hash` stores a raw 32-byte `SHA-256` digest (`BINARY(32)`), consistent with `sessions.token_hash`.
- Standard CRUD and auth queries are generated via `sqlc` (add the feature target to `server/sqlc.yaml`).
- The `JSON_TABLE` batch `UPDATE` runs directly via `r.pool.Executor(opCtx).ExecContext(...)` in the repository (`sqlc`'s MySQL parser does not reliably support `JSON_TABLE`).

---

### Stage 2. API Key Authentication & Management (`server`)

API keys are workspace-scoped credentials independent of `masters` (usable by masters, CLI tools, or future integrations).

#### 2.1. API Key Generation & Storage

1. On key creation, the backend generates 32 random bytes using `crypto/rand`.
2. Encodes the bytes as hex/base64url with the `ndr_` prefix (e.g., `ndr_<64 hex chars>`).
3. Computes `key_hash = sha256.Sum256([]byte(rawKey))` and persists `workspace_id`, `key_hash`, `key_prefix` (first 12 characters for display/identification), and `note` (`VARCHAR(255)`) in `api_keys`.
4. Returns the raw key to the caller **once**; plaintext keys are never stored in the database.
5. On clients such as `master`, the key is configured via `API_KEY` in `.env`.

#### 2.2. API Key Auth Middleware (`APIKeyAuth`)

Register a dedicated generic Huma security scheme (`apiKeyAuth`) and middleware separate from user session `middleware.Auth`:

1. Read `Authorization: Bearer <token>`. If missing or malformed, respond with `401 Unauthorized`.
2. Compute `SHA-256(token)` (`[32]byte`).
3. Look up the active API key:
   ```sql
   SELECT id, workspace_id
   FROM api_keys
   WHERE key_hash = ?
     AND revoked_at IS NULL
   LIMIT 1;
   ```
4. If no row is found, respond with `401 Unauthorized`.
5. Store `APIKeyAuthContext { KeyID, WorkspaceID }` in the request `context` and invoke `next`.

#### 2.3. API Key Management

Implement minimal service and HTTP operations (protected by user `middleware.Auth` and workspace membership checks):

- Create an API key for a workspace with an optional `note` (`VARCHAR(255)`), returning the metadata and one-time raw `api_key`.
- List workspace API keys (returning `id`, `key_prefix`, `note`, `revoked_at`, `created_at` — never `key_hash`).
- Revoke a key (`UPDATE api_keys SET revoked_at = UTC_TIMESTAMP() WHERE id = ? AND workspace_id = ?`) to support zero-downtime rotation.

---

### Stage 3. Status Sync & Heartbeat HTTP API (`server`)

#### 3.1. Endpoint Contract

- **Route:** `PATCH /api/v1/slaves/statuses`
- **Auth:** `APIKeyAuth` (`Authorization: Bearer ndr_...`)
- **Request body:**
  ```json
  {
    "master_device_id": "11111111-2222-4333-8444-555555555555",
    "slaves": [
      {
        "device_id": "550e8400-e29b-41d4-a716-446655440000",
        "status": "offline"
      },
      {
        "device_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
        "status": "online"
      }
    ]
  }
  ```
  - `master_device_id` must be a valid UUID (`CHAR(36)`), sent automatically by `master` from `shared::config::get_device_id()`.
  - `slaves` may be empty (`[]`) — valid heartbeat-only request.
  - Item validation: `device_id` must be a valid UUID (`CHAR(36)`); `status` must be strictly `"online"` or `"offline"`.
- **Response `200 OK`:**
  ```json
  {
    "resync": false
  }
  ```

#### 3.2. Handler Execution Order

1. Extract `apiKey` (`WorkspaceID`) from request `context` (set by `APIKeyAuth`).
2. Resolve the master scoped to `apiKey.WorkspaceID`:
   ```sql
   SELECT m.id, m.status
   FROM masters m
   JOIN device_groups dg ON dg.id = m.device_group_id
   WHERE m.device_id = ?
     AND dg.workspace_id = ?
   LIMIT 1;
   ```
   If no row is found, respond with `404 Not Found`.
3. Compute resync flag: `resync := master.Status == "offline"`.
4. Update master heartbeat and slave statuses:
   - Update master status and heartbeat timestamp:
     ```sql
     UPDATE masters
     SET status = 'online', last_heartbeat_at = UTC_TIMESTAMP()
     WHERE id = ?;
     ```
   - If `len(req.Slaves) > 0`, marshal the validated slice to JSON and execute one batch statement:
     ```sql
     UPDATE slaves s
     JOIN JSON_TABLE(
       ?,
       '$[*]' COLUMNS (
         device_id CHAR(36)    PATH '$.device_id',
         status    VARCHAR(16) PATH '$.status'
       )
     ) AS v
       ON s.master_id = ?
      AND s.device_id = v.device_id
     SET s.status = v.status;
     ```
     - `dg.workspace_id = ?` + `s.master_id = ?` enforce isolation: an API key can only update masters and slaves within its workspace.
     - Unknown or deleted `device_id` values are silently ignored; no new rows are inserted.
5. Respond `200 OK` with `{"resync": resync}`.

---

### Stage 4. Background Master Liveness Monitor (`server`)

Start a background goroutine in `server/cmd/api/main.go` bound to the root `ctx` for graceful shutdown on `SIGINT`/`SIGTERM`.

#### Tick Algorithm (every `30s`–`60s`)

Run inside a single transaction (`dbPool.WithinTransaction`):

1. Select and lock stale masters (uses `idx_masters_liveness`):
   ```sql
   SELECT id
   FROM masters
   WHERE status = 'online'
     AND last_heartbeat_at < UTC_TIMESTAMP() - INTERVAL 3 MINUTE
   FOR UPDATE SKIP LOCKED;
   ```
   `FOR UPDATE SKIP LOCKED` prevents racing against an incoming concurrent heartbeat.
2. If no IDs are returned, commit and finish the tick.
3. Otherwise:
   ```sql
   UPDATE masters
   SET status = 'offline'
   WHERE id IN (?);

   UPDATE slaves
   SET status = 'offline'
   WHERE master_id IN (?)
     AND status = 'online';
   ```
4. Log DB errors via `slog` without crashing the server; the next tick retries automatically.

---

### Stage 5. Local Tracking & Sync Loop (`master/`, Rust)

#### 5.1. Dependencies & Configuration

- Add `reqwest` (with `json` + TLS), `serde`, and `serde_json` to `master/Cargo.toml`.
- Add env readers in `crates/shared/src/config.rs` (and document in `.env.example`):
  - `API_KEY` — required Bearer API key for authenticating requests to the server.
  - `SERVER_URL` — base API server URL (e.g., `http://127.0.0.1:5301`).
- Load the master's persistent UUID v4 via `shared::config::get_device_id()` at startup.

#### 5.2. In-Memory State Model (`master/src/context.rs`)

Reuse the existing `Context.slaves: RwLock<HashMap<String, Arc<RwLock<Slave>>>>` map (keyed by `device_id`) without introducing a second map or separate status struct:

```rust
pub struct Slave {
    pub addr: SocketAddr,
    pub tx: Option<Sender<Vec<u8>>>,
    pub last_heartbeat: Instant,
    pub current_status: SlaveStatus, // Unknown | Online | Offline
    pub synced_status: SlaveStatus,  // Unknown | Online | Offline
}
```

| Field            | Type                                           | Initial Value    | Purpose                                                    |
| ---------------- | ---------------------------------------------- | ---------------- | ---------------------------------------------------------- |
| `addr`           | `SocketAddr`                                   | from discovery   | Latest slave network address                               |
| `tx`             | `Option<Sender<Vec<u8>>>`                      | `Some(tx)`       | Active TCP writer channel; set to `None` on TCP disconnect |
| `last_heartbeat` | `Instant`                                      | `Instant::now()` | Timestamp of the last received `DiscoverResponse` / ping   |
| `current_status` | `SlaveStatus` (`Unknown \| Online \| Offline`) | `Unknown`        | Latest locally computed state                              |
| `synced_status`  | `SlaveStatus` (`Unknown \| Online \| Offline`) | `Unknown`        | Last status confirmed by the server                        |

TCP connection lifecycle (`master/src/handlers.rs`):

- On TCP disconnect, **do not** call `slaves.remove(&device_id)`. Instead, check `slave.tx.as_ref().is_some_and(|cur| cur.same_channel(&session_tx))` and set `slave.tx = None` so the entry stays in `ctx.slaves` for offline tracking and status sync.
- On receiving `DiscoverResponse` for an existing slave whose `tx.is_none()`, update `addr` and spawn a new TCP connection storing `Some(new_tx)`.

#### 5.3. Loop 1 — Slave Ping & Reachability Check (every `5s`)

- On receiving a response from a slave (UDP `DiscoverResponse` / ping):
  - `slave.last_heartbeat = Instant::now()`
  - `slave.current_status = SlaveStatus::Online`
- On every 5-second tick:
  - Broadcast `DiscoverRequest`.
  - Iterate `ctx.slaves` and for each slave where `slave.last_heartbeat.elapsed() >= Duration::from_secs(15)`:
    - Set `slave.current_status = SlaveStatus::Offline`.

#### 5.4. Loop 2 — Status Sync & Heartbeat (every `1m`)

Runs on a 60-second interval (and immediately once when triggered by `resync`):

1. **Build snapshot:** iterate `ctx.slaves` and collect `Vec<SlaveStatusItem { device_id, status }>` for all slaves where `current_status != Unknown && current_status != synced_status`.
2. **Send request:** **always** execute `PATCH {SERVER_URL}/api/v1/slaves/statuses` with `Authorization: Bearer {API_KEY}` and body `{"master_device_id": master_device_id, "slaves": snapshot}` (even when `snapshot` is empty).
3. **Handle `200 OK`:**
   - Deserialize `{"resync": bool}`.
   - If `resync == true`:
     - Reset `synced_status = Unknown` for all slaves in `ctx.slaves`.
     - Trigger one immediate out-of-band sync (on the server the master is already `online`, so the follow-up returns `"resync": false`).
   - If `resync == false`:
     - For each `{ device_id, status: sent_status }` in the sent snapshot, set `synced_status = sent_status` (using the sent snapshot value rather than the live `current_status`, so transitions occurring while the request was in flight are not lost).
4. **Handle errors:** on network error, timeout, or non-`200` response, leave `synced_status` untouched and log the error — the next 60-second tick automatically retries.
