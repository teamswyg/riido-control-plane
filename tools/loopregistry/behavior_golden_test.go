package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"testing"
)

const loopRegistryBehaviorGoldenSHA256 = "7cb584aa47f767f6d7ae1268af845726b2f5086504cb66e4c6b9271ed5c38da7"

var (
	loopRegistryDocSemanticHashPattern = regexp.MustCompile(
		"(?m)(\\| `[^`]+` \\| `[^`]+` \\| `[0-9]+` \\| `[0-9]+` \\| `)[0-9a-f]{12}(` \\|)$",
	)
	loopRegistryEvidenceHashPattern = regexp.MustCompile(`"[0-9a-f]{64}"`)
)

func TestLoopRegistryBehaviorGolden(t *testing.T) {
	t.Setenv("RIIDO_EVIDENCE_NOW", "2026-06-24T12:00:00Z")
	root, err := findRepoRoot("../..")
	if err != nil {
		t.Fatalf("find repo root: %v", err)
	}
	m, err := loadManifest(repoPath(root, defaultManifest))
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	hashes, err := claimHashes(root, m)
	if err != nil {
		t.Fatalf("claim hashes: %v", err)
	}
	result, err := verifyAll(root, m, hashes)
	if err != nil {
		t.Fatalf("verify manifest: %v", err)
	}
	doc := renderDoc(m, result)
	evidenceJSON, err := json.MarshalIndent(newEvidence(m, result, nil), "", "  ")
	if err != nil {
		t.Fatalf("marshal evidence: %v", err)
	}
	sum := sha256.New()
	sum.Write([]byte("doc\n"))
	sum.Write([]byte(normalizeLoopRegistryGoldenDoc(doc)))
	sum.Write([]byte("evidence\n"))
	sum.Write([]byte(normalizeLoopRegistryGoldenEvidence(string(evidenceJSON))))
	sum.Write([]byte("\n"))
	got := fmt.Sprintf("%x", sum.Sum(nil))
	if got != loopRegistryBehaviorGoldenSHA256 {
		t.Fatalf("loop registry behavior golden mismatch: got %s want %s", got, loopRegistryBehaviorGoldenSHA256)
	}
}

func normalizeLoopRegistryGoldenDoc(doc string) string {
	return loopRegistryDocSemanticHashPattern.ReplaceAllString(doc, "$1<semantic-hash>$2")
}

func normalizeLoopRegistryGoldenEvidence(body string) string {
	body = normalizeSemanticHashFields(body)
	return loopRegistryEvidenceHashPattern.ReplaceAllString(body, `"<semantic-hash>"`)
}
