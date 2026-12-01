package riidoaiserver

import "testing"

func TestThreadMessageDeniesOnlyExplicitToolDecision(t *testing.T) {
	for _, body := range []string{"거절합니다", "<p>거절합니다!</p>", "DENY.", "reject", "<p>" + mentionHTML("agent-public-openclaw") + " 거절합니다</p>"} {
		if !threadMessageDeniesToolApproval(body) {
			t.Errorf("explicit denial was not recognized: %q", body)
		}
	}
	for _, body := range []string{"", "승인합니다", "거절합니다?", "거절해도 될까요?", "거절합니다 다음 작업을 진행해줘", "Do not reject this request", "<blockquote>거절합니다</blockquote>", "<pre>deny</pre>", "<p><code>reject</code></p>", "`deny`", "> deny"} {
		if threadMessageDeniesToolApproval(body) {
			t.Errorf("non-decision was treated as denial: %q", body)
		}
	}
}

func TestThreadMessageInlineQuotationIsNotToolDenial(t *testing.T) {
	if threadMessageDeniesToolApproval("<p><q>deny</q></p>") {
		t.Fatal("inline quotation must not decide a pending request")
	}
}
