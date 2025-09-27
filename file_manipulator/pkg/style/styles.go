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

func Footer(mode int) string {
	style := lipgloss.NewStyle().
		Width(40).
		Background(lipgloss.Color("#27e98eff")).
		Foreground(lipgloss.Color("#0d0d0dff")).
		Height(1).
		MarginTop(5).Align(lipgloss.Left)

	statusStyle := style.Render(status(mode).String())
	quitTextStyle := style.Render(quitText().String())

	styles := []string{statusStyle}
	if mode == 1 {
		tryAgainStyle := style.Render(tryAgainText().String())
		styles = append(styles, tryAgainStyle)
	}
	styles = append(styles, quitTextStyle)

	return lipgloss.JoinHorizontal(0, styles...)
}

func quitText() lipgloss.Style {
	return lipgloss.NewStyle().
		Align(lipgloss.Right).
		Padding(0, 1).
		SetString("Press ctrl+c to quit!")
}

func status(mode int) lipgloss.Style {
	var status string
	switch mode {
	case 0:
		status = "DIRECTORY"
	case 1:
		status = "ERROR"
	case 2:
		status = "RETRY"
	case 3:
		status = "RENAME"
	case 4:
		status = "EXIT"
	case 5:
		status = "DONE"
	}
	return lipgloss.NewStyle().
		Background(lipgloss.Color("#ed6de5ff")).
		Foreground(lipgloss.Color("#faf7f7ff")).SetString(status)
}

func tryAgainText() lipgloss.Style {
	return lipgloss.NewStyle().Align(lipgloss.Left).Padding(0, 1, 0, 1).SetString("Try again ? (Y)es/(N)o")
}
