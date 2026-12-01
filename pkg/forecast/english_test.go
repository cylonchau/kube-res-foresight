package forecast

import (
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
)

func hasHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// Every built-in algorithm says what it does, what it costs and what each parameter means in both languages.
func TestBuiltinAlgorithmsInBothLanguages(t *testing.T) {
	defs := Definitions()
	assert.NotEmpty(t, defs)
	for _, d := range defs {
		if d.Custom || d.Base != "" {
			continue
		}
		assert.True(t, hasHan(d.Description), "%s: Chinese description", d.ID)
		assert.True(t, d.DescriptionEn != "" && !hasHan(d.DescriptionEn), "%s: English description", d.ID)
		assert.True(t, hasHan(d.ComplexityZh), "%s: Chinese cost", d.ID)
		assert.True(t, d.MinHistoryZh != "", "%s: Chinese history needed", d.ID)
		assert.Equal(t, d.Method == "", d.MethodEn == "", "%s: the calculation is in both languages or in neither", d.ID)
		assert.False(t, hasHan(d.MethodEn), "%s: English calculation", d.ID)
		for _, p := range d.Params {
			assert.True(t, hasHan(p.Description), "%s.%s: Chinese description", d.ID, p.Name)
			assert.True(t, p.DescriptionEn != "" && !hasHan(p.DescriptionEn), "%s.%s: English description", d.ID, p.Name)
		}
	}
	// no entry names a parameter that is gone
	known := map[string]bool{}
	for _, d := range defs {
		for _, p := range d.Params {
			known[d.ID+"."+p.Name], known[p.Name] = true, true
		}
	}
	for key := range englishParams {
		assert.True(t, known[key], "english text of an unknown parameter %q", key)
	}
}
