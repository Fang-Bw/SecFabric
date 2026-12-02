package dispatch

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
)

// Only annotated target values and explicit metadata enter the summary. Other
// input, snapshots, expressions and upstream output are never sent to ITSM.
// The platform currently has no default-language setting, so use Chinese.
func approvalEvent(source model.Change, plan []change.PlanTarget, definitions ...capability.Definition) map[string]any {
	var summary strings.Builder
	def, _ := capability.Resolve(source.Capability, definitions)
	title := def.Title["zh"]
	if title == "" {
		title = def.Title["en"]
	}
	if title == "" {
		title = source.Capability
	}
	fmt.Fprintf(&summary, "变更：#%d\n能力：%s（%s）\n发起人：%s\n原因：%s\n", source.ID, summaryText(title, 200), summaryText(source.Capability, 200), summaryText(source.RequesterName, 200), summaryText(source.Reason, 4096))
	appendTargetSummary(&summary, source.Input, def)
	summary.WriteString("计划摘要（仅目标与执行概况）：\n")
	names := make([]string, 0, len(plan))
	for index, target := range plan {
		if index >= 100 {
			fmt.Fprintf(&summary, "其余设备：%d\n", len(plan)-index)
			break
		}
		name := summaryText(target.DeviceName, 200)
		names = append(names, name)
		fmt.Fprintf(&summary, "- 设备：%s（#%d）；风险：%s；执行步骤：%d；回滚步骤：%d\n", name, target.DeviceID, summaryRisk(target.Risk), len(target.Steps), len(target.RollbackSteps))
	}
	return map[string]any{"kind": "event", "action": source.Capability, "operator": summaryText(source.RequesterName, 200), "object": fmt.Sprint(source.ID), "result": "pending_approval", "detail": summary.String(), "host_name": strings.Join(names, ", ")}
}

func appendTargetSummary(summary *strings.Builder, raw string, def capability.Definition) {
	var input map[string]any
	if json.Unmarshal([]byte(raw), &input) != nil {
		return
	}
	targets, err := capability.MapTargets(def.Input, input, nil)
	if err != nil {
		return
	}
	for index, target := range targets {
		if index >= 100 {
			fmt.Fprintf(summary, "其余目标：%d\n", len(targets)-index)
			break
		}
		fmt.Fprintf(summary, "目标：%s（%s）\n", summaryText(target.Value, 1024), target.Kind)
	}
}

func summaryText(value string, limit int) string {
	runes := []rune(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, value))
	if len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return string(runes)
}

func summaryRisk(risk string) string {
	if risk == "L0" || risk == "L1" || risk == "L2" {
		return risk
	}
	return "unknown"
}
