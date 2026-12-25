package extensionview

import (
	"strings"
	"testing"
)

func TestDocument(t *testing.T) {
	s := document(Page{JS: "</script><img src=x>", CSS: "</style>", Name: "</script>"})
	if strings.Count(s, "</script>") != 1 || strings.Count(s, "</style>") != 1 || !strings.Contains(s, "connect-src 'none'") || strings.Contains(s, "__BUNDLE__") || strings.Contains(s, "window.go.") {
		t.Fatal("unsafe document")
	}
	if s == document(Page{JS: "</script><img src=x>", CSS: "</style>", Name: "</script>"}) {
		t.Fatal("reused nonce")
	}
}
