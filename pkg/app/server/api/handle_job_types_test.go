package api

import (
	"fmt"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJobTypesListRegisteredTasksAndTypesAlreadyInTheTable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := apiTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Job{}, &model.TaskDefinition{}))
	require.NoError(t, db.Create(&model.TaskDefinition{TaskType: "custom.unrun", CronExpr: "@every 10m"}).Error)
	require.NoError(t, db.Create(&model.Job{JobType: "llm_rating", IdempotencyKey: "a"}).Error)
	require.NoError(t, db.Create(&model.Job{JobType: "llm_rating", IdempotencyKey: "b"}).Error)
	require.NoError(t, db.Create(&model.Job{JobType: "tagging", IdempotencyKey: "c"}).Error)

	router := gin.New()
	router.GET("/jobs/types", NewJobRouter(rdb.NewJobDAO(db)).Types)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/jobs/types", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var out struct {
		Data []string `json:"data"`
	}
	decode(t, w.Body.Bytes(), &out)
	assert.Contains(t, out.Data, "llm_rating")
	assert.Contains(t, out.Data, "custom.unrun")
	assert.Contains(t, out.Data, "forecast.replica_guard")
	assert.Contains(t, out.Data, "forecast.rule")
	assert.Contains(t, out.Data, "tagging")
	count := 0
	for _, kind := range out.Data {
		if kind == "llm_rating" {
			count++
		}
	}
	assert.Equal(t, 1, count, "each type once")
}

func TestJobBatchResetRequeuesFailedJobsAndSkipsRunningOnes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := apiTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Job{}))
	failed := model.Job{JobType: "x", IdempotencyKey: "f", Status: "failed"}
	running := model.Job{JobType: "x", IdempotencyKey: "r", Status: "running", ClaimedBy: "w1"}
	require.NoError(t, db.Create(&failed).Error)
	require.NoError(t, db.Create(&running).Error)

	router := gin.New()
	router.POST("/jobs/batch-reset", NewJobRouter(rdb.NewJobDAO(db)).BatchReset)
	body := fmt.Sprintf(`{"ids":[%d,%d]}`, failed.ID, running.ID)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/jobs/batch-reset", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var out struct {
		Data struct{ Requested, Reset int64 } `json:"data"`
	}
	decode(t, w.Body.Bytes(), &out)
	assert.EqualValues(t, 2, out.Data.Requested)
	assert.EqualValues(t, 1, out.Data.Reset)

	var gotFailed, gotRunning model.Job
	require.NoError(t, db.First(&gotFailed, failed.ID).Error)
	assert.Equal(t, "pending", gotFailed.Status)
	require.NoError(t, db.First(&gotRunning, running.ID).Error)
	assert.Equal(t, "running", gotRunning.Status)
}

func TestTaskCatalogDoesNotSeedMissingDefinitionsOnRead(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := apiTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.TaskDefinition{}))
	require.NoError(t, db.Create(&model.TaskDefinition{TaskType: "forecast.run", CronExpr: "@every 9m"}).Error)
	r := gin.New()
	require.NoError(t, db.AutoMigrate(&model.SysConfig{}))
	require.NoError(t, db.Create(&model.SysConfig{ConfigKey: "analysis.guard_fast", ConfigValue: "3"}).Error)
	h := TaskRouter{DAO: rdb.NewTaskDefinitionDAO(db), Config: rdb.NewSysConfigDAO(db)}
	r.GET("/tasks", h.List)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/tasks?page=1&page_size=10", nil))
	require.Equal(t, 200, w.Code)
	var out struct {
		Data struct {
			Windows struct {
				Minutes []int `json:"minutes"`
				Mode    int   `json:"mode"`
			} `json:"replica_windows"`
			List, Defaults []struct {
				TaskType string `json:"task_type"`
				Cron     string `json:"cron_expr"`
			}
		}
	}
	decode(t, w.Body.Bytes(), &out)
	require.Equal(t, []int{3, 15, 30}, out.Data.Windows.Minutes)
	require.Zero(t, out.Data.Windows.Mode)
	require.Len(t, out.Data.List, 1)
	assert.Equal(t, "@every 9m", out.Data.List[0].Cron)
	names := map[string]string{}
	for _, d := range out.Data.Defaults {
		names[d.TaskType] = d.Cron
	}
	assert.Equal(t, "@every 1m", names["forecast.replica_guard"])
	assert.Equal(t, "@every 10m", names["forecast.rule"])
	var count int64
	require.NoError(t, db.Model(&model.TaskDefinition{}).Count(&count).Error)
	assert.EqualValues(t, 1, count)
}
