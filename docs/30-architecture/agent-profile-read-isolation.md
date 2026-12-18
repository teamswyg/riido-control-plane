# Agent profile reads outside the writer queue

Date: 2026-12-18. Delivery contract; scope: `assigned-agent-profiles` on the native DynamoDB snapshot store.

## Problem and scope

A fresh profile read currently holds the global operation lock during snapshot I/O,
decode, restore and visibility projection. This blocks unrelated history reads and
writes. Move that work to a request-owned read model built from committed storage.
Keep HTTP response shapes, authorization, the bounded 16-reader grouping, strong
commit/hash/chunk validation, cancellation and stale-thread recovery.

The native snapshot actor owns mutable save baselines (`partHashes` and onboarding
baseline). A read must use a separate loader; calling its mutating load method on
the actor instance outside the operation lock would corrupt write ownership.
No shared response cache, new persistence schema, outbox, background repair,
write-lock sharding, polling removal or deployment is included. Other GET paths
keep their existing behavior and benefit from profile reads leaving their queue.
The HTTP pre-read assignment reconciliation remains unchanged and may still take
the writer lock. The normal snapshot-read phase, rather than every phase of the
whole endpoint, is independent of that lock.

## Contract and slices

1. Native reader: reuse existing fresh transaction, chunk hydration and manifest
   validation on an isolated loader. No writer baseline/cadence/version/subscriber
   state changes. Prove stale/mixed/corrupt commits are rejected.
2. Profiles: restore into a request-owned development store and apply existing
   visibility mapping per reader. Normal committed reads complete while the global
   writer lock is held. Concurrent readers share a fresh snapshot as before.
3. Recovery: a snapshot needing the existing stale-active-thread repair takes the
   original locked reload/repair/save path. Failed reads never publish speculative
   writer memory. Leader cancellation does not fail live followers.

Compare old/new response semantics, owner/public/private/workspace visibility,
new committed membership/removal and read-after-write. Block read I/O and prove a
writer can progress; hold the writer lock and prove a profile read still completes.
Run targeted tests, race detector, full Go tests, vet, build and architecture gates.
Keep new Go files within the repository's 75-line target where practical.

Rollback restores the old grouped read path. There is no data migration or new
flag/configuration; existing writers, commit fences and repair persistence remain
unchanged. This first slice removes profile I/O from the lock, not the cost of the
full snapshot load or all lock waits on every GET. Production latency requires a
separate measurement after deployment.


This delivery note is registered as manual documentation in
[`executable-knowledge.riido.json`](../executable-knowledge.riido.json). The existing
[snapshot CQRS gate](ai-agent-snapshot-cqrs-gate.md) remains the architecture owner;
this change does not claim its future selective/durable projection is complete.

## Verification result

- Before the change, holding the writer lock made the committed profile read time
  out after one second. The same test now passes while that lock remains held,
  with response parity against a separate committed-snapshot projection.
- A blocked profile storage read no longer blocks an actual agent configuration
  update/commit. The subsequent read cannot overwrite that successful write.
- Six admitted HTTP readers still use one fresh transaction. Admission closes
  before storage observation; a later commit remains visible to the next group.
- Owner/private visibility, fresh cross-replica commits, unchanged writer save
  baselines, cancelled leaders/live followers, missing/corrupt conversation
  chunks, stale-thread persisted repair and restart recovery pass focused tests.
- `go test ./...`, `go vet ./...`, `go build ./...` pass. The targeted race run
  (`WorkspaceProfile|ReadOnlySnapshot|HTTPMembership|HistoryReconcile|HTTPCompletedThreadConsent|HTTPStaleToolDecision|Conversation`)
  passes, including prior completed-run/approval followup regression coverage.
- Module decomposition, dependency allowlist and snapshot CQRS gates pass.
  Required generated knowledge/syntax/loop registry evidence is synchronized;
  manual-document coverage and its golden inventory include this scoped note.

The implementation is based on the prior completed-consent correction, without
reimplementing it. No commit, PR publication, merge or deployment was performed.
These are local fixture/concurrency results, not production latency measurements.

## Continuation delivery contract

Continue the same work through bootstrap/history and pre-read reconciliation,
selective committed-part reads, explicit stream reset/reconnect and negotiated
polling reduction. Preserve native write baselines, generation/permission fences,
volatile heartbeat identity checks, completed/followup results and old-server
compatibility. No deployment or speculative write-lock sharding is included.

1. Read only the parts each projection needs, atomically with CURRENT and validate
   each selected committed hash/chunk. Keep full legacy recovery; omitted parts
   must not change writer state. Ordinary bootstrap/history and no-op reconcile
   must complete while the operation lock is held. Real repair retains fenced
   reload/apply/save, with external projection I/O outside that lock.
2. Establish a committed revision/reset stream contract before disabling any
   periodic GET. A reconnect/reset always confirms fresh scope data; a missed
   local event, buffer overflow, replica change or failed save cannot strand a
   completed execution. Keep bounded server-side durable-state reconciliation.
3. Only clients that successfully negotiate and synchronize the new contract may
   stop their steady connected polling. Old servers, stream errors, failed reads,
   hidden/offline transitions and reconnects retain a bounded recovery path.
   Do not retry command POSTs. Runtime polling changes require presence coverage.
4. Verify actual HTTP request counts, scope isolation, snapshot/subscribe races,
   stale cursors, commit failures, concurrent writes and recovery/restart. Run
   server full tests/race/vet/build and focused client tests/type/lint/build and
   representative browser recovery tests. Keep prior unrelated failures separate.

### Committed sync protocol

`events?sync=1` negotiates `agent_snapshot_sync` / `protocol=committed-v1` only
on the native store. Initial connection always emits `reset=true`; reconnect and
replica/cursor changes confirm a new fresh snapshot rather than assuming replay
continuity. Old servers ignore the option and keep the old polling contract.
Work-status/terminal hints request immediate committed confirmation, so completion
does not wait for the next periodic heartbeat. Five-second recovery heartbeats
carry separate opaque semantic cursors for threads,
membership, bootstrap and runtime presence. Unchanged heartbeat/progress timestamps
do not force history GETs. A per-connection committed view is reloaded on manifest
revision change; heartbeat expiry is projected even without a new commit.

The bounded sync loop also checks active assignment projections in the durable
journal. Missing local fanout or a failed snapshot projection cannot hide terminal
state forever: a needed repair uses the fenced writer, and only its committed
reload is advertised. Raw non-terminal progress remains preview-only. Status and
terminal visibility use committed cursors; overflow, auth failure and refresh errors
close the stream so reset/reconnect can recover. This reuses the existing durable
snapshot/journal rather than introducing an asynchronous projection/outbox gap.

### Shared runtime observations

Runtime heartbeats can intentionally skip a full snapshot save for five minutes.
A stream on a different replica therefore cannot promise fresh presence from its
own memory. Accepted runtime synchronization now writes a small shared observation
outside the global operation lock, after successful authoritative processing.
The row is monotonic by accepted observation time and keyed by device/daemon/profile;
it is separate from the snapshot partition. It contains no new runtime, grant,
credential, model, health or command authority.

A reader merges only timestamps whose fingerprint matches the current credential,
workspace/owner/machine, daemon process/start session and runtime ownership bindings.
Missing, failed, expired, rotated or revoked observations cannot resurrect inventory.
Only a fresh identity-fenced shared observation permits `presence_reliable=true`.
Clients retain 10-second runtime recovery polling otherwise. Hint publication is
best effort: failure does not turn a successful heartbeat into a retried command.
Older servers ignore these additive rows; older clients retain their polling.

### Continuation verification

- Native committed reads use four transaction items for profiles, five for history,
  eight for bootstrap and nine for synchronization, including CURRENT, instead of
  the full seventeen-item snapshot. Content-addressed conversation chunks remain
  separately hydrated and verified. Legacy full restore remains supported.
- Bootstrap/history/thread reads and no-op reconciliation complete while the writer
  lock is held. Real repairs revalidate version and candidate identity before save;
  external journal I/O, including retry after concurrent changes, stays outside it.
- A durable terminal journal transition with no local fanout changes the committed
  cursor and restores completed history. A failed snapshot publication produces no
  successful cursor; retry reloads and repairs committed state. Queue overflow and
  revoked authorization close the stream for reset recovery.
- Unchanged heartbeat/progress timestamps do not change semantic cursors. A shared
  heartbeat on another replica keeps runtime online without rewriting the full
  snapshot; older observations lose to newer ones. Credential rotation, revocation,
  new daemon session and expired observations cannot gain timestamp authority.

The earlier "Problem and scope" section records the first profile-only slice.
This continuation extends it; deployment and speculative writer-lock sharding remain
out of scope. Browser and client verification details live in the client plan
`docs/plans/2026-12-18-agent-query-sync.md`.


### Final local checks

The continuation passed the server package tests and focused race checks, including
completed-run consent/followup and stale approval regressions. Full Go tests, vet,
build, dependency allowlist, module decomposition and snapshot CQRS gates are run
again after the final source freeze; generated API, syntax, loop and knowledge
inventory evidence are synchronized with the contract. These checks do not replace
production request/latency and DynamoDB capacity measurements after deployment.

The client broad run passed 1,832 tests, with 46 failures exactly matching the
previously reproduced baseline list. Its focused final run passed 62 tests across
11 files; typecheck, bundle, changed-source lint/format and test colocation passed.
Chromium completion coverage passed all five cases; reply coverage passed seven
with the same three known baseline failures. The global client architecture check
still reports its pre-existing route-test import violation. No publication,
merge or deployment was performed.
