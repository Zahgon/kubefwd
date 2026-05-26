package services

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/txn2/kubefwd/pkg/fwdapi"
	"github.com/txn2/kubefwd/pkg/fwdcfg"
	"github.com/txn2/kubefwd/pkg/fwdns"
	"github.com/txn2/kubefwd/pkg/fwdport"
	"github.com/txn2/kubefwd/pkg/fwdtui"
	"github.com/txn2/txeh"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilRuntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/kubernetes"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// cmdline arguments
var namespaces []string
var contexts []string
var verbose bool
var domain string
var mappings []string
var isAllNs bool
var fwdConfigurationPath string
var fwdReservations []string
var timeout int
var hostsPath string
var refreshHostsBackup bool
var purgeStaleIps bool
var resyncInterval time.Duration
var retryInterval time.Duration
var tuiMode bool
var apiMode bool
var autoReconnect bool
var themeOverride string

// Version is set by the main package
var Version string

// defaultHostsPath returns the OS-appropriate hosts file path
func defaultHostsPath() string { _ = "STUB: not implemented"; return "" }

func init() {
	// override error output from k8s.io/apimachinery/pkg/util/runtime
	utilRuntime.ErrorHandlers[0] = func(_ context.Context, err error, _ string, _ ...interface{}) {
		// "broken pipe" see: https://github.com/kubernetes/kubernetes/issues/74551
		log.Errorf("Runtime: %s", err.Error())
	}

	Cmd.Flags().StringP("kubeconfig", "c", "", "absolute path to a kubectl config file")
	Cmd.Flags().StringSliceVarP(&contexts, "context", "x", []string{}, "specify a context to override the current context")
	Cmd.Flags().StringSliceVarP(&namespaces, "namespace", "n", []string{}, "Specify a namespace. Specify multiple namespaces by duplicating this argument.")
	Cmd.Flags().StringP("selector", "l", "", "Selector (label query) to filter on; supports '=', '==', and '!=' (e.g. -l key1=value1,key2=value2).")
	Cmd.Flags().StringP("field-selector", "f", "", "Field selector to filter on; supports '=', '==', and '!=' (e.g. -f metadata.name=service-name).")
	Cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output.")
	Cmd.Flags().StringVarP(&domain, "domain", "d", "", "Append a pseudo domain name to generated host names.")
	Cmd.Flags().StringSliceVarP(&mappings, "mapping", "m", []string{}, "Specify a port mapping. Specify multiple mapping by duplicating this argument.")
	Cmd.Flags().BoolVarP(&isAllNs, "all-namespaces", "A", false, "Enable --all-namespaces option like kubectl.")
	Cmd.Flags().StringSliceVarP(&fwdReservations, "reserve", "r", []string{}, "Specify an IP reservation. Specify multiple reservations by duplicating this argument.")
	Cmd.Flags().StringVarP(&fwdConfigurationPath, "fwd-conf", "z", "", "Define an IP reservation configuration")
	Cmd.Flags().IntVarP(&timeout, "timeout", "t", 300, "Specify a timeout seconds for the port forwarding.")
	Cmd.Flags().StringVar(&hostsPath, "hosts-path", defaultHostsPath(), "Hosts file path.")
	Cmd.Flags().BoolVarP(&refreshHostsBackup, "refresh-backup", "b", false, "Create a fresh hosts backup, replacing any existing backup.")
	Cmd.Flags().BoolVarP(&purgeStaleIps, "purge-stale-ips", "p", false, "Remove stale kubefwd host entries (IPs in 127.1.27.1 - 127.255.255.255 range) before starting.")
	Cmd.Flags().DurationVar(&resyncInterval, "resync-interval", 5*time.Minute, "Interval for forced service resync (e.g., 1m, 5m, 30s)")
	Cmd.Flags().DurationVar(&retryInterval, "retry-interval", 10*time.Second, "Retry interval when no pods found for a service (e.g., 5s, 10s, 30s)")
	Cmd.Flags().BoolVar(&tuiMode, "tui", false, "Enable terminal user interface mode for interactive service monitoring")
	Cmd.Flags().BoolVar(&apiMode, "api", false, "Enable REST API server on http://kubefwd.internal/api for automation and monitoring")
	Cmd.Flags().BoolVarP(&autoReconnect, "auto-reconnect", "a", false, "Automatically reconnect when port forwards are lost (exponential backoff: 1s to 5min). Defaults to true in TUI/API mode.")
	Cmd.Flags().StringVar(&themeOverride, "theme", "", "Color theme for TUI: 'light' or 'dark' (auto-detected if not set, env: KUBEFWD_THEME)")
}

var Cmd = &cobra.Command{
	Use:     "services",
	Aliases: []string{"svcs", "svc"},
	Short:   "Forward services",
	Long: `Forward multiple Kubernetes services from one or more namespaces.

Idle Mode:
  When run without specifying namespaces (-n) or --all-namespaces, kubefwd starts
  in idle mode. The REST API is automatically enabled and kubefwd waits for
  namespaces and services to be added via API calls. This is useful for:
  - Running kubefwd as a background daemon
  - AI/MCP integration where all operations are API-driven
  - Dynamic environments where namespaces are not known at startup

  In idle mode, auto-reconnect (-a) is also enabled by default.`,
	Example: "  sudo kubefwd                          # Idle mode with API\n" +
		"  sudo kubefwd --tui                    # Idle mode with TUI\n" +
		"  sudo kubefwd -n the-project           # Forward from namespace\n" +
		"  sudo kubefwd -n the-project --tui     # With TUI\n" +
		"  sudo kubefwd -n the-project -l app=api\n" +
		"  sudo kubefwd -n default -n other-ns   # Multiple namespaces\n" +
		"  sudo kubefwd --all-namespaces         # All namespaces",
	Run: runCmd,
}

// setAllNamespace Form V1Core get all namespace
func setAllNamespace(clientSet kubernetes.Interface, options metav1.ListOptions, namespaces *[]string) {
	_ = "STUB: not implemented"
	return
}

// checkConnection tests if you can connect to the cluster in your config,
// and if you have the necessary permissions to use kubefwd.
func checkConnection(clientSet kubernetes.Interface, namespaces []string) error {
	_ = "STUB: not implemented"
	// Check simple connectivity: can you connect to the api server
	return nil
}

// Check RBAC permissions for each of the requested namespaces

// validateEnvironment checks root privileges and hosts file
func validateEnvironment() bool { _ = "STUB: not implemented"; return false }

// detectAndConfigureIdleMode detects idle mode and configures flags
func detectAndConfigureIdleMode(cmd *cobra.Command) bool { _ = "STUB: not implemented"; return false }

// initializeTUIMode sets up TUI mode if enabled
func initializeTUIMode(cmd *cobra.Command) { _ = "STUB: not implemented"; return }

// initializeAPIMode sets up API mode if enabled
func initializeAPIMode(cmd *cobra.Command) { _ = "STUB: not implemented"; return }

// setupHostsFile initializes and backs up the hosts file
func setupHostsFile() *txeh.Hosts { _ = "STUB: not implemented"; return nil }

// handleStaleIPs purges or reports stale IP entries
func handleStaleIPs(hostFile *txeh.Hosts) { _ = "STUB: not implemented"; return }

// getKubeConfigPath returns the kubeconfig path from flag or default
func getKubeConfigPath(cmd *cobra.Command) string { _ = "STUB: not implemented"; return "" }

// setupListOptions creates list options from command flags
func setupListOptions(cmd *cobra.Command) metav1.ListOptions {
	_ = "STUB: not implemented"
	return *new(metav1.ListOptions)
}

// resolveNamespaces determines namespaces from config if not specified
func resolveNamespaces(rawConfig *clientcmdapi.Config, idleMode bool) {
	_ = "STUB: not implemented"
	return
}

// setupSignalHandler sets up graceful shutdown on signals
func setupSignalHandler(triggerShutdown func()) { _ = "STUB: not implemented"; return }

// setupTUIManager initializes TUI manager with callbacks
func setupTUIManager(
	stopListenCh chan struct{},
	triggerShutdown func(),
	clientSets map[string]*kubernetes.Clientset,
	clientSetsMu *sync.RWMutex,
	getNsManager func() *fwdns.NamespaceManager,
) *fwdtui.Manager {
	_ = "STUB: not implemented"
	return nil
}

// createPodLogsStreamer creates the pod logs streaming function
func createPodLogsStreamer(
	clientSets map[string]*kubernetes.Clientset,
	clientSetsMu *sync.RWMutex,
	getNsManager func() *fwdns.NamespaceManager,
) func(ctx context.Context, namespace, podName, containerName, k8sContext string, tailLines int64) (io.ReadCloser, error) {
	_ = "STUB: not implemented"
	return nil
}

// createErroredServicesReconnector creates the reconnection callback
func createErroredServicesReconnector() func() int { _ = "STUB: not implemented"; return nil }

// setupAPIManager initializes API manager with adapters
func setupAPIManager(stopListenCh chan struct{}, triggerShutdown func()) *fwdapi.Manager {
	_ = "STUB: not implemented"
	return nil
}

// startNamespaceWatchers starts watchers for each context/namespace
func startNamespaceWatchers(
	configGetter *fwdcfg.ConfigGetter,
	cfgFilePath string,
	nsManager *fwdns.NamespaceManager,
	listOptions metav1.ListOptions,
	clientSets map[string]*kubernetes.Clientset,
	clientSetsMu *sync.RWMutex,
) {
	_ = "STUB: not implemented"
	return
}

// runMainLoop runs the main blocking loop
func runMainLoop(tuiManager *fwdtui.Manager, apiManager *fwdapi.Manager, idleMode bool, stopListenCh chan struct{}) {
	_ = "STUB: not implemented"
	return
}

// performShutdown handles graceful shutdown sequence
func performShutdown(nsManager *fwdns.NamespaceManager, tuiManager *fwdtui.Manager, apiManager *fwdapi.Manager, hostFile *txeh.Hosts) {
	_ = "STUB: not implemented"
	return
}

// createNamespaceManager creates and configures the namespace manager
func createNamespaceManager(hostFileWithLock *fwdport.HostFileWithLock, cfgFilePath string, listOptions metav1.ListOptions, stopListenCh chan struct{}) *fwdns.NamespaceManager {
	_ = "STUB: not implemented"
	return nil
}

// wireUpAdapters creates adapters and wires them to managers
func wireUpAdapters(getNsManager func() *fwdns.NamespaceManager, cfgFilePath string, apiManager *fwdapi.Manager, tuiManager *fwdtui.Manager) {
	_ = "STUB: not implemented"
	return
}

// startAPIServer starts the API server in background if enabled
func startAPIServer(apiManager *fwdapi.Manager) { _ = "STUB: not implemented"; return }

// configureTheme sets the terminal color scheme for lipgloss AdaptiveColor.
// Priority: --theme flag > KUBEFWD_THEME env var > auto-detect.
func configureTheme() { _ = "STUB: not implemented"; return }

// default dark theme (no change needed)

func runCmd(cmd *cobra.Command, _ []string) { _ = "STUB: not implemented"; return }
