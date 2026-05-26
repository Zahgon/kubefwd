package fwdcfg

import (
	"k8s.io/cli-runtime/pkg/genericclioptions"
	restclient "k8s.io/client-go/rest"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

type ConfigGetter struct {
	ConfigFlag *genericclioptions.ConfigFlags
}

func NewConfigGetter() *ConfigGetter { _ = "STUB: not implemented"; return nil }

// GetClientConfig build the ClientConfig and return rawConfig
// if cfgFilePath is set special, use it. otherwise search the
// KUBECONFIG environment variable and merge it. if KUBECONFIG env
// is blank, use the default kubeconfig in $HOME/.kube/config
func (c *ConfigGetter) GetClientConfig(cfgFilePath string) (*clientcmdapi.Config, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetRestConfig uses the kubectl config file to connect to
// a cluster.
func (c *ConfigGetter) GetRestConfig(cfgFilePath string, context string) (*restclient.Config, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ConfigGetter) GetRESTClient() (*restclient.RESTClient, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetCurrentContext returns the current context name from kubeconfig
func (c *ConfigGetter) GetCurrentContext(cfgFilePath string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
