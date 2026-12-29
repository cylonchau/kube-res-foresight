package assistant

import (
	"strings"
	"testing"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

func TestAdviceLayoutOnlyForDefaultDashboardTask(t *testing.T) {
	for lang, heading := range map[string]string{"zh": "内存（字节）", "en": "Memory (bytes)"} {
		task := model.AssistantTask{Source: model.AITaskFromAdvice, Lang: lang, Prompt: AdvicePrompt(lang)}
		if !strings.Contains(taskQuestion(&task), heading) {
			t.Fatal(lang)
		}
		task.Source = ""
		if strings.Contains(taskQuestion(&task), heading) {
			t.Fatal("unrelated task")
		}
		task.Source = model.AITaskFromAdvice
		task.Prompt = "custom"
		if !strings.HasSuffix(taskQuestion(&task), "custom") {
			t.Fatal("custom prompt changed")
		}
	}
}
