package deploypolicy

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestDeploymentImageTag(t *testing.T) {
	raw, err := os.ReadFile("../../.github/workflows/deploy-ai-agent-testnet.yml")
	if err != nil {
		t.Fatal(err)
	}
	// Exercise the exact generator and latest guard, never the AWS commands.
	workflow := string(raw)
	start := strings.Index(workflow, "# BEGIN bounded image tag")
	end := strings.Index(workflow, "# END bounded image tag")
	if start < 0 || end <= start || strings.Contains(workflow[start:end], "aws ") {
		t.Fatal("cannot isolate image tag generator")
	}
	script := "set -euo pipefail\n" + workflow[start:end] + "\nprintf '%s' \"$image_tag\""
	tag := func(ref, attempt string, wantOK bool) string {
		t.Helper()
		cmd := exec.Command("bash", "-c", script)
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"), "GITHUB_REF_NAME=" + ref,
			"GITHUB_SHA=0123456789abcdef0123456789abcdef01234567",
			"GITHUB_RUN_ATTEMPT=" + attempt,
		}
		out, err := cmd.CombinedOutput()
		if (err == nil) != wantOK {
			t.Fatalf("ref %q, attempt %q: %v %s", ref, attempt, err, out)
		}
		if !wantOK {
			return ""
		}
		s := string(out)
		if !regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`).MatchString(s) ||
			!strings.HasSuffix(s, "-0123456789ab-attempt"+attempt) {
			t.Fatalf("invalid image tag %q (%d bytes)", s, len(s))
		}
		return s
	}

	for _, ref := range []string{"main", "v1.2.3", "release--4", strings.Repeat("a", 106)} {
		if got := tag(ref, "1", true); got != ref+"-0123456789ab-attempt1" {
			t.Errorf("changed valid short name %q", got)
		}
	}
	long := strings.Repeat("a", 200)
	korean := "RIID-9209-" + strings.Repeat("기기-연결-", 12)
	seen := map[string]bool{}
	for _, ref := range []string{long + "a", long + "b", korean + "가", korean + "나", "한글", "a/b", "a-b", ".branch"} {
		got := tag(ref, "1234", true)
		if seen[got] || got != tag(ref, "1234", true) {
			t.Errorf("colliding or unstable image tag for %q", ref)
		}
		seen[got] = true
	}
	tag("latest", "1", false)
	tag("latest-branch", "1", false)
	tag("main", "invalid", false)
	tag("main", strings.Repeat("9", 128), false)
}
