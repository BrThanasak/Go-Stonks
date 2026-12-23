package lang

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestThaiCatalog(t *testing.T) {
	Set("th-TH")
	defer Set("")
	verbs := regexp.MustCompile(`%[-+#0]*[0-9.*]*[a-zA-Z%]|\{\{[^}]+\}\}`)
	for k, e := range en {
		tr, ok := th[k]
		if !ok || tr == "" || hasHan(tr) || T(k) != tr {
			t.Errorf("missing or invalid %q: %q", k, tr)
		}
		if !slices.Equal(verbs.FindAllString(e, -1), verbs.FindAllString(tr, -1)) {
			t.Errorf("parameters differ: %q => %q", e, tr)
		}
	}
	if !Thai() || English() || T("语言") != "ภาษา" || !strings.Contains(F("版本 %s", "1.0"), "1.0") {
		t.Fatal("Thai locale selection")
	}
}
