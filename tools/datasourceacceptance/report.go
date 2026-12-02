package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"os"
	"path/filepath"
)

type PackageResult struct {
	ID          string                  `json:"id"`
	Version     string                  `json:"version"`
	Digest      string                  `json:"digest"`
	Group       catalog.Group           `json:"group"`
	Vendor      pkgspec.CatalogIdentity `json:"vendor"`
	DisplayName pkgspec.Localized       `json:"displayName"`
	DeviceID    int64                   `json:"deviceId"`
	Mock        string                  `json:"mock"`
	Checks      []Check                 `json:"checks"`
}
type Report struct {
	SchemaVersion    int             `json:"schemaVersion"`
	ExemptionsDigest string          `json:"exemptionsDigest"`
	Packages         []PackageResult `json:"packages"`
	Federation       []Federation    `json:"federation"`
}

func (r Report) failures() int {
	n := 0
	for _, p := range r.Packages {
		for _, c := range p.Checks {
			if c.Status != "ok" && c.Status != "not_applicable" {
				n++
			}
		}
	}
	for _, f := range r.Federation {
		if f.Status != "ok" {
			n++
		}
	}
	return n
}
func (r Report) write(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, "datasource-acceptance.json"), append(b, '\n'), 0644); err != nil {
		return err
	}
	var md bytes.Buffer
	fmt.Fprint(&md, "# 数据源端到端验收\n\n`make datasource-acceptance` 使用全新 serve、随机环回端口、seed 42 注册 mock 和假凭据，经过目录安装 → 建设备 → probe → REST 数据检索 / 能力查询。仅保存计数与错误码；不保存原始数据或凭据。\n\n单数据集按种类、子类型和设备检索；必填查询目标来自已有输入用例，并核对实际结果行、设备范围、种类/子类型与汇总计数。联邦采用最近 24 小时至当前后 1 小时的有界窗口，按种类选择全部设备，按设备汇总，保留每个数据集并拒绝缺失、重复或意外来源。历史夹具在该窗口中可以零命中，逐数据集检查使用各自时间窗并要求非空。截断如实记录，不等于完整取尽。\n")
	fmt.Fprintf(&md, "共 %d 个有数据集或只读能力的包，%d 个种类联邦检索，%d 个未解释失败。豁免登记 SHA-256：`%s`。\n", len(r.Packages), len(r.Federation), r.failures(), r.ExemptionsDigest)
	lastGroup := ""
	for _, p := range r.Packages {
		if lastGroup != p.Group.ID {
			fmt.Fprintf(&md, "\n## %s\n", p.Group.Title["zh"])
			lastGroup = p.Group.ID
		}
		fmt.Fprintf(&md, "\n### %s / %s\n\n`%s@%s`，mock `%s`。\n\n| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |\n| --- | --- | --- | --- | ---: | ---: | --- | --- |\n", p.Vendor.Title["zh"], p.DisplayName["zh"], p.ID, p.Version, p.Mock)
		for _, c := range p.Checks {
			fmt.Fprintf(&md, "| %s | `%s` | %s | %s | %d / %d | %d | %t | %s %s |\n", c.Kind, c.ID, c.Status, c.SourceStatus, c.Rows, c.Fetched, c.MappingErrors, c.Truncated, c.Reason, c.ErrorCode)
		}
		for _, c := range p.Checks {
			if c.OwnershipVerified {
				fmt.Fprintln(&md, "\n- `asset.lookup`：按 IP 查询并核对标准归属字段 / 联系人通过。")
			}
			if c.Exemption != nil {
				fmt.Fprintf(&md, "\n- `%s` 预期不适用：%s\n", c.ID, c.Exemption.Rationale)
			}
		}
	}
	fmt.Fprintln(&md, "\n## 跨设备联邦\n\n| 种类 | 设备数 | 命中 | 截断 | 结果 |\n| --- | ---: | ---: | --- | --- |")
	for _, f := range r.Federation {
		fmt.Fprintf(&md, "| %s | %d | %d | %t | %s %s |\n", f.Kind, len(f.Sources), f.Rows, f.Truncated, f.Status, f.Reason)
	}
	fmt.Fprintln(&md, "\nMock 只证明合成协议与产品链路可用，不等于真实固件验证。写能力与真实设备不在本轮验收范围。")
	return os.WriteFile(filepath.Join(dir, "datasource-acceptance.md"), md.Bytes(), 0644)
}
