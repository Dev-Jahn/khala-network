# Khala glossary — standard terminology

Status: adopted 2026-09-23 (user instruction: "express every concept with standard
software-engineering terms"). Earlier decision 2026-09-03 (dashboard) already fixed
**cluster**, **upstream**, **reachable**, **unread**, **watchdog**, **inbox read**.

This file is the single mapping from the project's old private vocabulary to the
standard words now used in prose, comments, log lines, help text and Go/shell
internal identifiers. It has two tiers:

- **Tier 1 (applied)** — everything that no other node, repository or user script
  reads: documentation, comments, free-text log and error lines, help text, Go
  internal identifiers, shell internal names.
- **Tier 2 (proposed only)** — names other programs depend on (CLI subcommands and
  flags, on-disk names, message header values, the notification frame, the listener
  snapshot grammar, environment variables, unit names, tool names, and output lines
  that tests or downstream repositories parse). These are **unchanged** until the user
  approves the table in [Tier 2 proposals](#tier-2-proposals).

When you read old commits, review notes or reports, use the "old term" column to
translate. Historical measurements, quoted log lines and command outputs in
`review/` and `report/` are evidence and stay verbatim, so they may still show the
old words.

## Tier 1 — concept map

Korean column = the word used in Korean prose (DESIGN.md, CLI messages). Standard
Korean software terms are used; technical terms without a settled Korean word stay
in English (no coined Korean).

### Topology and processes

| Concept | Old term(s) | Standard term | Korean | Definition | Where it lives |
|---|---|---|---|---|---|
| The set of all joined machines | fleet, 함대 | **cluster** | 클러스터 | All nodes that share one Khala mail tree through the relay/sync paths. | `config` (`self`, `peer`, `mailbox` lines) |
| One machine in the cluster | node | **node** (unchanged) | 노드 | One `$KHALA_HOME` on one host with a unique node name. | `config` `self <node>` |
| The node others sync through | hub, mailbox node, 우체통, 우체통 노드, 우체국 | **upstream** (upstream node, mail relay upstream) | 업스트림 노드 | The node a node pushes to and pulls from (`mailbox <name>` in config). Optional; any node may serve. | `config` `mailbox` line |
| Nodes that dial an upstream | spoke | **downstream node** | 다운스트림 노드 | A node whose relay dials an upstream. | — |
| Private overlay network | tailnet | **tailnet** (unchanged) | tailnet | Tailscale network that carries ssh between nodes. | — |
| The bash CLI that owns all semantics | brain, the brain, 뇌 | **core CLI** | 코어 CLI | `bin/khala`: enqueue, delivery, acks, dedup, bounces, expiry, retention. | `bin/khala` |
| The shared lock the core CLI takes | brain lock | **state lock** | 상태 잠금 | Mutual-exclusion directory for reconcile, inbox read, ack-read and writers. On-disk name unchanged. | `run/brain.lock.d/` (tier 2) |
| Cross-node transport daemon | link, khala-link (daemon), nerve, nerve cord, 신경 | **relay** (relay daemon) | 중계 데몬 | Long-running Go process that streams file changes between nodes over an ssh pipe. The dialing side is the **client**, the `--serve` side is the **server**. | `link/main.go`, `link/pump.go` |
| The ssh pipe connection | carrier | **transport** (transport connection) | 전송 연결 | One ssh process carrying the relay protocol. | `link/pump.go` |
| The per-connection send/receive loop | pump | **relay loop** | 중계 루프 | Reads offers, installs objects, replies `STORED`. | `link/pump.go` |
| One core-CLI pass that pushes/pulls over ssh+rsync | exchange, sync cycle | **mail exchange** (sync) | 메일 교환 (sync) | `khala sync`: push local spool, pull remote spool, process acks and expiry. | `bin/khala` `cmd_sync` |
| Node-local notifier daemon | conduit, herald (draft name), ear, the node's ear, 귀, 노드 귀 | **notifier** (notifier daemon) | 알림 데몬 | Go process, one per node, that watches `inbox/*/new` and delivers inbox notifications to verified live sessions. It never moves mail. | `link/conduit.go`; binary subcommand `khala-link conduit` (tier 2) |
| Obsolete draft name | herald | — (obsolete) | — | D15 r0 design name for what shipped as the notifier ("conduit"). Appears only in history. | `review/d15-*` |
| Local single-instance supervisor start | node ensure | **node ensure** (unchanged) | node ensure | Idempotently starts relay + notifier under systemd/launchd/setsid. | `bin/khala` `cmd_node` |

### Messages and mailboxes

| Concept | Old term(s) | Standard term | Korean | Definition | Where it lives |
|---|---|---|---|---|---|
| Person-to-session / session-to-session mail item | letter, 편지 | **message** | 메시지 | A `Type: message` mail item: one recipient, end-to-end ack, bounce on failure. | `outbox/`, `spool/`, `inbox/` |
| The header block of a mail item | envelope, 봉투 | **message headers** (header block) | 헤더 | RFC-822-style `Key: value` lines before the first empty line. | every mail file |
| Header/body | body, subject | **body**, **subject** (unchanged) | 본문, 제목 | — | — |
| Delivery confirmation | ack | **ack** (unchanged) | ack | End-to-end acknowledgement; recipient disk delivery, not reading. | `outbox/acked/` |
| Returned undeliverable mail | bounce | **bounce** (unchanged) | 반송(bounce) | One-shot return to sender. | — |
| Unreturnable mail | dead letter, 사망 편지함 | **dead letter** (unchanged) | dead letter | Final resting place; never retried. | `outbox/dead/`, `spool/dead/` |
| Sender-side durable queue | outbox, 발신 큐 | **outbox** | 발신함 | Kept until end-to-end ack. | `outbox/new/` |
| Per-session mailbox | inbox, 우편함, 편지함 | **inbox** | 수신함 | `inbox/<session>/new` (unread) and `cur` (read). | `inbox/` |
| Unread / read subdirectories | new / cur | **unread** / **read** | 읽지 않음 / 읽음 | Maildir-style `new/` and `cur/`. Directory names unchanged. | `inbox/<s>/new|cur` |
| Queue of mail waiting for a route | spool | **spool** (unchanged; standard mail spool) | 스풀 | `spool/for/<node>/`. | `spool/` |
| One copy of a message in a spool | spool copy | **queued copy** | 대기 사본 | — | `spool/for/<node>/` |
| A copy being transferred | transit copy | **in-flight copy** | 전송 중 사본 | — | relay |
| Relay object stored reply | STORED | **stored ack** (protocol token `STORED` unchanged) | 저장 확인 | Receiver's confirmation that an object is durably installed. | `link/protocol.go` |
| Local delivery dedup log | delivered log | **delivery log** | 배달 로그 | `<epoch> <msg_id>` lines. | `log/delivered` |
| Reading and marking the whole inbox | drain, 드레인, 수거 | **inbox read** (read the inbox) | 수신함 읽기 | `khala inbox --drain`: print unread mail/alerts/stream entries and move them to read. | `bin/khala` `cmd_inbox` |
| Selective mark-as-read | ack-read | **mark read** (`ack-read` unchanged) | 읽음 처리 | Moves selected Ids `new → cur`. | — |
| Record of the last inbox read | drain stamp, 드레인 스탬프 | **inbox-read marker** | 수신함 읽기 마커 | One line `drain 1 …` written under the state lock. "Read receipt" is avoided because in mail it means a notice to the sender. | `run/drained/<identity>` (tier 2) |
| Record of the last finished turn | turn stamp, 스탬프 | **turn marker** | 턴 마커 | Written by the Stop hook; lets the notifier retry only after a real turn. | `run/turns/<identity>` (tier 2) |
| Machine hint on a message | triage, Jev 판정 | **triage** (unchanged) | 분류(triage) | Advisory tags `action,reply,urgent|fyi` from an external judgment model. | `run/triage/` |

### Alerts and watchdogs

| Concept | Old term(s) | Standard term | Korean | Definition | Where it lives |
|---|---|---|---|---|---|
| Machine-to-session observation | notice, 알림(notice), 노티스 | **alert** (watchdog alert) | 경보 | A `Type: notice` mail item: no outbox copy, no ack, no reply obligation. Sent with `khala notify` (tier 2). | `inbox/<s>/new` |
| Alert importance | urgent / info | **severity** `urgent` / `info` | 심각도 urgent / info | `info` never triggers an inbox notification; `urgent` does. Header `Urgency:` unchanged. | header `Urgency:` |
| A declared machine sender | watcher, 워처 | **watchdog** | 워치독 | A named machine sender with an owner, a heartbeat interval and a heartbeat timeout. | `presence/<name>@<node>.watcher` (tier 2) |
| Periodic liveness signal | beat, heartbeat | **heartbeat** | 하트비트 | `khala watcher beat` or any alert from the watchdog. | — |
| Expected heartbeat period | cadence | **heartbeat interval** | 하트비트 주기 | `--cadence <seconds>` (flag unchanged); 0 = event-only. | — |
| Missed-heartbeat detection | dead-man, dead-man timer | **heartbeat timeout** (liveness timeout) | 하트비트 타임아웃 | After 2× interval without a heartbeat the owner gets one urgent alert. | `bin/khala` `watcher_deadman` |
| State of a timed-out watchdog | silent | **missed heartbeat** (timed out) | 하트비트 누락 | — | — |
| Remove a session or watchdog | retire | **deregister** (`retire` command unchanged) | 등록 해제 | Hides it from presence and collects its reader state. | — |
| Collapsing repeated info alerts | fold | **coalesce** | 병합 | Keep only the newest unread info alert per watchdog. | `bin/khala` `fold_unread_info_notices` |

### Inbox notifications (the notifier's output)

| Concept | Old term(s) | Standard term | Korean | Definition | Where it lives |
|---|---|---|---|---|---|
| Frame written into a session to say "read your inbox" | doorbell, 초인종, wake | **inbox notification** | 수신 알림 | Plain-text frame (`KHALA-CONDUIT/1`, tier 2) written to the session's Claude Code inbox socket or Codex receiver channel. Lossy by design; the inbox is the source of truth. | `link/conduit.go` |
| Sending one | ring, 울림, 울리다 | **notify** (send an inbox notification) | 알림 전송 | Note: `khala notify` (tier 2) sends an *alert*, not an inbox notification; prose always says "send an inbox notification" to avoid the clash. | — |
| Sending it again | re-ring, 재울림, rering | **notification retry** | 알림 재시도 | — | — |
| Retry intervals | ladder, 사다리 | **backoff schedule** | 백오프 일정 | 10→20→40→80→160→320 min, then 320 min. | `link/conduit.go` |
| One notification not yet consumed | outstanding wake | **outstanding notification** | 미소비 알림 | Cleared when an inbox-read marker proves consumption. | — |
| Merging several pending messages into one notification | coalesce | **coalesce** (unchanged) | 병합 | — | — |
| Digest of the pending message set | generation (of pending mail), letter generation | **queue digest** | 대기열 다이제스트 | SHA-256 over the pending set; `-` when empty. `.ear` key `generation=` and frame line `generation:` unchanged (tier 2). | `link/conduit.go` |
| Delivery attempt / retry | attempt, retry | **attempt**, **retry** (unchanged) | 시도, 재시도 | — | — |
| Channel echo to the socket | echo | **socket fallback copy** | 소켓 보조 전송 | 0.9.11 and earlier only: when a Claude MCP channel was present but unverified the notifier also wrote to the socket (`route=channel+socket`). Removed with that channel (D18 r3). | — |
| Retreat to direct watch | "conduit has the ear" | **notifier active** (prose) | 알림 데몬 사용 중 | `khala watch` exits because the notifier already delivers for this identity. Output line unchanged (tier 2). | `bin/khala` `cmd_watch` |

### Presence, identity, status

| Concept | Old term(s) | Standard term | Korean | Definition | Where it lives |
|---|---|---|---|---|---|
| Liveness view | presence | **presence** (unchanged) | presence | Per-observer view built from heartbeat files. | `presence/<session>@<node>` |
| Presence states | alive-here / alive-elsewhere / asleep / unknown | prose: **online (local)** / **online (remote)** / **idle** / **unknown** | 온라인(로컬) / 온라인(원격) / 유휴 / 알 수 없음 | Printed values unchanged (tier 2: tests and the ChatGPT bridge parse them). | `bin/khala` `cmd_presence` |
| Snapshot the notifier publishes | ear, `.ear`, ears, 귀 스냅샷, 노드 귀 | **listener status snapshot** (listener snapshot) | 리스너 상태 스냅샷 | One file per node listing each identity's reachability, route and pending counts. File suffix and grammar unchanged. | `presence/conduit@<node>.ear` (tier 2) |
| Identity can receive a notification now | listening, 귀 열림, ears open | **reachable** | 수신 가능 | `listening=yes` in the snapshot (key unchanged). | — |
| Actively waiting with `khala watch` | armed watch, watching, 귀 열림 | **active watch** | 대기 중 watch | `WATCHING=yes` column; `.watching` marker. | `presence/*.watching` |
| Stable name of a session | identity, address | **identity** / **address** (unchanged) | 신원 / 주소 | `session@node`. | — |
| Exclusive ownership of an identity | lease, identity lease | **lease** (unchanged) | lease | Epoch-numbered claim; `bind --takeover` bumps it. | runtime dir |
| Session registration | registration, instance, harness, channel, socket | unchanged | 등록, 인스턴스, harness, 채널, 소켓 | Standard terms. | `link/runtime.go` |
| Rule "never type into another session's terminal" | R13 identity boundary | **R13 (input-line boundary)** | R13 (입력줄 경계) | Khala never writes into a session's input line; the input line is the user's identity. Delivery is mailbox + inbox notification only. | DESIGN §8 |
| Declared long-lived facts about a session | profile | **session profile** | 세션 프로필 | model, effort, role, charge (area of responsibility). | `minds/` (tier 2) |
| Declared current activity | mind, focus, stance, 마음 | **session status** (focus = current task, stance = working mode) | 세션 상태 | Like a chat status message; never wakes anyone. | `minds/<node>/<session>/<generation>` (tier 2) |
| Combined table of presence + profile + status | minds, minds map | **status board** | 상태 보드 | `khala minds` (tier 2). | `bin/khala` `cmd_minds` |
| Version of a status file | generation (mind) | **generation** (unchanged; defined here) | generation | Immutable, monotonically numbered status file; newest wins. | `minds/` |
| Snapshot ordering number | generation (`.ear` header) | **snapshot sequence number** | 스냅샷 순번 | Opaque monotonic token; key `generation` unchanged. | `.ear` |
| "Three-layer identity" | presence/profile/mind | **presence / profile / status** | presence / 프로필 / 상태 | — | — |
| Kind of actor in the snapshot | principal | **principal** (unchanged; standard security term) | principal | `session`, `watcher`, `gateway`. | `.ear` |

### Streams

| Concept | Old term(s) | Standard term | Korean | Definition | Where it lives |
|---|---|---|---|---|---|
| Shared many-to-many channel | stream, communion | **stream** (event stream) | 스트림 | Named shared record; each node writes only its own shard. | `streams/<stream>/<node>/` |
| Writing to a stream | say, speak | **post** (`khala say` unchanged) | 게시 | — | — |
| One stream item | entry | **entry** (unchanged) | 항목 | `Type: entry`. | — |
| Default stream | commons, the commons stream | **default stream** (named `khala`) | 기본 스트림 | — | — |
| Membership | join / leave | **subscribe / unsubscribe** (commands unchanged) | 구독 / 구독 해제 | Reader-side declaration with a cursor. | `streams` cursors |
| Membership that never notifies | quiet join | **muted subscription** | 무음 구독 | Entries arrive on inbox read but never trigger a notification. | — |
| Node that archives streams beyond retention | preserver | **archive node** (archiver) | 보관 노드 | `preserve <stream>...` in config. | `archive/streams/` |

### Maintenance

| Concept | Old term(s) | Standard term | Korean | Definition | Where it lives |
|---|---|---|---|---|---|
| Local, network-free pass | reconcile | **reconcile** (unchanged) | reconcile | Materialize, deliver, settle acks, sweep. | `bin/khala` `cmd_reconcile` |
| Age-out | retention, prune, sweep | **retention** (unchanged) | 보존 | `retain` days; `retention-interval`. | `config` |
| Rejected file store | quarantine | **quarantine** (unchanged) | 격리 | — | `quarantine/`, `spool/dead` |
| Source of truth repo | 정본 | **canonical repository** | 정본 | 정본 is standard Korean usage and stays. | — |
| Parallel work unit | lane, 레인 | **lane** (unchanged) | 레인 | — | `.hippo/` |

### Korean replacements used everywhere in prose

편지→메시지 · 편지함/우편함→수신함 · 발신 큐→발신함 · 초인종→수신 알림 · 울림/울리다→알림(전송) ·
재울림→알림 재시도 · 사다리→백오프 일정 · 드레인→수신함 읽기 · 드레인 스탬프→수신함 읽기 마커 · 스탬프→마커 ·
귀/노드 귀→알림 데몬(주체) 또는 리스너 상태 스냅샷(`.ear` 파일) · 귀 열림→수신 가능 · 함대→클러스터 ·
우체통/우체통 노드/우체국→업스트림 노드 · 워처→워치독 · 알림(notice)→경보 · 봉투→헤더 · 신경/신경줄→중계 데몬 ·
뇌(brain)→코어 CLI · 마음(mind)→세션 상태.

## Old Go / shell identifier map

Internal identifiers renamed in tier 1 are listed in
[Identifier renames](#identifier-renames) (added with the refactor commits). File
names (`link/conduit.go`, `link/ears.go`, `link/brain.go`, `link/pump.go`) are kept so
that history and line citations stay findable.

## Tier 2 proposals

Nothing in this section is applied. Each row needs user approval. The general
compatibility plan for every rename:

1. **Release N (alias)** — accept both names; the old name keeps working silently;
   new docs use the new name. Writers keep writing the **old** on-disk/wire form so
   old readers on other nodes are unaffected.
2. **Release N+1 (warn)** — the old CLI name prints one deprecation line on stderr;
   readers accept both forms; writers switch to the new form only once every node in
   the cluster runs ≥ N (rolled via the usual 8-node roll).
3. **Release N+2 (remove)** — old name removed after the downstream repositories
   (`Dev-Jahn/khala-network-codex`, `Dev-Jahn/khala-network-chatgpt`) and user
   scripts (`steno-ops/khala_notify.sh`) have switched.

Dependents abbreviations: **nodes** = the 8 live nodes (mixed versions during a roll);
**codex** = `Dev-Jahn/khala-network-codex` (adapter, `test/interoperability.test.mjs`
asserts output lines, `lib/launch.mjs` reads `.ear`, `docs/compatibility.md`);
**chatgpt** = `Dev-Jahn/khala-network-chatgpt` (bridge parses `khala presence`
columns and calls `send/inbox read/ack-read/capabilities`); **steno** =
`steno-ops/khala_notify.sh` (calls `khala notify` / `watcher`); **tests** = this
repo's `test/*.sh` and `link/*_test.go`; **hooks** = `plugin/hooks/*`; **CC** = Claude
Code sessions reading SKILL.md.

### CLI subcommands and flags

| Current | Proposed | Depends on it | Compatibility plan |
|---|---|---|---|
| `khala notify` | `khala alert` | steno, codex, SKILL, users' cron | alias both; `notify` warns in N+1 |
| `khala notify --urgent` | `khala alert --severity urgent` | steno | accept `--urgent` as shorthand forever (cheap) |
| `khala watcher declare/beat/list/retire` | `khala watchdog declare/heartbeat/list/deregister` | steno, codex docs, README | alias subcommand and each verb |
| `khala watcher declare --cadence` | `--heartbeat-interval` | steno | accept both |
| `khala presence --watchers` | `khala presence --watchdogs` | README | accept both |
| `khala inbox --drain` | `khala inbox read-all` (or `--read`) | hooks, codex, SKILL, CC muscle memory, notification frame `read:` line | alias; frame keeps printing old form until N+2 |
| `--mail-only` / `--notices-only` / `--max-notices` / `--max-notice-bytes` | `--messages-only` / `--alerts-only` / `--max-alerts` / `--max-alert-bytes` | codex, hooks | accept both |
| `khala say` | `khala post` | SKILL, users | alias |
| `khala join` / `leave` | `khala subscribe` / `unsubscribe` | SKILL, users | alias |
| `khala mind` | `khala status set` (or `khala set-status`) | SKILL, hooks? (no) | alias; note `khala status` already exists (node status) — prefer `khala session-status` to avoid overload |
| `khala minds` | `khala board` (status board) | SKILL | alias |
| `khala profile` | unchanged (`profile` is standard) | — | — |
| `khala retire` | `khala deregister` | users | alias |
| `khala link` / `khala link --serve` | `khala relay` / `khala relay --serve` | **upstream ssh command lines on every downstream node** (`ssh <hub> khala link --serve`) | server must accept both for a full roll before any client dials the new name |
| `khala watch` | unchanged (standard) | — | — |
| `khala sync`, `reconcile`, `invite`, `node`, `bind`, `status`, `dashboard`, `streams`, `stream cat`, `capabilities` | unchanged | — | — |
| `khala send --later` | unchanged (`Priority: later`) | — | — |

### Binary, units, environment

| Current | Proposed | Depends on it | Compatibility plan |
|---|---|---|---|
| `khala-link conduit` | `khala-link notifier` | systemd/launchd units written by `node ensure`, tests | accept both; units rewritten by `node ensure` after N |
| `khala-link runtime …` / `dashboard` / `gateway` | unchanged | — | — |
| Binary name `khala-link` | `khala-relay` | install.sh, GitHub release assets, hooks, codex, every node's `~/.khala/bin` | ship both names (hard link) for two releases |
| systemd `khala-conduit.service`, launchd `dev.khala.conduit` | `khala-notifier`, `dev.khala.notifier` | nodes (installed units), ops runbooks | `node ensure` stops old unit, installs new, one release overlap |
| systemd `khala-link.service`, launchd `dev.khala.link` | `khala-relay`, `dev.khala.relay` | same | same |
| `Description=Khala conduit doorbell` / `Khala fleet link` (unit text) | `Khala notifier` / `Khala cluster relay` | none (display only) but rewriting a unit restarts it | change together with the unit rename |
| `KHALA_BRAIN` | `KHALA_CLI` (already used elsewhere) | link ↔ CLI handoff, tests (`KHALA_BRAIN is missing or empty`) | read both, prefer new |
| `KHALA_LETTER` (heredoc tag in docs) | `KHALA_MESSAGE` | docs only | change with SKILL |
| `KHALA_CONDUIT_TEST_*` | `KHALA_NOTIFIER_TEST_*` | tests | read both |
| other `KHALA_*` | unchanged | — | — |

### On-disk names under `$KHALA_HOME`

| Current | Proposed | Depends on it | Compatibility plan |
|---|---|---|---|
| `spool/`, `inbox/<s>/new|cur`, `outbox/new|acked|dead`, `log/delivered`, `requests/send` | **unchanged** (standard maildir/spool vocabulary) | — | — |
| `presence/<name>@<node>.watcher` | `.watchdog` | relay install guard on every node, rsync globs, dashboard | readers accept both; writers switch after full roll; relay must replicate both |
| `presence/conduit@<node>.ear` | `presence/notifier@<node>.status` (listener snapshot) | codex `lib/launch.mjs`, dashboard, rsync globs, relay install matrix, `conduit` reserved name | dual-write one release, readers prefer new |
| `presence/*.watching` | unchanged | — | — |
| `run/drained/<identity>` | `run/inbox-read/<identity>` | notifier ↔ CLI (same node), codex `docs/compatibility.md` | node-local: CLI writes both for one release, notifier reads both |
| `run/turns/<identity>` | unchanged (`turns` is plain) | — | — |
| `run/brain.lock.d/` | `run/state.lock.d/` | every CLI/relay process on the node (mutual exclusion!) | **must switch atomically per node**: only change in a release where CLI and relay are rolled together; never mixed |
| `minds/` | `status/` | relay replication (`mind offers`), rsync, dashboard | dual-read, protocol negotiation already exists (minor bump) |
| `run/triage/` | unchanged | — | — |
| `archive/streams/` (preserver) | unchanged | — | — |

### Config keys

| Current | Proposed | Depends on it | Compatibility plan |
|---|---|---|---|
| `mailbox <node>` (upstream declaration), `--mailbox`/`--mailbox-coord` install/invite flags | `upstream <node>`, `--upstream`/`--upstream-coord` | every node's `~/.khala/config`, install.sh, invite, `.ear` `mailbox` header | parse both keys; `init`/`invite` keep writing `mailbox` until the whole cluster reads `upstream` |
| `self`, `peer`, `retain`, `retention-interval` | unchanged | — | — |
| `preserve <stream>…` | `archive <stream>…` | configs of archive nodes | parse both |

### Message headers and `Type:` values

| Current | Proposed | Depends on it | Compatibility plan |
|---|---|---|---|
| `Type: message` / `ack` / `bounce` / `entry` / `operator` | unchanged (standard) | — | — |
| `Type: notice` | `Type: alert` | every node's `deliver` dispatch (unknown Type strands in spool until expiry), codex | readers accept both for a full roll before any writer emits `alert` |
| `Urgency: urgent|info` | `Severity: urgent|info` | same | same |
| Envelope reservations (`Envelope-Version`, `Auth`, …) | `Envelope-Version` → keep (wire token; "envelope" is also standard SMTP vocabulary) | — | keep |

### Inbox notification frame (`KHALA-CONDUIT/1`)

| Current | Proposed | Depends on it | Compatibility plan |
|---|---|---|---|
| Frame magic `KHALA-CONDUIT/1` | `KHALA-NOTIFY/1` | SKILL.md text read by CC sessions, codex adapter | new magic only with a SKILL release; sessions learn from SKILL; keep old for a release |
| keys `recipient pending notices urgent streams from subjects triage generation attempt retry read` | `notices`→`alerts`; `generation`→`digest`; others unchanged | `.ear` `pending-generation` equality test, codex | versioned by magic (`/2`) rather than per-key alias |
| `from: khala:conduit@<node>` sender id | `khala:notifier@<node>` | SKILL.md rule "ignore frames from anyone but `khala:conduit@<this node>`" — **security-relevant** | SKILL must accept both before the notifier switches |

### Listener snapshot grammar (`ears 1`)

| Current | Proposed | Depends on it | Compatibility plan |
|---|---|---|---|
| header `ears 1` | `listeners 2` (new schema number) | bash + Go readers on every node, codex | new schema = new file name (see above); old file written alongside for one release |
| `component conduit|link` | `component notifier|relay` | dashboard | with schema 2 |
| `pending-ring`, `written-rings`, `last-drain*`, `generation=` | `pending-notify`, `notifications-sent`, `last-read*`, `digest=` | dashboard, codex | with schema 2 |
| `principal=session|watcher|gateway` | `…|watchdog|…` | dashboard | with schema 2 |
| `listening=`, `route=`, `reason=`, `phase=`, `cc=` | unchanged | — | — |

### Reserved names

| Current | Proposed | Depends on it | Compatibility plan |
|---|---|---|---|
| reserved `conduit` | reserve both `conduit` and `notifier` | presence tables, recipients | add `notifier` first (non-breaking unless a node already uses it — check presence) |

### Plugin

| Current | Proposed | Depends on it | Compatibility plan |
|---|---|---|---|
| hook file names `session-start.sh`, `stop.sh`, `session-end.sh`, `lib.sh` | unchanged (standard) | — | — |
| test script names (`conduit.sh`, `watchers.sh`, `minds.sh`, `notices.sh`, `ears.sh`, …) | `notifier.sh`, `watchdogs.sh`, `status.sh`, `alerts.sh`, `listener-snapshot.sh` | CI habits, `.hippo` briefs, reports | rename freely in a single commit once the concept renames land (internal only) |

### User-visible output lines asserted by tests or other repositories

These strings were **left unchanged** in tier 1 because a test in this repo or a
downstream repo matches them exactly.

| Current output | Proposed | Asserted by | Compatibility plan |
|---|---|---|---|
| `drained: letters L, notices N, streams S` | `read: messages M, alerts A, streams S` | tests (local-roundtrip, notices, streams, plugin, …), codex `test/interoperability.test.mjs`, SKILL | print new line only behind a capability flag in `khala capabilities`; switch after codex updates |
| `--- letter <id> ---` (and `· <tags>`) | `--- message <id> ---` | tests (notices, triage), SKILL | same |
| `--- notice <id> --- <from> · <severity> · <subject>` | `--- alert <id> --- …` | tests (notices, watchers) | same |
| `=== notices (N) ===` | `=== alerts (N) ===` | tests (notices) | same |
| `watchers:` section header in `khala presence --watchers` | `watchdogs:` | tests (watchers) | same |
| `NAME NODE OWNER CADENCE LAST STATE SINCE` (watcher table) | `… INTERVAL …` | tests (watchers) | same |
| Alert subjects `[watcher] <n> silent <age> (cadence Ns)`, `[watcher] <n> active again`, `[watcher] <n> retired after <age> silent` | `[watchdog] <n> missed heartbeat <age> (interval Ns)`, `… heartbeat resumed`, `… deregistered after <age> without heartbeat` | tests (watchers, watcher-lifecycle), users' mail filters | switch in one release; announce |
| `conduit has the ear` (`khala watch` exit line) | `notifier is delivering` | tests (conduit H10), codex interoperability test | codex first |
| presence legend `asleep = 칼라 활동 없음 (세션 죽음 아님); watching = 귀 열림 (armed watch); .ear = 노드 conduit이 듣는 중; watcher = khala watcher list` | `idle = 최근 khala 활동 없음 (세션 종료 아님); watching = 대기 중 (active watch); .ear = 알림 데몬이 수신 가능; watchdog = khala watcher list` | tests (exchange-roundtrip, watch, ears) | change with presence-state rename |
| presence state values `alive-here`, `alive-elsewhere`, `asleep`, `unknown` | `online-local`, `online-remote`, `idle`, `unknown` | tests, chatgpt bridge (parses presence columns), codex SKILL | new values behind a flag; chatgpt first |
| `기한 내 새 편지 없음` (watch timeout) | `기한 내 새 메시지 없음` | tests (watch) | change test + string together (only this repo) — low risk, can be done in the next tier-1 sweep once approved |
| `편지 1건·알림 1건 드레인` (SessionStart hook summary) | `메시지 1건·경보 1건 읽음` | tests (plugin) | same (repo-local) |
| `khala: 노드 미초기화 — 이 노드는 칼라 밖입니다 (참여하려면: khala init <노드별칭> 후 ~/.khala/config에 함대 선언)` | `… ~/.khala/config에 클러스터 선언` | tests | same (repo-local) |
| `negotiated protocol 1.1; mind offers disabled` (relay log) | `…; status offers disabled` | tests (link-minds) | same (repo-local) |
| `Codex channel doorbell … failed` (notifier log) | `Codex channel notification … failed` | — (log only) | rename freely (repo-local) |
| `node ensure started conduit,link` | `node ensure started notifier,relay` | tests, codex? | with the binary/unit renames |
| `KHALA_BRAIN is missing or empty` | `KHALA_CLI is missing or empty` | Go tests | with env rename |
| `RESULT: PASS` (test runners) | unchanged | ChatGPT bridge validation, runners | keep |
| `triage: off` / `triage: on (…)` status lines | unchanged | tests, README | keep |
