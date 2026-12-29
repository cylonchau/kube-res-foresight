package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemoryTextKeepsTheDigitsThatMatter(t *testing.T) {
	assert.Equal(t, "3.26 GiB", MemoryText(3498861554))
	assert.Equal(t, "1 TiB", MemoryText(1<<40))
	assert.Equal(t, "512 KiB", MemoryText(512<<10))
	assert.Equal(t, "512 B", MemoryText(512))
	assert.Equal(t, "512 MiB", MemoryText(512<<20))
	assert.Equal(t, "1.95 GiB", MemoryText(2093796556))
	assert.Equal(t, "16 GiB", MemoryText(16<<30))
	assert.Equal(t, "0 MiB", MemoryText(0))
}
