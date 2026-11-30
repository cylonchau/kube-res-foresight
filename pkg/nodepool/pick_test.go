package nodepool

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

func pool(id uint, name, kind string, selector map[string]string) *model.NodePool {
	return &model.NodePool{ID: id, Name: name, Kind: kind, NodeSelector: selector, Enabled: true}
}

// cluster counts the nodes that carry all the labels.
func cluster(nodes ...map[string]string) Nodes {
	return func(labels map[string]string) (int, bool) {
		n := 0
	next:
		for _, have := range nodes {
			for k, v := range labels {
				if have[k] != v {
					continue next
				}
			}
			n++
		}
		return n, len(nodes) > 0
	}
}

var pools = []*model.NodePool{
	pool(1, "compute", model.NodePoolCPU, map[string]string{"pool": "compute"}),
	pool(2, "highmem", model.NodePoolMemory, map[string]string{"pool": "highmem"}),
	pool(3, "highmem-b", model.NodePoolMemory, map[string]string{"pool": "highmem-b"}),
}

func TestAModuleIsGivenAPoolOfItsClass(t *testing.T) {
	got := Pick(pools, Demand{Class: model.ResourceClassCPU}, nil)
	require.NotNil(t, got.Pool)
	assert.Equal(t, "compute", got.Pool.Name)
	assert.Equal(t, CodePicked, got.Code)
	assert.Nil(t, got.Pool.MatchedNodes, "nothing is counted when no node labels are known")

	got = Pick(pools, Demand{Class: model.ResourceClassMemory}, nil)
	require.NotNil(t, got.Pool)
	assert.Equal(t, "highmem", got.Pool.Name, "the first by name when nothing else tells them apart")
	assert.Len(t, got.Alternatives, 1)
}

func TestTheNodesOfTheClusterDecideAmongThePoolsOfTheClass(t *testing.T) {
	nodes := cluster(map[string]string{"pool": "highmem-b", "zone": "a"}, map[string]string{"pool": "highmem-b"}, map[string]string{"pool": "compute"})
	got := Pick(pools, Demand{Class: model.ResourceClassMemory}, nodes)
	require.NotNil(t, got.Pool)
	assert.Equal(t, "highmem-b", got.Pool.Name, "the pool that has no node in the cluster is left out")
	assert.Equal(t, 2, *got.Pool.MatchedNodes)
	assert.Empty(t, got.Alternatives)

	// the node labels of a pool narrow what counts as its node
	labelled := pool(4, "ssd", model.NodePoolMemory, map[string]string{"pool": "highmem-b"})
	labelled.NodeLabels = map[string]string{"zone": "a"}
	got = Pick([]*model.NodePool{labelled}, Demand{Class: model.ResourceClassMemory}, nodes)
	require.NotNil(t, got.Pool)
	assert.Equal(t, 1, *got.Pool.MatchedNodes)
}

func TestWhyNoPoolIsRecommended(t *testing.T) {
	off := pool(5, "off", model.NodePoolCPU, map[string]string{"pool": "off"})
	off.Enabled = false
	cases := []struct {
		name string
		got  Choice
		code string
	}{
		{"no class", Pick(pools, Demand{}, nil), CodeNoClass},
		{"a GPU Pod", Pick(pools, Demand{Class: model.ResourceClassCPU, GPU: 1}, nil), CodeGPU},
		{"only a pool that is off", Pick([]*model.NodePool{off}, Demand{Class: model.ResourceClassCPU}, nil), CodeNoPool},
		{"no pool of the class", Pick(pools[:1], Demand{Class: model.ResourceClassMemory}, nil), CodeNoPool},
		{"no node carries the labels", Pick(pools, Demand{Class: model.ResourceClassCPU}, cluster(map[string]string{"pool": "other"})), CodeNoNode},
	}
	for _, c := range cases {
		assert.Nil(t, c.got.Pool, c.name)
		assert.Equal(t, c.code, c.got.Code, c.name)
		assert.NotEmpty(t, c.got.Reason, c.name)
	}
}
