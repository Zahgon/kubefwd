package fwdtui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sirupsen/logrus"
	"github.com/txn2/kubefwd/pkg/fwdmetrics"
	"github.com/txn2/kubefwd/pkg/fwdtui/events"
)

// ListenMetrics creates a command that listens for metrics updates
func ListenMetrics(ch <-chan []fwdmetrics.ServiceSnapshot) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}

// ListenEvents creates a command that listens for kubefwd events
func ListenEvents(eventCh <-chan events.Event) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}

// ListenLogs creates a command that listens for log entries
func ListenLogs(logCh <-chan LogEntryMsg) tea.Cmd { _ = "STUB: not implemented"; return *new(tea.Cmd) }

// ListenShutdown creates a command that listens for shutdown signal
func ListenShutdown(stopCh <-chan struct{}) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}

// SendLog creates a log entry message
func SendLog(level logrus.Level, message string) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}
