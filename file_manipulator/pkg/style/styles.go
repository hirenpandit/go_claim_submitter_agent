package styles

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/tree"
)

func MainStyle() lipgloss.Style {
	//  Set a rounded, yellow-on-purple border to the top and left
	return lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("228")).
		BorderBackground(lipgloss.Color("63")).
		BorderTop(true).
		BorderLeft(true).
		PaddingBottom(2)

}

func ErroStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#de4045ff"))
}

func TyrAgainStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#6fd7aeff"))
}

func DirectoryTree(dir string, files []string) *tree.Tree {
	enumeratorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("63")).MarginRight(1)
	rootStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("35"))
	itemStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	t := tree.Root(dir)
	for _, c := range files {
		t.Child(c)
	}
	t.Enumerator(tree.RoundedEnumerator)
	t.EnumeratorStyle(enumeratorStyle)
	t.RootStyle(rootStyle)
	t.ItemStyle(itemStyle)
	return t
}
