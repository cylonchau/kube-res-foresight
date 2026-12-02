package forecastsvc

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// The home page lists the modules the operator scaled, from the applied records alone, the module of the same name in two clusters apart.
func TestTheHomePageListsTheModulesThatWereScaledPerClusterAndName(t *testing.T) {
	east := &model.ForecastModule{ID: 1, Name: "h86-web", Cluster: "east", Namespace: "prod", Workload: "web"}
	west := &model.ForecastModule{ID: 2, Name: "h86-web", Cluster: "west", Namespace: "prod", Workload: "web"}
	idle := &model.ForecastModule{ID: 3, Name: "idle", Namespace: "prod", Workload: "idle"}
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	exec := func(id uint, minutes int, action string, from, to int) *model.ScalingExecution {
		return &model.ScalingExecution{ModuleID: id, CreatedAt: at.Add(time.Duration(minutes) * time.Minute), Action: action, Current: from, Desired: to, DecisionSource: "decision"}
	}
	rows, total := scaledOf([]*model.ScalingExecution{
		exec(1, 0, actionScaleUp, 1, 2), exec(1, 10, actionScaleDown, 2, 1), exec(1, 20, actionScaleUp, 1, 2),
		exec(2, 5, actionScaleDown, 3, 2),
		exec(3, 7, "None", 2, 2), // nothing was changed: the module is not listed
	}, []*model.ForecastModule{east, west, idle})
	require.Equal(t, 2, total)
	require.Len(t, rows, 2)
	assert.Equal(t, "east", rows[0].Cluster, "the module changed last comes first")
	assert.Equal(t, 2, rows[0].Ups)
	assert.Equal(t, 1, rows[0].Downs)
	assert.Equal(t, actionScaleUp, rows[0].LastAction)
	assert.Equal(t, [2]int{1, 2}, [2]int{rows[0].LastFrom, rows[0].LastTo})
	assert.Equal(t, "west", rows[1].Cluster, "the same name in another cluster is another row")
	assert.Equal(t, 1, rows[1].Downs)
}
