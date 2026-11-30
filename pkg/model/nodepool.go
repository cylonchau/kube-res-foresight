package model

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func init() {
	RegisterModel(&NodePool{})
	RegisterModel(&ClusterNodeLabel{})
}

// The types of a node pool: what the nodes of the pool are good for. They are the two resource classes a module can have (ResourceClassCPU, ResourceClassMemory).
const (
	// NodePoolCPU is a pool of CPU-intensive nodes.
	NodePoolCPU = "cpu"
	// NodePoolMemory is a pool of memory-intensive nodes.
	NodePoolMemory = "memory"
)

// NodePoolKinds lists the types.
var NodePoolKinds = []string{NodePoolCPU, NodePoolMemory}

// NodePool is a group of Kubernetes nodes a workload can be steered to: its name, its type, the Node Selector put on a Pod that goes there, and the labels its nodes carry. The
// platform recommends a module a pool of the type its resource class is; whether the module is moved to it is decided by its run mode (see ForecastModule.NodePoolEnabled).
// A database made by an earlier release also has columns for the cluster, the size of a node and a priority: nothing reads or writes them.
type NodePool struct {
	ID        uint      `gorm:"primaryKey" json:"id" column_setting:"true"`
	CreatedAt time.Time `json:"created_at" column_setting:"true"`
	UpdatedAt time.Time `json:"updated_at" column_setting:"true"`

	Name string `gorm:"type:varchar(100);not null;index:idx_node_pool_name" json:"name" column_setting:"true"`
	Kind string `gorm:"type:varchar(10);not null" json:"kind" column_setting:"true"`
	// NodeSelector is the labels written on a Pod that goes to the pool (the Node Selector of the Pod spec).
	NodeSelector map[string]string `gorm:"serializer:json;type:text" json:"node_selector" column_setting:"true"`
	// NodeLabels are the labels the nodes of the pool carry, by which the platform finds them among the nodes the operator reports; empty finds them by the Node Selector.
	NodeLabels map[string]string `gorm:"serializer:json;type:text" json:"node_labels" column_setting:"true"`
	Enabled    bool              `gorm:"not null" json:"enabled" column_setting:"true"`
}

func (NodePool) TableName() string { return "node_pool" }

// ClusterNodeLabel is the labels of one node of a cluster as the newest report of its operator saw them: what a node pool is matched against.
type ClusterNodeLabel struct {
	ID         uint              `gorm:"primaryKey" json:"id"`
	Cluster    string            `gorm:"type:varchar(64);not null;default:'';uniqueIndex:idx_cluster_node_label,priority:1" json:"cluster"`
	Node       string            `gorm:"type:varchar(253);not null;uniqueIndex:idx_cluster_node_label,priority:2" json:"node"`
	Labels     map[string]string `gorm:"serializer:json;type:text" json:"labels"`
	ObservedAt time.Time         `gorm:"not null" json:"observed_at"`
}

func (ClusterNodeLabel) TableName() string { return "cluster_node_label" }

// MatchLabels are the labels a node has to carry to count as one of the pool: its node labels and its Node Selector together.
func (p *NodePool) MatchLabels() map[string]string {
	out := make(map[string]string, len(p.NodeLabels)+len(p.NodeSelector))
	for k, v := range p.NodeLabels {
		out[k] = v
	}
	for k, v := range p.NodeSelector {
		out[k] = v
	}
	return out
}

var (
	labelName   = regexp.MustCompile(`^[A-Za-z0-9]([-A-Za-z0-9_.]*[A-Za-z0-9])?$`)
	labelPrefix = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`)
	labelValue  = regexp.MustCompile(`^([A-Za-z0-9]([-A-Za-z0-9_.]*[A-Za-z0-9])?)?$`)
)

// validLabelKey reports whether k is a Kubernetes label key: a name of up to 63 characters, with an optional DNS prefix and a slash before it.
func validLabelKey(k string) bool {
	prefix, name := "", k
	if i := strings.Index(k, "/"); i >= 0 {
		prefix, name = k[:i], k[i+1:]
		if prefix == "" || len(prefix) > 253 || !labelPrefix.MatchString(prefix) {
			return false
		}
	}
	return name != "" && len(name) <= 63 && labelName.MatchString(name)
}

// cleanLabels trims a set of labels and checks every key and value.
func cleanLabels(labels map[string]string) (map[string]string, error) {
	clean := map[string]string{}
	for k, v := range labels {
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !validLabelKey(k) {
			return nil, fmt.Errorf("%q is not a valid label key", k)
		}
		if len(v) > 63 || !labelValue.MatchString(v) {
			return nil, fmt.Errorf("%q is not a valid label value", v)
		}
		clean[k] = v
	}
	return clean, nil
}

// Validate checks the pool.
func (p *NodePool) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return fmt.Errorf("the name of the node pool is required")
	}
	if !oneOf(p.Kind, NodePoolKinds) {
		return fmt.Errorf("the type of the node pool must be %q (CPU-intensive) or %q (memory-intensive)", NodePoolCPU, NodePoolMemory)
	}
	if len(p.NodeSelector) == 0 {
		return fmt.Errorf("the Node Selector of the node pool is required")
	}
	selector, err := cleanLabels(p.NodeSelector)
	if err != nil {
		return err
	}
	labels, err := cleanLabels(p.NodeLabels)
	if err != nil {
		return err
	}
	for k, v := range selector {
		if other, ok := labels[k]; ok && other != v {
			return fmt.Errorf("the label %q is %q in the Node Selector and %q in the node labels: a node cannot carry both", k, v, other)
		}
	}
	p.NodeSelector, p.NodeLabels = selector, labels
	return nil
}
