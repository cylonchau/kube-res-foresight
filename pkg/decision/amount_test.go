package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemoryTextKeepsTheDigitsThatMatter(t *testing.T) {
	assert.Equal(t, "512 MiB", MemoryText(512<<20))
	assert.Equal(t, "1.95 GiB", MemoryText(2093796556))
	assert.Equal(t, "16 GiB", MemoryText(16<<30))
	assert.Equal(t, "0 MiB", MemoryText(0))
}
