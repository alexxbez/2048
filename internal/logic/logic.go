package logic

import (
	"fmt"
	"math/rand/v2"
)

type Board struct {
	values [16]int
	empty  []int
}

func NewBoard() *Board {
	values := [16]int{}
	empty := make([]int, 16)
	for i := 0; i < 16; i++ {
		values[i] = 0
		empty[i] = i
	}
	board := Board{values: values, empty: empty}
	board.SpawnCell()
	return &board
}

func (b Board) GetCell(x, y int) int {
	return b.values[4*y+x]
}

func (b Board) GetStrCell(x, y int) string {
	return fmt.Sprint(b.values[4*y+x])
}

func (b *Board) SetCell(x, y int, value int) {
	b.values[4*y+x] = value
}

func (b *Board) SpawnCell() {
	cell := rand.IntN(len(b.empty))
	b.values[b.empty[cell]] = 2
}

func (b *Board) ShiftLeft() {
	for y := 0; y < 4; y++ {
		stack := NewStack()
		for x := 3; x >= 0; x-- {
			stack.Push(b.GetCell(x, y))
		}
		line := stack.GetShiftedLine()
		for x := 0; x < 4; x++ {
			b.SetCell(x, y, line[x])
		}
	}
	b.recomputeEmpty()
	b.SpawnCell()
}

func (b *Board) ShiftRight() {
	for y := 0; y < 4; y++ {
		stack := NewStack()
		for x := 0; x < 4; x++ {
			stack.Push(b.GetCell(x, y))
		}
		line := stack.GetShiftedLine()
		for x := 3; x >= 0; x-- {
			b.SetCell(x, y, line[3-x])
		}
	}
	b.recomputeEmpty()
	b.SpawnCell()
}

func (b *Board) ShiftUp() {
	for x := 0; x < 4; x++ {
		stack := NewStack()
		for y := 3; y >= 0; y-- {
			stack.Push(b.GetCell(x, y))
		}
		line := stack.GetShiftedLine()
		for y := 0; y < 4; y++ {
			b.SetCell(x, y, line[y])
		}
	}
	b.recomputeEmpty()
	b.SpawnCell()
}

func (b *Board) ShiftDown() {
	for x := 0; x < 4; x++ {
		stack := NewStack()
		for y := 0; y < 4; y++ {
			stack.Push(b.GetCell(x, y))
		}
		line := stack.GetShiftedLine()
		for y := 3; y >= 0; y-- {
			b.SetCell(x, y, line[3-y])
		}
	}
	b.recomputeEmpty()
	b.SpawnCell()
}

func (b *Board) recomputeEmpty() {
	b.empty = b.empty[:0]
	for i := 0; i < 16; i++ {
		if b.values[i] == 0 {
			b.empty = append(b.empty, i)
		}
	}
}

// [ ] [ ] [ ] [ ]
// [ ] [ ] [ ] [ ]
// [ ] [ ] [ ] [ ]
// [ ] [ ] [ ] [ ]

type stack struct {
	values []int
}

func NewStack() *stack {
	return &stack{}
}

func (s *stack) Push(value int) {
	s.values = append(s.values, value)
}

func (s *stack) Pop() (value int, err error) {
	if len(s.values) == 0 {
		return 0, fmt.Errorf("stack is empty")
	}
	value = s.values[len(s.values)-1]
	s.values = s.values[:len(s.values)-1]
	return value, nil
}

func (s stack) IsEmpty() bool {
	return len(s.values) == 0
}

func (s stack) GetShiftedLine() [4]int {
	endingPosition := [4]int{}
	lastIndex := 0
	for !s.IsEmpty() {
		first, _ := s.Pop()
		second, err := s.Pop()
		if err != nil {
			endingPosition[lastIndex] = first
			break
		}
		if first == 0 && first == second {
			continue
		}
		if first == 0 && second != 0 {
			s.Push(second)
			continue
		}
		if first != 0 && second == 0 {
			s.Push(first)
			continue
		}
		if first == second {
			endingPosition[lastIndex] = first * 2
			lastIndex++
			continue
		}
		endingPosition[lastIndex] = first
		lastIndex++
		s.Push(second)
	}
	return endingPosition
}
