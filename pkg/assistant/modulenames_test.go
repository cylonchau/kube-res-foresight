package assistant

import (
	"context"
	"testing"
	"unicode"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/stretchr/testify/assert"
)

// A setting is named as the console of the asker's language names it.
func TestSettingsAreNamedInTheLanguageOfTheQuestion(t *testing.T) {
	chinese := namedFor(withLanguage(context.Background(), "zh"), settingsOf(&model.ForecastModule{}))
	english := namedFor(withLanguage(context.Background(), "en"), settingsOf(&model.ForecastModule{}))
	assert.Equal(t, len(chinese), len(english))
	for i, s := range english {
		for _, r := range s.Name {
			assert.False(t, unicode.Is(unicode.Han, r), "%s has no English name", s.Key)
		}
		assert.NotEqual(t, chinese[i].Name, s.Name, s.Key)
	}
}
