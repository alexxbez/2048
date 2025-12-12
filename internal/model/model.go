package model

import (
	"github.com/alexxbez/2048/internal/logic"

	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	board *logic.Board
}

func NewModel() *Model {
	return &Model{board: logic.NewBoard()}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			m.board.ShiftUp()
		case "down", "j":
			m.board.ShiftDown()
		case "left", "h":
			m.board.ShiftLeft()
		case "right", "l":
			m.board.ShiftRight()
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) View() string {
	str := "╭──────┬──────┬──────┬──────╮\n"
	for y := 0; y < 4; y++ {
		str += "│"
		for x := 0; x < 4; x++ {
			num := m.board.GetStrCell(x, y)
			if num == "0" {
				str += "      │"
				continue
			}
			length := len(num)
			str += " "
			for i := 0; i < 4-length; i++ {
				str += " "
			}
			str += num
			str += " │"
		}
		str += "\n"
		if y != 4-1 {
			str += "├──────┼──────┼──────┼──────┤\n"
		}
	}
	str += "╰──────┴──────┴──────┴──────╯"
	return str
}

func Run() {
	p := tea.NewProgram(NewModel())
	if _, err := p.Run(); err != nil {
		panic(err)
	}
}

//╭──────┬──────┬──────┬──────╮
//│      │      │ 2048 │   64 │
//├──────┼──────┼──────┼──────┤
//│      │   2  │    4 │      │
//├──────┼──────┼──────┼──────┤
//│      │      │      │      │
//├──────┼──────┼──────┼──────┤
//│      │   8  │    8 │      │
//╰──────┴──────┴──────┴──────╯
