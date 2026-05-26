package main

import (
	"fmt"
	"io"
	"os"
	"regexp"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"k8s.io/klog/v2"
)

var globalUsage = `Bulk forward Kubernetes services for local development.

Each forwarded service gets its own unique loopback IP (127.x.x.x), allowing
multiple services to use the same port simultaneously. Service names are added
to /etc/hosts for transparent access using cluster service names.

Modes:
  Idle Mode:    Run without -n/--namespace; API enabled, no namespaces forwarded
  Namespace:    Forward all services from specified namespace(s)
  All:          Forward services from all namespaces (--all-namespaces)

The REST API (http://kubefwd.internal/) is auto-enabled in idle mode and allows
adding/removing namespaces and services dynamically.

Subcommands:
  mcp           Start MCP server for AI assistant integration (no sudo needed)
  version       Show version information`
var Version = "0.0.0"

// KlogWriter captures klog output and reformats it through logrus
type KlogWriter struct{}

// throttleRegex matches k8s client-side throttling messages
var throttleRegex = regexp.MustCompile(`Waited for ([\d.]+)s due to client-side throttling`)

func (w *KlogWriter) Write(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Skip empty lines and trace detail lines

// Extract and reformat throttling messages

// Skip trace headers and request noise

// Skip generic "lost connection" messages (lack useful context)

// Log any other unexpected klog messages at debug level

func init() {
	// Redirect k8s client-go klog output through our formatter
	klog.InitFlags(nil)
	klog.SetOutput(&KlogWriter{})
	klog.LogToStderr(false)

	// quiet version
	args := os.Args[1:]
	if len(args) == 2 && args[0] == "version" && args[1] == "quiet" {
		fmt.Println(Version)
		os.Exit(0)
	}

	log.SetOutput(&LogOutputSplitter{})
	if len(args) > 0 && (args[0] == "completion" || args[0] == "__complete" || args[0] == "mcp") {
		log.SetOutput(io.Discard)
	}
}

func newRootCmd() *cobra.Command { _ = "STUB: not implemented"; return nil }

// Pass version to services package for TUI header

// Pass version to mcp package

type LogOutputSplitter struct{}

func (splitter *LogOutputSplitter) Write(p []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// isTUIMode checks if --tui flag is present in args
func isTUIMode() bool { _ = "STUB: not implemented"; return false }

// isMCPMode checks if running the mcp subcommand
func isMCPMode() bool { _ = "STUB: not implemented"; return false }

// Stop at first non-flag argument

// isKnownSubcommand checks if arg is a known subcommand
func isKnownSubcommand(arg string) bool { _ = "STUB: not implemented"; return false }

func main() {
	log.SetFormatter(&log.TextFormatter{
		FullTimestamp:   true,
		ForceColors:     true,
		TimestampFormat: "15:04:05",
	})

	// If no subcommand provided, default to "svc" (services command)
	// This enables `sudo -E kubefwd` to work directly as idle mode
	args := os.Args[1:]
	if len(args) == 0 || (len(args) > 0 && !isKnownSubcommand(args[0])) {
		// No args, or first arg is a flag/unknown - prepend "svc"
		os.Args = append([]string{os.Args[0], "svc"}, args...)
	}

	// Only print banner in non-TUI, non-MCP mode
	if !isTUIMode() && !isMCPMode() {
		log.Print(` _          _           __             _`)
		log.Print(`| | ___   _| |__   ___ / _|_      ____| |`)
		log.Print(`| |/ / | | | '_ \ / _ \ |_\ \ /\ / / _  |`)
		log.Print(`|   <| |_| | |_) |  __/  _|\ V  V / (_| |`)
		log.Print(`|_|\_\\__,_|_.__/ \___|_|   \_/\_/ \__,_|`)
		log.Print("")
		log.Printf("Version %s", Version)
		log.Print("https://kubefwd.com")
		log.Print("")
	}

	cmd := newRootCmd()

	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
