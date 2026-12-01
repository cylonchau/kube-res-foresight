package migration

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// The console says in Chinese what the database holds in English: every system parameter, scheduled task and built-in role that is seeded
// has its Chinese words in the web console. The test reads the console's sources and is skipped where they are not checked out.
func TestSeededWordsHaveChinese(t *testing.T) {
	read := func(path ...string) string {
		data, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "web", "src"}, path...)...))
		if os.IsNotExist(err) {
			t.Skip("the web console is not checked out")
		}
		require.NoError(t, err)
		return string(data)
	}
	notes := read("views", "system", "config", "config-notes.ts")
	seeded := read("utils", "seeded-text.ts")

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(model.Models...))
	oldDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = oldDB })
	require.NoError(t, EnsureDefaultConfigs())
	require.NoError(t, ensureForecastTasks())

	var configs []model.SysConfig
	require.NoError(t, db.Find(&configs).Error)
	require.NotEmpty(t, configs)
	// the notes of the percentile bands and of the queries are written by a helper: the part of the key that the helper completes is looked for
	band := regexp.MustCompile(`^analysis\.rec_p9[059]_(target|low|high)_percent$`)
	for _, c := range configs {
		// rows the platform writes to remember that an upgrade ran are not parameters and the page does not list them
		if strings.HasPrefix(c.ConfigKey, "upgrade.") || strings.HasPrefix(c.ConfigKey, "migration.") {
			continue
		}
		assert.NotEmpty(t, c.Remark, "%s: English remark", c.ConfigKey)
		switch {
		case band.MatchString(c.ConfigKey):
		case strings.HasPrefix(c.ConfigKey, "query."):
			assert.Contains(t, notes, "\n  "+strings.TrimPrefix(c.ConfigKey, "query.")+": [", "%s: Chinese note", c.ConfigKey)
		default:
			assert.Contains(t, notes, "'"+c.ConfigKey+"': note(", "%s: Chinese note", c.ConfigKey)
		}
	}

	var tasks []model.TaskDefinition
	require.NoError(t, db.Find(&tasks).Error)
	require.NotEmpty(t, tasks)
	for _, task := range tasks {
		assert.Contains(t, seeded, "'"+task.Description+"':", "%s: Chinese description", task.TaskType)
	}
	assert.Contains(t, seeded, "'"+businessRoleRemark+"'")
}
