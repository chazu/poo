// Package level parses poo level files and draws a level as text.
//
// A level file is a grid of characters, one row per line:
//
//	'#'      wall
//	' ', '.' floor
//	'b'      beetle
//	'o'      dung ball
//	'O'      empty burrow
//	'@'      ball on a burrow
//	'+'      beetle on a burrow
//
// Rows can have different lengths. Cells past the end of a row are floor.
package level

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

//go:embed levels/*.txt
var files embed.FS

// Tile is the fixed part of a cell. Balls and the beetle move over tiles.
type Tile byte

// Tile kinds.
const (
	Floor Tile = iota
	Wall
	Burrow
)

// Pos is a cell position. X is the column and Y is the row.
type Pos struct{ X, Y int }

// Level is one puzzle: fixed tiles plus the beetle and ball positions.
type Level struct {
	Name   string
	W, H   int
	tiles  []Tile
	Beetle Pos
	Balls  map[Pos]bool
}

// At returns the tile at p. A cell outside the grid is a wall.
func (l *Level) At(p Pos) Tile {
	if p.X < 0 || p.Y < 0 || p.X >= l.W || p.Y >= l.H {
		return Wall
	}
	return l.tiles[p.Y*l.W+p.X]
}

// Clone returns a deep copy, so a caller can change it without changing l.
func (l *Level) Clone() *Level {
	c := *l
	c.Balls = make(map[Pos]bool, len(l.Balls))
	for p := range l.Balls {
		c.Balls[p] = true
	}
	return &c // tiles never change, so c shares them with l
}

// Parse reads a level from the text of a level file.
func Parse(name string, data []byte) (*Level, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	rows := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(rows) == 1 && rows[0] == "" {
		return nil, fmt.Errorf("level %s: file is empty", name)
	}

	l := &Level{Name: name, H: len(rows), Balls: map[Pos]bool{}}
	for _, r := range rows {
		l.W = max(l.W, len(r))
	}
	l.tiles = make([]Tile, l.W*l.H)

	beetles, burrows := 0, 0
	for y, r := range rows {
		for x := 0; x < len(r); x++ {
			p := Pos{x, y}
			tile := Floor
			switch c := r[x]; c {
			case ' ', '.':
			case '#':
				tile = Wall
			case 'b':
				l.Beetle = p
				beetles++
			case 'o':
				l.Balls[p] = true
			case 'O':
				tile = Burrow
			case '@':
				tile = Burrow
				l.Balls[p] = true
			case '+':
				tile = Burrow
				l.Beetle = p
				beetles++
			default:
				return nil, fmt.Errorf("level %s: row %d col %d: unknown character %q", name, y+1, x+1, c)
			}
			if tile == Burrow {
				burrows++
			}
			l.tiles[y*l.W+x] = tile
		}
	}

	switch {
	case beetles == 0:
		return nil, fmt.Errorf("level %s: no beetle", name)
	case beetles > 1:
		return nil, fmt.Errorf("level %s: %d beetles, want 1", name, beetles)
	case len(l.Balls) > burrows:
		return nil, fmt.Errorf("level %s: more balls (%d) than burrows (%d)", name, len(l.Balls), burrows)
	}
	return l, nil
}

// Render draws the level as text, one row per line.
func (l *Level) Render() string {
	var b strings.Builder
	for y := 0; y < l.H; y++ {
		for x := 0; x < l.W; x++ {
			p := Pos{x, y}
			burrow := l.At(p) == Burrow
			switch {
			case p == l.Beetle && burrow:
				b.WriteByte('+')
			case p == l.Beetle:
				b.WriteByte('b')
			case l.Balls[p] && burrow:
				b.WriteByte('@')
			case l.Balls[p]:
				b.WriteByte('o')
			case burrow:
				b.WriteByte('O')
			case l.At(p) == Wall:
				b.WriteByte('#')
			default:
				b.WriteByte(' ')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// All parses the embedded level files in name order.
func All() ([]*Level, error) {
	names, err := fs.Glob(files, "levels/*.txt")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	levels := make([]*Level, 0, len(names))
	for _, n := range names {
		data, err := files.ReadFile(n)
		if err != nil {
			return nil, err
		}
		l, err := Parse(strings.TrimSuffix(strings.TrimPrefix(n, "levels/"), ".txt"), data)
		if err != nil {
			return nil, err
		}
		levels = append(levels, l)
	}
	if len(levels) == 0 {
		return nil, fmt.Errorf("no levels found")
	}
	return levels, nil
}
