package kubernetes

import (
	"context"
	"fmt"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
	metricsv1beta1 "k8s.io/metrics/pkg/client/clientset/versioned"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Client wraps Kubernetes client functionality
type Client struct {
	Clientset       *kubernetes.Clientset
	MetricsClient   *metricsv1beta1.Clientset
	Config          *rest.Config
	ClusterName     string
	ClusterVersion  string
}

// NewClient creates a new Kubernetes client
func NewClient(configPath string) (*Client, error) {
	var config *rest.Config
	var err error

	// Try in-cluster config first
	config, err = rest.InClusterConfig()
	if err != nil {
		// Fall back to kubeconfig file
		if configPath == "" {
			if home := homedir.HomeDir(); home != "" {
				configPath = filepath.Join(home, ".kube", "config")
			}
		}

		config, err = clientcmd.BuildConfigFromFlags("", configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to build kubeconfig: %w", err)
		}
	}

	// Create the clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes clientset: %w", err)
	}

	// Create metrics client
	metricsClient, err := metricsv1beta1.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create metrics client: %w", err)
	}

	client := &Client{
		Clientset:     clientset,
		MetricsClient: metricsClient,
		Config:        config,
	}

	// Get cluster information
	if err := client.loadClusterInfo(); err != nil {
		return nil, fmt.Errorf("failed to load cluster info: %w", err)
	}

	return client, nil
}

// loadClusterInfo loads basic cluster information
func (c *Client) loadClusterInfo() error {
	ctx := context.Background()

	// Get server version
	version, err := c.Clientset.Discovery().ServerVersion()
	if err != nil {
		return fmt.Errorf("failed to get server version: %w", err)
	}
	c.ClusterVersion = version.String()

	// Try to get cluster name from kube-system namespace
	ns, err := c.Clientset.CoreV1().Namespaces().Get(ctx, "kube-system", metav1.GetOptions{})
	if err == nil && ns.Labels != nil {
		if clusterName, exists := ns.Labels["cluster-name"]; exists {
			c.ClusterName = clusterName
		}
	}

	// Default cluster name if not found
	if c.ClusterName == "" {
		c.ClusterName = "default"
	}

	return nil
}

// IsHealthy checks if the cluster is healthy and accessible
func (c *Client) IsHealthy(ctx context.Context) error {
	// Try to list nodes to verify connectivity
	_, err := c.Clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{Limit: 1})
	if err != nil {
		return fmt.Errorf("cluster health check failed: %w", err)
	}
	return nil
}

// GetClusterInfo returns basic cluster information
func (c *Client) GetClusterInfo() map[string]interface{} {
	return map[string]interface{}{
		"name":    c.ClusterName,
		"version": c.ClusterVersion,
		"host":    c.Config.Host,
	}
}