package skill

import (
	"strings"
	"testing"
)

func TestBodyStripsFrontmatter(t *testing.T) {
	body := Body()
	if strings.HasPrefix(strings.TrimSpace(body), "---") {
		t.Error("Body() should not start with YAML frontmatter")
	}
	if strings.Contains(body, "description:") {
		t.Error("Body() should not contain frontmatter keys")
	}
	if !strings.Contains(body, "Vipps MobilePay CLI") {
		t.Errorf("Body() missing expected heading; got start: %.40q", body)
	}
}

func TestContentHasFrontmatter(t *testing.T) {
	if !strings.HasPrefix(Content(), "---") {
		t.Error("Content() should retain the YAML frontmatter")
	}
	if !strings.Contains(Content(), "name: "+Name) {
		t.Errorf("Content() should declare the skill name %q", Name)
	}
}
