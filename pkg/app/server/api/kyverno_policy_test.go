package api

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

// jsonPaths collects the field paths of a JSON answer ("resources.cpu_milli"), from the tags of its type.
func jsonPaths(t reflect.Type, prefix string, out map[string]bool) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		out[prefix+name] = true
		if f.Type.Kind() == reflect.Struct && f.Type.PkgPath() == "" {
			jsonPaths(f.Type, prefix+name+".", out)
		}
	}
}

// The shipped Kyverno policy and the admission API are written apart: what the policy asks must be what the handler reads, and what the
// policy takes from the answer must be what the answer has.
func TestKyvernoPolicyMatchesTheAdmissionAPI(t *testing.T) {
	raw, err := os.ReadFile("../../../../deploy/kyverno/kube-res-foresight-requests.yaml")
	require.NoError(t, err)
	var policy map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &policy), "the policy is valid YAML")
	assert.Equal(t, "ClusterPolicy", policy["kind"])

	var lines []string
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			lines = append(lines, line)
		}
	}
	body := strings.Join(lines, "\n")

	question := regexp.MustCompile(`PLATFORM_URL/api/v1/admission/recommendations\?(\S+)`).FindStringSubmatch(body)
	require.NotNil(t, question, "the policy calls the admission API")
	handler, err := os.ReadFile("handle_runtime.go")
	require.NoError(t, err)
	read := map[string]bool{}
	for _, m := range regexp.MustCompile(`c\.Query\("([a-z_]+)"\)`).FindAllStringSubmatch(string(handler), -1) {
		read[m[1]] = true
	}
	asked := map[string]bool{}
	for _, pair := range strings.Split(question[1], "&") {
		name, _, _ := strings.Cut(pair, "=")
		asked[name] = true
		assert.True(t, read[name], "the handler does not read the parameter %q of the policy", name)
	}
	// what decides which workload and container is answered, and what an admission record is made of
	for _, name := range []string{"namespace", "kind", "workload", "containers", "revision", "request_uid", "operation"} {
		assert.True(t, asked[name], "the policy does not send %q", name)
	}

	fields := map[string]bool{}
	jsonPaths(reflect.TypeOf(AdmissionAnswer{}), "", fields)
	used := regexp.MustCompile(`recommendation\.([a-z_]+(?:\.[a-z_]+)?)`).FindAllStringSubmatch(body, -1)
	require.NotEmpty(t, used)
	taken := map[string]bool{}
	for _, m := range used {
		taken[m[1]] = true
		assert.True(t, fields[m[1]], "the policy takes %q, which the answer does not have", m[1])
	}
	// every figure the platform can answer with has a patch of its own
	for _, name := range []string{"apply", "container", "resources.cpu_milli", "resources.memory_bytes", "resources.gpu", "limits.cpu_milli", "limits.memory_bytes", "node_selector"} {
		assert.True(t, taken[name], "the policy does not use %q", name)
	}
}
