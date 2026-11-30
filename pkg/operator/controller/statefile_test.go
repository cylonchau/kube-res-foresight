package controller

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// A restart while the platform is away goes on from the state file: the remembered modules and decisions, and what was changed within the time window.
func TestARestartedOperatorGoesOnFromItsStateFile(t *testing.T) {
	clock := now
	p := &fakePlatform{modules: []PlatformModule{apiModule()}, replicas: 7, validUntil: now.Add(time.Hour)}
	p.modules[0].ScaleWindowSeconds, p.modules[0].ScaleWindowMaxUp = 600, 3
	srv := httptest.NewServer(p.handler())
	t.Cleanup(srv.Close)
	c := fake.NewClientBuilder().WithScheme(testScheme(t)).WithObjects(deployment(4, 4)).Build()
	file := filepath.Join(t.TempDir(), "spool", "state.json")
	start := func(k client.Client) *ModuleSync {
		platform := &PlatformDecider{Endpoint: &PlatformEndpoint{URL: srv.URL, Credential: "ak:sk", Client: srv.Client()}}
		policy := degradePolicy()
		cached := &CachingDecider{Inner: platform, Policy: policy, Now: func() time.Time { return clock }}
		applier := &Applier{Client: k, Now: func() time.Time { return clock }, Decider: cached}
		s := &ModuleSync{Applier: applier, Platform: platform, Cache: ModuleCache{Policy: policy, Now: func() time.Time { return clock }}, Decisions: cached, State: &StateFile{Path: file}}
		require.NoError(t, s.Restore())
		return s
	}
	ctx := context.Background()
	start(c).Once(ctx)
	require.EqualValues(t, 7, replicasOf(t, c))
	require.FileExists(t, file)

	// someone sets the workload back and the operator restarts while the platform is away: it still knows the decision, and that the window has no room left
	other := fake.NewClientBuilder().WithScheme(testScheme(t)).WithObjects(deployment(4, 4)).Build()
	p.mu.Lock()
	p.down = true
	p.mu.Unlock()
	clock = now.Add(2 * time.Minute)
	restarted := start(other)
	restarted.Once(ctx)
	assert.EqualValues(t, 4, replicasOf(t, other), "three replicas were added two minutes ago: the window is full")

	clock = now.Add(9 * time.Minute)
	restarted.Once(ctx)
	assert.EqualValues(t, 4, replicasOf(t, other))

	// past the window and the cache's time to live, the restored decision has aged out like any other
	clock = now.Add(11 * time.Minute)
	restarted.Once(ctx)
	assert.EqualValues(t, 4, replicasOf(t, other), "the decision is past its time to live: held")

	// a file that is not readable is reported, and the operator starts empty
	require.NoError(t, os.WriteFile(file, []byte("{"), 0o600))
	broken := &ModuleSync{State: &StateFile{Path: file}}
	assert.Error(t, broken.Restore())
	assert.NoError(t, (&ModuleSync{State: &StateFile{Path: filepath.Join(t.TempDir(), "none.json")}}).Restore())
}
