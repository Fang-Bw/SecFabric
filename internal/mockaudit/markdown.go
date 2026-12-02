package mockaudit

import (
	"bytes"
	"fmt"
	"strings"
)

func (r Report) markdown() []byte {
	var md bytes.Buffer
	md.WriteString("# Mock 覆盖审计\n\n由 `make mock-audit` 实跑生成；`make mock-audit-check` 重跑并检查漂移。分组和包排序沿用 R16a 目录。\n\n")
	md.WriteString("仅连接本次创建的随机环回端口；每项使用全新注册 mock、seed 42、假凭证和真实执行器。离线用例仅提供输入与配置，不使用其响应或成功断言替代 mock 调用。无能力用例时可反向提取单步绑定直接转发的操作用例输入，或使用已注明来源的审计样例。数据集移除黄金用例过滤条件，仅为必填查询目标保留输入；厂商查询采用已有样例时间窗（无时间窗则使用固定窗口），按当前时间生成并过滤的天眼 v4 / 深信服 XDR v2.2 mock 使用当前 UTC 整点前后一小时；演示包窗口固定为 2026-10-08T03:00:00Z 至 05:00:00Z（避免日夜密度漂移）；映射时间固定为 2026-10-08T04:00:00Z，认证使用真实时钟；每项最多 5000 行、10 秒。\n\n")
	md.WriteString("数据集行数为成功映射行数，另列原始行数和映射失败数；只读能力集合按 items 计数，非空标量/对象计 1。空列表等原始限制须结合登记证据判断：已登记且匹配的项目列为预期不适用，其余列为缺口，不等同接口缺失。所有查询均为指定样例的一次抽样，不能代表所有过滤条件和真实设备兼容性。\n\n")
	md.WriteString("写能力仅在私有 mock 上沿用成功离线用例的布尔前置确认，不改变真实设备验证等级。没有 Demo 规格的注册 mock 使用已知合成认证/初始会话。写能力复用离线 runner 的 plan / apply（含 verify）/ rollback；不走数据库审批服务。不可逆或无 verify/rollback 的声明如实记 unavailable，不宣称完整链路通过；rollback ok 表示回滚无错且至少执行了一项 mutation 操作，全部跳过记 not_exercised，不额外推断恢复后的状态。没有保存原始数据、凭证、响应错误正文、随机地址或耗时。\n\n")
	s := r.Summary()
	if r.ExemptionsDigest != "" {
		fmt.Fprintf(&md, "登记文件：[mock-coverage-exemptions.yaml](mock-coverage-exemptions.yaml)，SHA-256：`%s`。登记仅解释当前场景，不改变原始原因、请求与写链路阶段；失配或已通过的登记会阻止生成。\n\n", r.ExemptionsDigest)
	}
	fmt.Fprintf(&md, "共 %d 包，%d 检查，%d 通过，%d 预期不适用，%d 缺口，涉及 %d 包。缺口计数包含启动与 probe，不能直接相加当作修复工作量。\n\n", s.Packages, s.Checks, s.OK, s.NotApplicable, s.Gaps, s.AffectedPackages)
	r.writeSummaries(&md)
	md.WriteString("## 原因分类\n\n| 原因 | 缺口 | 预期不适用 | 含义与建议补法 | 估计（每包/同类根因） |\n| --- | ---: | ---: | --- | --- |\n")
	for _, reason := range reasonOrder {
		info := advice(reason)
		fmt.Fprintf(&md, "| %s | %d | %d | %s | %s |\n", reason, s.Reasons[reason], s.ExemptReasons[reason], info.Text, info.Effort)
	}
	group := ""
	for _, p := range r.Packages {
		if group != p.Group.ID {
			group = p.Group.ID
			fmt.Fprintf(&md, "\n## %s / %s\n\n| 包 | 项目 | ID | 状态 | 行数 / 原始 / 映射错误 | 请求数 / HTTP | 原始原因 | 样例 | 阶段 | 不适用理由与证据 / 缺口建议 |\n| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n", cell(p.Group.Title["zh"]), cell(p.Group.Title["en"]))
		}
		for _, c := range p.Checks {
			writeCheck(&md, p, c)
		}
	}
	return md.Bytes()
}
func writeCheck(md *bytes.Buffer, p PackageResult, c Check) {
	info := advice(c.Reason)
	status := c.Status
	if c.Exemption != nil {
		status = "预期不适用（原 " + c.Exemption.ObservedStatus + "）"
		info = recommendation{Text: cell(c.Exemption.Category + "：" + c.Exemption.Rationale + " 证据：" + strings.Join(c.Exemption.Evidence, "; "))}
	}
	phases := []string{}
	for _, phase := range c.Phases {
		phases = append(phases, phase.Name+":"+phase.Status)
	}
	fmt.Fprintf(md, "| %s | %s | %s | %s | %d / %d / %d | %d / %v | %s %s | %s | %s | %s %s |\n", cell(p.ID), c.Kind, cell(c.ID), status, c.Rows, c.RawRows, c.MappingErrors, c.Requests, c.HTTPStatuses, cell(strings.TrimSpace(c.Reason+" "+c.Note)), c.ErrorCode, cell(c.Sample), strings.Join(phases, "; "), info.Text, info.Effort)
}
func cell(s string) string {
	return strings.NewReplacer("|", "\\|", "\n", " ", "\r", " ").Replace(s)
}

var reasonOrder = []string{"no_mock", "mock_start_failed", "interface_missing", "not_found", "empty_data", "mapping_error", "capability_failed", "query_failed", "probe_failed", "input_missing", "probe_unavailable", "verify_unavailable", "rollback_unavailable", "write_not_exercised", "rollback_not_exercised", "canceled"}

type recommendation struct{ Text, Effort string }

func advice(reason string) recommendation {
	switch reason {
	case "no_mock":
		return recommendation{"无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归", "1–3 人日"}
	case "mock_start_failed":
		return recommendation{"mock 或凭证规格初始化失败；修复注册构造与配置默认值", "0.25–0.5 人日"}
	case "interface_missing":
		return recommendation{"实跑遇到 HTTP 405/501；核对并补齐声明的 HTTP 方法和处理流程", "0.5–1 人日"}
	case "not_found":
		return recommendation{"HTTP 404，不能单凭状态判定未实现；核对既有路由与样例对象/父资源，补合成初始对象或输入配方", "0.25–1 人日"}
	case "empty_data":
		return recommendation{"调用成功但无数据；核对样例过滤/时间/初始状态，补匹配的合成数据或前置状态", "0.25–0.5 人日"}
	case "mapping_error":
		return recommendation{"逐行标准化失败；对照已有映射与事实补 mock 字段、类型和枚举，不修改包映射凑数据", "0.5–1 人日"}
	case "capability_failed":
		return recommendation{"能力调用或写链路失败；按错误码及失败阶段核对认证、样例 ID、返回结构和可逆状态", "0.5–2 人日"}
	case "query_failed":
		return recommendation{"数据集执行失败；核对样例配置、认证、分页及响应结构", "0.5–1 人日"}
	case "probe_failed":
		return recommendation{"probe 调用或断言失败；核对 mock 认证及版本/健康响应", "0.25–0.5 人日"}
	case "input_missing":
		return recommendation{"现有样例/默认值不能满足输入 schema；补与注册 mock 对象一致的审计输入，不算已验证接口", "0.25–0.5 人日"}
	case "probe_unavailable":
		return recommendation{"包未声明可执行的只读 probe；不得用写操作代替，后续依据接口事实单独评估", "0.25 人日评估"}
	case "verify_unavailable":
		return recommendation{"绑定未声明 verify，现有契约无法表达完整校验链；后续依据事实评估，不能仅靠补 mock 解决", "0.25 人日评估"}
	case "rollback_unavailable":
		return recommendation{"绑定不可逆或未声明 rollback，现有契约无法表达完整回滚链；保持限制，不伪造回滚", "0.25 人日评估"}
	case "write_not_exercised":
		return recommendation{"条件分支跳过所有写入；补与样例目标匹配的前置状态并实跑，不能据此声称写接口已覆盖", "0.25–0.5 人日"}
	case "rollback_not_exercised":
		return recommendation{"条件分支跳过所有回滚写入；补可还原的初始对象并验证回滚实际请求", "0.25–0.5 人日"}
	case "canceled":
		return recommendation{"审计被取消，重新完整运行", "重跑"}
	}
	return recommendation{}
}

// summaries retains first-seen catalog order, including vendors present in more
// than one group. It uses the same status accounting as the overall result.
func (r Report) writeSummaries(md *bytes.Buffer) {
	for _, byVendor := range []bool{false, true} {
		title := "分组汇总"
		if byVendor {
			title = "厂商汇总"
		}
		fmt.Fprintf(md, "## %s\n\n| 分组 / 厂商 | 包数 | 检查 | 通过 | 预期不适用 | 缺口 |\n| --- | ---: | ---: | ---: | ---: | ---: |\n", title)
		order := []string{}
		groups := map[string]Report{}
		labels := map[string]string{}
		for _, p := range r.Packages {
			key, label := p.Group.ID, p.Group.Title["zh"]
			if byVendor {
				key += "/" + p.Vendor.ID
				label += " / " + p.Vendor.Title["zh"] + " (`" + p.Vendor.ID + "`)"
			}
			group, exists := groups[key]
			if !exists {
				order = append(order, key)
				labels[key] = label
			}
			group.Packages = append(group.Packages, p)
			groups[key] = group
		}
		for _, key := range order {
			s := groups[key].Summary()
			fmt.Fprintf(md, "| %s | %d | %d | %d | %d | %d |\n", cell(labels[key]), s.Packages, s.Checks, s.OK, s.NotApplicable, s.Gaps)
		}
		md.WriteString("\n")
	}
}
