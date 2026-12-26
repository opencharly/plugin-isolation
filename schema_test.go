package isolation

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestAnIsolationIsOneOfTwoWords(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#IsolationType.key":  {`"userns"`: true, `"microvm"`: true, `"unconfined"`: false},
		"#IsolationType.need": {`{}`: true, `{"seccomp":"unconfined"}`: false, `{"exclusive":true}`: false},
		"#IsolationType.use":  {`{}`: true, `{"default":"userns"}`: false},
	})
}
