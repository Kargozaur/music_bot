package envreader

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_EnvReaderRead(t *testing.T) {
	t.Parallel()

	tc := []struct {
		name     string
		key      string
		value    string
		fallback string
		result   string
	}{
		{
			name:     "tc 1",
			key:      "key",
			value:    "",
			fallback: "value",
			result:   "value",
		},
		{
			name:     "tc 2",
			key:      "value",
			value:    "value",
			fallback: "fallback",
			result:   "value",
		},
	}
	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			os.Setenv(tt.key, tt.value)
			defer os.Unsetenv(tt.key)

			value := Read(tt.key, tt.fallback)

			assert.Equal(t, tt.result, value)
		})
	}
}
