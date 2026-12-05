package cmd

import (
	"context"
	"errors"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-isatty"

	"github.com/hillfolk/pzbackup/internal/progress"
)

// useTUI reports whether to render the Bubble Tea UI: only on a real terminal
// and when --no-tui was not given.
func useTUI() bool { return !noTUI && isatty.IsTerminal(os.Stdout.Fd()) }

// runHandler runs h with the TUI on a terminal, or plain stderr lines otherwise.
func runHandler(ctx context.Context, title string, h progress.Handler) error {
	if !useTUI() {
		return h.Handle(ctx, progress.NewPlainReporter(os.Stderr))
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	p := tea.NewProgram(progress.NewModel(title), tea.WithContext(ctx))
	reporter := progress.NewTUIReporter(p)

	errCh := make(chan error, 1)
	go func() { errCh <- h.Handle(ctx, reporter) }()

	if _, err := p.Run(); err != nil && !errors.Is(err, tea.ErrProgramKilled) {
		return err
	}
	// The user may have quit the TUI (q / ctrl-c) mid-run: cancel the handler
	// and wait for it so a half-written zip is cleaned up before we exit.
	cancel()
	if err := <-errCh; err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

type reporter = progress.Reporter

// handlerFunc adapts a closure to progress.Handler.
type handlerFunc func(ctx context.Context, r reporter) error

func (f handlerFunc) Handle(ctx context.Context, r reporter) error { return f(ctx, r) }
