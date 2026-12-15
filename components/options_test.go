package components

import (
	"os"
	"strings"
	"testing"
)

// Every variant and size but the defaults has its class in the CSS.
func TestEveryOptionHasItsStyle(t *testing.T) {
	css, err := os.ReadFile("../css/liveui.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range Primary.Values() {
		if v != Primary && !strings.Contains(string(css), ".lu-button-"+string(v)+" ") && !strings.Contains(string(css), ".lu-button-"+string(v)+" {") {
			t.Errorf("no .lu-button-%s in liveui.css", v)
		}
	}
	for _, s := range Medium.Values() {
		if s != Medium && !strings.Contains(string(css), ".lu-button-"+string(s)) {
			t.Errorf("no .lu-button-%s in liveui.css", s)
		}
	}
}

func TestClasses(t *testing.T) {
	for _, c := range []struct {
		v    ButtonVariant
		s    ButtonSize
		want string
	}{
		{"", "", "lu-button"},
		{Primary, Medium, "lu-button"},
		{Outline, Small, "lu-button lu-button-outline lu-button-sm"},
		{Destructive, IconOnly, "lu-button lu-button-destructive lu-button-icon"},
	} {
		b := Button{Variant: c.v, Size: c.s}
		if got := b.Classes(); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.v, c.s, got, c.want)
		}
	}
}
