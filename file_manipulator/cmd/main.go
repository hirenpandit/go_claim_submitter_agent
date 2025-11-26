package main

import (
	"fmt"
	"log"
	"os"

	files "com.hiren/go_claim_submitter_agent/file_manipulator/pkg/files"
	styles "com.hiren/go_claim_submitter_agent/file_manipulator/pkg/style"
	tea "github.com/charmbracelet/bubbletea"
)

type mode int

const (
	DIR mode = iota
	ERROR
	RETRY
	RENAME
	EXIT
	COMPLETE
)

type modle struct {
	dir        string
	defaultDir string
	renameTo   string
	errMsg     string
	isSuccess  bool
	files      []string
	cmd        string
	currMode   mode
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func initialModel() *modle {

	return &modle{
		dir:        "",
		defaultDir: "/Users/hirenpandit/Downloads",
		renameTo:   "",
		errMsg:     "",
		currMode:   DIR,
	}
}

func (m *modle) Init() tea.Cmd {
	return nil
}

func (m *modle) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if m.currMode == DIR {
				files, err := files.ExtractFiles(m.dir)
				if err != nil {
					m.errMsg = err.Error()
					m.currMode = ERROR
					break
				}
				m.isSuccess = true
				m.files = files
				m.currMode = RENAME
			}

			if m.currMode == ERROR {
				if m.cmd == "N" {
					m.currMode = EXIT
					os.Exit(1)
				} else if m.cmd == "Y" {
					m.reset()
					m.currMode = DIR
					break
				}

			}

			if m.currMode == RENAME && len(m.renameTo) > 0 {
				files, err := files.RenameFilesTo(m.dir, m.renameTo)
				if err != nil {
					m.currMode = EXIT
					log.Printf("Error renaming files %v", err)
					break
				}
				m.currMode = COMPLETE
				m.files = files
			}

		case "backspace":
			if m.currMode == DIR {
				m.dir = m.dir[:len(m.dir)-1]
			}
			if m.currMode == ERROR && len(m.cmd) > 0 {
				m.cmd = m.cmd[:len(m.cmd)-1]
			}
			if m.currMode == RENAME && len(m.renameTo) > 0 {
				m.renameTo = m.renameTo[:len(m.renameTo)-1]
			}
		case "ctrl+c":
			m.currMode = EXIT
			return m, tea.Quit

		default:
			if m.currMode == ERROR {
				m.cmd += msg.String()
				break
			}
			if m.currMode == RENAME {
				m.renameTo += msg.String()
				break
			}
			m.dir = m.dir + msg.String()
		}
	}

	return m, nil
}

func (m *modle) View() string {

	style := styles.MainStyle()
	errorStyle := styles.ErroStyle()
	tryAgainStyle := styles.TyrAgainStyle()

	s := "Directory location ?\n"

	s += "location: "
	if len(m.dir) == 0 {
		m.dir = m.defaultDir
	}
	s += m.dir + "\n"

	switch m.currMode {
	case ERROR:
		s += errorStyle.Render("Error: " + m.errMsg + "\n")
		s += tryAgainStyle.Render("\nTry again ? (Y)/(N) \n")
		s += "\n" + m.cmd

	case RENAME:
		s += styles.DirectoryTree(m.dir, m.files).String()
		s += "\nRename to :" + m.renameTo
	case EXIT:
		os.Exit(1)
	case COMPLETE:
		s += styles.DirectoryTree(m.dir, m.files).String()
	}

	s += styles.Footer((int)(m.currMode))

	return style.Render(s)
}

func (m *modle) reset() {
	m.errMsg = ""
	m.isSuccess = false
	m.cmd = ""
	m.dir = ""
	m.currMode = DIR
}
