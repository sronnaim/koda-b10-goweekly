package menu

import (
	"fmt"
	"strings"
)

type MenuItem struct {
	cmd  string
	desc string
	fn   func()
}

func NewMenuItem(cmd, desc string, fn func()) MenuItem {
	return MenuItem{
		cmd:  cmd,
		desc: desc,
		fn:   fn,
	}
}

type Menu struct {
	items map[string]MenuItem
}

func NewMenu(items []MenuItem) *Menu {
	mis := make(map[string]MenuItem)

	for _, mi := range items {
		mis[mi.cmd] = mi
	}

	return &Menu{
		items: mis,
	}
}

func (m *Menu) AddItem(item MenuItem) {
	_, exists := m.items[item.cmd]

	if exists {
		return
	}

	m.items[item.cmd] = item
}

func (m *Menu) Run(cmd string) (bool, error) {
	if cmd == "exit" {
		return true, nil
	}

	if cmd == "help" {
		m.PrintMenu()
		return false, nil
	}

	_, exists := m.items[cmd]

	if !exists {
		return false, fmt.Errorf("unknown command")
	}

	m.items[cmd].fn()

	return false, nil
}

func (m *Menu) PrintMenu() {
	mStr := strings.Builder{}
	for i := range m.items {
		mStr.WriteString(fmt.Sprintf("%s\t\t%s\n", m.items[i].cmd, m.items[i].desc))
	}

	mStr.WriteString("exit\t\tExit program\n")
	mStr.WriteString("help\t\tPrint help\n")

	fmt.Print(mStr.String())
}
