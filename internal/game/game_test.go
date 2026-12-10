package game

import (
	"fmt"
	"sort"
	"testing"

	"github.com/chazu/poo/internal/level"
)

func mustParse(t *testing.T, s string) *level.Level {
	t.Helper()
	l, err := level.Parse("test", []byte(s))
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return l
}

func TestMove(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		dir    Dir
		want   string
		result Result
	}{
		{"walk onto floor", "#b  O o#", Right, "# b O o#\n", Result{Moved: true}},
		{"walk into wall", "#b o O#", Left, "#b o O#\n", Result{}},
		{"walk off grid edge", "b o O", Left, "b o O\n", Result{}},
		{"walk onto empty burrow", "#bO o#", Right, "# + o#\n", Result{Moved: true}},
		{"push ball onto floor", "#bo  O#", Right, "# bo O#\n", Result{Moved: true, Pushed: true}},
		{"push ball onto burrow", "#boO#", Right, "# b@#\n", Result{Moved: true, Pushed: true}},
		{"push ball off burrow", "#b@ #", Right, "# +o#\n", Result{Moved: true, Pushed: true}},
		{"push ball into wall", "#O bo#", Right, "#O bo#\n", Result{}},
		{"push two balls", "#boo OO#", Right, "#boo OO#\n", Result{}},
		{"push ball onto ball on burrow", "#bo@ O#", Right, "#bo@ O#\n", Result{}},
		{"cannot pull", "#Oob #", Right, "#Oo b#\n", Result{Moved: true}},
		{"push up", "#\nO\no\nb\n#", Up, "#\n@\nb\n \n#\n", Result{Moved: true, Pushed: true}},
		{"push down", "#\nb\no\nO\n#", Down, "#\n \nb\n@\n#\n", Result{Moved: true, Pushed: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := mustParse(t, tt.in)
			before := l.Render()
			got, r := Move(l, tt.dir)
			if g := got.Render(); g != tt.want {
				t.Errorf("Move result grid = %q, want %q", g, tt.want)
			}
			if r != tt.result {
				t.Errorf("Move result = %+v, want %+v", r, tt.result)
			}
			if l.Render() != before {
				t.Errorf("Move changed its input: %q became %q", before, l.Render())
			}
		})
	}
}

func TestSolved(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"#b@#", true},
		{"#b@@O#", true}, // spare burrow is fine
		{"#bo O#", false},
		{"#b@ oO#", false},
	}
	for _, tt := range tests {
		if got := Solved(mustParse(t, tt.in)); got != tt.want {
			t.Errorf("Solved(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestSessionUndo(t *testing.T) {
	start := mustParse(t, "#b o O#")
	s := NewSession(start)
	if s.Undo() {
		t.Fatal("Undo on a new session = true, want false")
	}

	s.Move(Right) // walk
	s.Move(Right) // push
	s.Move(Left)  // walk back, no pull
	s.Move(Left)  // walk
	if s.Moves != 4 || s.Pushes != 1 {
		t.Fatalf("after 4 moves: Moves=%d Pushes=%d, want 4 and 1", s.Moves, s.Pushes)
	}
	if r := s.Move(Left); r.Moved || s.Moves != 4 {
		t.Fatalf("blocked move was counted: %+v Moves=%d", r, s.Moves)
	}

	s.Undo()
	s.Undo()
	if got, want := s.Cur.Render(), "#  boO#\n"; got != want {
		t.Fatalf("after 2 undos grid = %q, want %q", got, want)
	}
	if !s.Undo() {
		t.Fatal("Undo of the push = false, want true")
	}
	if got, want := s.Cur.Render(), "# bo O#\n"; got != want {
		t.Errorf("after undoing the push grid = %q, want %q", got, want)
	}
	if s.Moves != 1 || s.Pushes != 0 {
		t.Errorf("after undoing the push: Moves=%d Pushes=%d, want 1 and 0", s.Moves, s.Pushes)
	}
}

func TestSessionRestart(t *testing.T) {
	start := mustParse(t, "#b o O#")
	s := NewSession(start)
	s.Move(Right)
	s.Move(Right)
	s.Restart()
	if got, want := s.Cur.Render(), start.Render(); got != want {
		t.Errorf("after Restart grid = %q, want %q", got, want)
	}
	if s.Moves != 0 || s.Pushes != 0 || s.Undo() {
		t.Errorf("after Restart: Moves=%d Pushes=%d and Undo should be false", s.Moves, s.Pushes)
	}
}

// TestBuiltInLevelsSolvable runs a breadth-first search over Move for each
// built-in level and fails if a level cannot be cleared.
func TestBuiltInLevelsSolvable(t *testing.T) {
	levels, err := level.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range levels {
		t.Run(l.Name, func(t *testing.T) {
			if n := shortestSolution(l); n < 0 {
				t.Errorf("level %s has no solution", l.Name)
			} else {
				t.Logf("level %s: shortest solution %d moves", l.Name, n)
			}
		})
	}
}

// shortestSolution returns the fewest moves that clear l, or -1.
func shortestSolution(l *level.Level) int {
	type node struct {
		l     *level.Level
		depth int
	}
	seen := map[string]bool{stateKey(l): true}
	queue := []node{{l, 0}}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if Solved(n.l) {
			return n.depth
		}
		for d := Up; d <= Right; d++ {
			next, r := Move(n.l, d)
			if !r.Moved {
				continue
			}
			if k := stateKey(next); !seen[k] {
				seen[k] = true
				queue = append(queue, node{next, n.depth + 1})
			}
		}
	}
	return -1
}

func stateKey(l *level.Level) string {
	balls := make([]string, 0, len(l.Balls))
	for p := range l.Balls {
		balls = append(balls, fmt.Sprint(p))
	}
	sort.Strings(balls)
	return fmt.Sprint(l.Beetle, balls)
}
