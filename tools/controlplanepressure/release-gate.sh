#!/usr/bin/env bash
# Use the same workload before publication and in the PR workflow.
set -euo pipefail
required=(
  TestHistoryReleaseGate
  TestHistoryWritesOnlyChangedTask
  TestCPURecurrenceProjectionWorkBudget
  TestSnapshotCompressionScratchWorkBudget
  TestSnapshotCompressionPreservesCanonicalBytesAndOwnership
  TestSnapshotCompressionConcurrentPayloadIsolation
  TestSnapshotCompressionRecoversAfterInvalidInput
  TestHistoryRowCacheOwnsMutableInputAndMatchesCanonicalJSON
  TestHistoryRowCacheSeparatesPartsAndHandlesEviction
  TestStartupReplayKeepsEveryEventWithOneFinalImage
  TestExecutionClaimSurvivesSnapshotAndJournalRestart
  TestCommentStartBudgetWithBusyConversationWriter
  TestCommentStartPreflightAndStorageFailure
)
results=$(mktemp)
trap 'rm -f "$results"' EXIT
pattern=$(IFS='|'; echo "${required[*]}")
go test -json -count=1 -timeout=90s ./internal/riidoaiserver -run "^($pattern)$" | tee "$results"
for name in "${required[@]}"; do
  jq -es --arg name "$name" 'any(.[]; .Action=="pass" and .Test==$name)' "$results" >/dev/null || {
    echo "No passing result for $name" >&2
    exit 1
  }
done
