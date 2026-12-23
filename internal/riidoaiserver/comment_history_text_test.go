package riidoaiserver

import (
	"strings"
	"testing"
)

func TestCommentHistoryMarkdownRedaction(t *testing.T) {
	for _, prefix := range []string{"/Users/", "/tmp/", "/var/folders/", "/private/var/", "/Us<riido_log>hidden<end>ers/"} {
		for _, pattern := range []string{"[file](file://PREFIXsensitive)", "<PREFIXsensitive>", "see PREFIXsensitive"} {
			msg := strings.ReplaceAll(pattern, "PREFIX", prefix)
			if got := clientVisibleTaskThreadText(msg); strings.Contains(got, "sensitive") || strings.Contains(got, "hidden") {
				t.Fatal(got)
			}
		}
	}
	for _, pair := range [][2]string{{"[click allow]", clientMessageThreadConfirmation}, {"[token quota exceeded]", clientMessageCloudCreditInsufficient}, {"[failed to authenticate]", clientMessageProviderAuthFailed}, {"[docs](https://example.org)", "[docs](https://example.org)"}} {
		if got := clientVisibleTaskThreadText(pair[0]); got != pair[1] {
			t.Fatal(got)
		}
	}
}
