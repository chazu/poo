// Package game holds the poo rules. It has no terminal code, so tests can
// call it directly.
package game

import "github.com/chazu/poo/internal/level"

// Dir is a direction of movement.
type Dir int

// Directions.
const (
	Up Dir = iota
	Down
	Left
	Right
)

// delta returns the change in position for one step in direction d.
func (d Dir) delta() level.Pos {
	switch d {
	case Up:
		return level.Pos{X: 0, Y: -1}
	case Down:
		return level.Pos{X: 0, Y: 1}
	case Left:
		return level.Pos{X: -1, Y: 0}
	default:
		return level.Pos{X: 1, Y: 0}
	}
}

// Result says what a move did.
type Result struct {
	Moved  bool // the beetle changed cells
	Pushed bool // the beetle pushed a ball
}

// Move moves the beetle one cell in direction d and returns the new state.
// It never changes l. If the move is blocked, it returns l and a zero Result.
//
// Rules: a wall blocks the beetle. If the next cell holds a ball, the beetle
// pushes it one cell, but only when the cell past the ball is not a wall and
// holds no ball. The beetle cannot pull.
func Move(l *level.Level, d Dir) (*level.Level, Result) {
	step := d.delta()
	next := add(l.Beetle, step)
	if l.At(next) == level.Wall {
		return l, Result{}
	}
	if !l.Balls[next] {
		n := l.Clone()
		n.Beetle = next
		return n, Result{Moved: true}
	}
	past := add(next, step)
	if l.At(past) == level.Wall || l.Balls[past] {
		return l, Result{}
	}
	n := l.Clone()
	delete(n.Balls, next)
	n.Balls[past] = true
	n.Beetle = next
	return n, Result{Moved: true, Pushed: true}
}

// Solved reports whether every ball is on a burrow.
func Solved(l *level.Level) bool {
	for p := range l.Balls {
		if l.At(p) != level.Burrow {
			return false
		}
	}
	return true
}

func add(a, b level.Pos) level.Pos { return level.Pos{X: a.X + b.X, Y: a.Y + b.Y} }
