// Package nodepool recommends the node pool of a module: one of the type its resource class is, whose nodes are in the module's cluster. It has no state: the same pools, the same
// class and the same nodes give the same answer, and the answer says why.
package nodepool

import (
	"fmt"
	"sort"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// Demand is what decides the pool of a module: its resource class (one of model.ResourceClasses, "" when it is not evaluated) and whether its Pod asks for GPUs.
type Demand struct {
	Class string
	GPU   int
}

// Nodes counts the nodes of the cluster of the module that carry all the labels; known is false when the cluster has reported no node labels, so nothing can be counted.
type Nodes func(labels map[string]string) (count int, known bool)

// Fit is one pool that may be recommended.
type Fit struct {
	PoolID       uint              `json:"pool_id"`
	Name         string            `json:"name"`
	Kind         string            `json:"kind"`
	NodeSelector map[string]string `json:"node_selector"`
	// MatchedNodes is how many nodes of the cluster carry the labels of the pool; nil when the cluster has reported no node labels.
	MatchedNodes *int `json:"matched_nodes,omitempty"`
}

// The codes of an answer: a pool is picked, or why none is.
const (
	CodePicked  = "picked"
	CodeNoClass = "no_class"
	CodeNoPool  = "no_pool"
	CodeNoNode  = "no_node"
	CodeUnread  = "unread"
)

// Choice is the answer: the pool recommended (nil when there is none), the code and the sentence that say why, and the other pools of the class.
type Choice struct {
	Pool         *Fit   `json:"pool,omitempty"`
	Code         string `json:"code"`
	Class        string `json:"class,omitempty"`
	Reason       string `json:"reason"`
	Alternatives []Fit  `json:"alternatives,omitempty"`
}

// classWords is how a resource class is said in a reason.
func classWords(class string) string {
	switch class {
	case model.ResourceClassMemory:
		return "memory-intensive"
	case model.ResourceClassGPU:
		return "GPU-intensive"
	case model.ResourceClassBalanced:
		return "balanced"
	}
	return "CPU-intensive"
}

// known says a class is one a module can have.
func known(class string) bool {
	for _, c := range model.ResourceClasses {
		if c == class {
			return true
		}
	}
	return false
}

// Pick chooses the pool of a module. Only pools that are switched on and of the type the module's class is are considered; a pool none of whose nodes is in the cluster is left out
// when the cluster reports its node labels. Of several, the one with the most matching nodes wins, then the first by name.
func Pick(pools []*model.NodePool, d Demand, nodes Nodes) Choice {
	// a Pod that asks for GPUs runs only on nodes that have them, whatever the rest of its use looks like
	if d.GPU > 0 {
		d.Class = model.ResourceClassGPU
	}
	if !known(d.Class) {
		return Choice{Code: CodeNoClass, Reason: "the resource class of the module is not evaluated yet, so no node pool is recommended"}
	}
	var fits []Fit
	ofClass := 0
	for _, p := range pools {
		if !p.Enabled || p.Kind != d.Class {
			continue
		}
		ofClass++
		f := Fit{PoolID: p.ID, Name: p.Name, Kind: p.Kind, NodeSelector: p.NodeSelector}
		if nodes != nil {
			if n, known := nodes(p.MatchLabels()); known {
				if n == 0 {
					continue
				}
				f.MatchedNodes = &n
			}
		}
		fits = append(fits, f)
	}
	words := classWords(d.Class)
	switch {
	case ofClass == 0:
		return Choice{Code: CodeNoPool, Class: d.Class, Reason: fmt.Sprintf("no %s node pool is switched on", words)}
	case len(fits) == 0:
		return Choice{Code: CodeNoNode, Class: d.Class, Reason: fmt.Sprintf("no node of the cluster carries the labels of a %s node pool", words)}
	}
	sort.SliceStable(fits, func(i, j int) bool {
		a, b := 0, 0
		if fits[i].MatchedNodes != nil {
			a = *fits[i].MatchedNodes
		}
		if fits[j].MatchedNodes != nil {
			b = *fits[j].MatchedNodes
		}
		if a != b {
			return a > b
		}
		return fits[i].Name < fits[j].Name
	})
	best := fits[0]
	reason := fmt.Sprintf("the module is %s: the node pool %q is of that type", words, best.Name)
	if best.MatchedNodes != nil {
		reason += fmt.Sprintf(" and %d node(s) of the cluster carry its labels", *best.MatchedNodes)
	}
	return Choice{Pool: &best, Code: CodePicked, Class: d.Class, Reason: reason, Alternatives: fits[1:]}
}
