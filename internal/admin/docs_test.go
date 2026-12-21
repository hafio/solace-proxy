package admin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

func readDoc(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestOperationsDocNamesEveryMetricAndReason fails when a metric name or a
// refusal, reject or dial error reason of model is not written in backticks
// in docs/operations.md (design 9, WO-12).
func TestOperationsDocNamesEveryMetricAndReason(t *testing.T) {
	doc := readDoc(t, "operations.md")
	var names []string
	for _, id := range model.CounterIDs() {
		names = append(names, id.Def().Name)
	}
	for _, id := range model.GaugeIDs() {
		names = append(names, id.Def().Name)
	}
	for _, id := range model.HistogramIDs() {
		names = append(names, id.Def().Name)
	}
	for _, r := range model.AllRefusalReasons() {
		names = append(names, r.String())
	}
	for _, r := range model.AllRejectReasons() {
		names = append(names, r.String())
	}
	for _, r := range model.AllDialErrorReasons() {
		names = append(names, r.String())
	}
	for _, n := range names {
		if !strings.Contains(doc, "\n| `"+n+"` |") {
			t.Errorf("docs/operations.md does not name `%s` in backticks; add its entry with what the operator does about it", n)
		}
	}
}

func TestOperationsDocSaysWhatToDoAboutSourceDenied(t *testing.T) {
	doc := readDoc(t, "operations.md")
	i := strings.Index(doc, "| `source-denied` |")
	if i < 0 {
		t.Fatal("no table row for `source-denied`")
	}
	row, _, _ := strings.Cut(doc[i:], "\n")
	if !strings.Contains(row, "allow_sources") {
		t.Errorf("the source-denied row does not name allow_sources: %s", row)
	}
}

func TestDocsArePlainASCII(t *testing.T) {
	for _, name := range []string{"operations.md", "security.md"} {
		for i, c := range []byte(readDoc(t, name)) {
			if c > 0x7e || (c < 0x20 && c != '\n' && c != '\r') {
				t.Errorf("docs/%s byte %d is not plain ASCII (%#x)", name, i, c)
				break
			}
		}
	}
}
