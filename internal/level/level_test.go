package level

import (
	"strings"
	"testing"
)

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantErr string
	}{
		{"empty file", "", "file is empty"},
		{"only newlines", "\n\n", "file is empty"},
		{"no beetle", "#o O#", "no beetle"},
		{"two beetles", "#bbO#", "2 beetles"},
		{"beetle and beetle on burrow", "#b+o#", "2 beetles"},
		{"more balls than burrows", "#boo O#", "more balls (2) than burrows (1)"},
		{"unknown character", "#bx#", "row 1 col 3: unknown character 'x'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse("t", []byte(tt.in))
			if err == nil {
				t.Fatalf("Parse(%q) error = nil, want %q", tt.in, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Parse(%q) error = %q, want it to contain %q", tt.in, err, tt.wantErr)
			}
		})
	}
}

func TestParseAndRender(t *testing.T) {
	in := "####\n#+@#\n# .o O\r\n#"
	l, err := Parse("t", []byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if l.W != 6 || l.H != 4 {
		t.Errorf("size = %dx%d, want 6x4", l.W, l.H)
	}
	if l.Beetle != (Pos{1, 1}) {
		t.Errorf("Beetle = %v, want {1 1}", l.Beetle)
	}
	if len(l.Balls) != 2 || !l.Balls[Pos{2, 1}] || !l.Balls[Pos{3, 2}] {
		t.Errorf("Balls = %v, want {2 1} and {3 2}", l.Balls)
	}
	// Render pads short rows with floor and draws '.' as a space.
	want := "####  \n#+@#  \n#  o O\n#     \n"
	if got := l.Render(); got != want {
		t.Errorf("Render = %q, want %q", got, want)
	}
	if l.At(Pos{-1, 0}) != Wall || l.At(Pos{0, 99}) != Wall {
		t.Error("At outside the grid should be Wall")
	}
}

func TestCloneIsDeep(t *testing.T) {
	l, err := Parse("t", []byte("#bo O#"))
	if err != nil {
		t.Fatal(err)
	}
	c := l.Clone()
	delete(c.Balls, Pos{2, 0})
	c.Beetle = Pos{3, 0}
	if !l.Balls[Pos{2, 0}] || l.Beetle != (Pos{1, 0}) {
		t.Error("changing the clone changed the original")
	}
}

func TestAllLoadsBuiltInLevels(t *testing.T) {
	levels, err := All()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, l := range levels {
		names = append(names, l.Name)
	}
	if got := strings.Join(names, ","); got != "01,02,03" {
		t.Errorf("level names = %s, want 01,02,03", got)
	}
}
