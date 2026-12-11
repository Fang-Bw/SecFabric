package datakind

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestXDRBaselineAndDatasetDisambiguation(t *testing.T) {
	kinds, err := LoadXDRBaseline()
	require.NoError(t, err)
	require.Len(t, kinds, 5)

	// 内置种类与子类保持原样，不破坏既有 12 个字典与 200+ 内置包。
	builtinAsset, ok := LookupForDataset("asset", "host")
	require.True(t, ok)
	require.True(t, builtinAsset.HasSubtype("host"))
	require.False(t, builtinAsset.HasSubtype("asset_install_pkg_win"))

	builtinBaseline, ok := LookupForDataset("baseline")
	require.True(t, ok)
	require.Empty(t, builtinBaseline.DataTypes)

	// XDR 对齐数据集按子类精准命中 XDR 基线模型。
	xdrAsset, ok := LookupForDataset("asset", "asset_install_pkg_win", "asset_install_pkg_rpm")
	require.True(t, ok)
	require.True(t, xdrAsset.HasSubtype("asset_install_pkg_win"))
	require.Equal(t, "IP", xdrAsset.FieldMap()["agent_ip"].Type)
	require.Equal(t, "STRING", xdrAsset.FieldMap()["pkg_name"].Type)

	xdrDetect, ok := LookupForDataset("detect", "QTAL-312")
	require.True(t, ok)
	require.True(t, xdrDetect.HasSubtype("QTAL-312"))
	require.Equal(t, "STRING", xdrDetect.FieldMap()["out_addr"].Type)

	xdrBaseline, ok := LookupForDataset("baseline", "baseline_check_result")
	require.True(t, ok)
	require.True(t, xdrBaseline.HasSubtype("baseline_check_result"))
	require.Equal(t, "STRING", xdrBaseline.FieldMap()["check_name"].Type)
}

func TestLoadXDRFromDBAndSnapshotFallback(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	seedSQL := []string{
		`CREATE TABLE qt_hsmp_metadata_type (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			deleted_at DATETIME,
			owner_type TEXT,
			type_key TEXT,
			type_value TEXT,
			description TEXT,
			"order" INTEGER,
			enable BOOLEAN
		)`,
		`CREATE TABLE qt_hsmp_metadata_table_field (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			deleted_at DATETIME,
			table_name TEXT,
			field_key TEXT,
			field_name TEXT,
			field_type TEXT,
			column_type TEXT,
			"order" INTEGER,
			enums TEXT,
			dict_uuid TEXT
		)`,
		`CREATE TABLE qt_hsmp_metadata_field (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			deleted_at DATETIME,
			type_key TEXT,
			type_value TEXT,
			field_key TEXT,
			field_name TEXT,
			field_type TEXT,
			column_type TEXT,
			hidden BOOLEAN,
			search_bar BOOLEAN,
			"order" INTEGER,
			enums TEXT
		)`,
		`CREATE TABLE qt_core_data_dictionary (
			dict_uuid TEXT PRIMARY KEY,
			deleted_at DATETIME
		)`,
		`CREATE TABLE qt_core_data_dictionary_value (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			dict_uuid TEXT,
			value_code TEXT,
			value_display_name TEXT,
			"order" INTEGER,
			deleted_at DATETIME
		)`,
		// 验证：category enable=false（如 baseline_check）不应阻断下属 enable=true 的 data_type；支持 QTAL-312 连字符大写。
		`INSERT INTO qt_hsmp_metadata_type (owner_type, type_key, type_value, description, "order", enable) VALUES
			('', 'kind', 'baseline', '基线', 1, 1),
			('baseline', 'category', 'baseline_check', '基线检查', 1, 0),
			('baseline_check', 'data_type', 'baseline_check_result', '基线检查结果', 1, 1),
			('', 'kind', 'detect', '告警', 2, 1),
			('detect', 'category', 'DETECT_HOST', '主机告警', 1, 1),
			('DETECT_HOST', 'data_type', 'QTAL-312', '违规外联', 1, 1),
			('', 'kind', 'workbench', '工作台', 3, 1),
			('workbench', 'category', 'wb_cat', '工作台分类', 1, 1),
			('wb_cat', 'data_type', 'vuln-analysis', '漏洞工作台', 1, 1),
			('', 'kind', 'vul_patch_business_impact', '风险', 4, 1),
			('vul_patch_business_impact', 'category', 'vp_cat', '补丁影响', 1, 1),
			('vp_cat', 'data_type', 'vul_patch_business_impact', '补丁进程', 1, 1)`,
		`INSERT INTO qt_core_data_dictionary (dict_uuid) VALUES ('dict-sev')`,
		`INSERT INTO qt_core_data_dictionary_value (dict_uuid, value_code, value_display_name, "order") VALUES
			('dict-sev', '2', '中危', 1),
			('dict-sev', '3', '高危', 2)`,
		// 验证：入库内部字段（tenant_id/owner_host_id）和含空格脏字段（script _context）被剔除；宽表 IP 类型覆盖子类 STRING。
		`INSERT INTO qt_hsmp_metadata_table_field (table_name, field_key, field_name, field_type, column_type, "order", enums, dict_uuid) VALUES
			('qt_baseline', 'tenant_id', '租户ID', 'STRING', 'common', 1, '{}', ''),
			('qt_baseline', 'owner_host_id', '关联主机ID', 'STRING', 'common', 2, '{}', ''),
			('qt_baseline', 'agent_ip', '主机IP', 'IP', 'common', 3, '{}', ''),
			('qt_baseline', 'check_name', '检查项名称', 'STRING', 'core', 4, '{}', ''),
			('qt_vul_patch_business_impact', 'agent_ip', '主机IP', 'IP', 'common', 1, '{}', ''),
			('qt_ai_wb_record', 'record_id', '记录ID', 'STRING', 'common', 1, '{}', ''),
			('qt_baseline', 'resource_labels', '标签', 'ARRAY_STRING', 'core', 5, '{}', ''),
			('qt_detect', 'agent_ip', '主机IP', 'IP', 'common', 1, '{}', ''),
			('qt_detect', 'severity', '危险等级', 'NUMBER', 'common', 2, '{}', 'dict-sev'),
			('qt_detect', 'out_addr', '外联地址', 'STRING', 'core', 3, '{}', ''),
			('qt_detect', 'last_time', '最近告警时间', 'TIME', 'common', 4, '{}', ''),
			('qt_detect', 'script _context', '脏字段', 'STRING', 'core', 5, '{}', '')`,
		`INSERT INTO qt_hsmp_metadata_field (type_key, type_value, field_key, field_name, field_type, column_type, hidden, search_bar, "order", enums) VALUES
			('data_type', 'baseline_check_result', 'agent_ip', '主机IP', 'STRING', 'common', 0, 1, 1, '{}'),
			('data_type', 'baseline_check_result', 'check_name', '检查项名称', 'STRING', 'core', 0, 1, 2, '{}'),
			('data_type', 'QTAL-*', 'out_addr', '外联地址', 'STRING', 'core', 0, 1, 1, '{}')`,
	}
	for _, stmt := range seedSQL {
		require.NoError(t, db.Exec(stmt).Error)
	}

	snapPath := filepath.Join(t.TempDir(), "xdr_snapshot.json")
	provider, err := NewXDRProviderWithDB(context.Background(), db, XDRConfig{
		Enabled:         true,
		SnapshotPath:    snapPath,
		RefreshInterval: time.Minute,
	}, nil)
	require.NoError(t, err)

	baseline, ok := provider.Lookup("baseline")
	require.True(t, ok)
	require.Equal(t, "state", baseline.TimeSemantics)
	require.Len(t, baseline.Categories, 1)
	require.True(t, baseline.HasSubtype("baseline_check_result"))
	fields := baseline.FieldMap()
	require.NotContains(t, fields, "tenant_id")
	require.NotContains(t, fields, "owner_host_id")
	require.Equal(t, "IP", fields["agent_ip"].Type)
	require.Equal(t, "ARRAY", fields["resource_labels"].Type)
	require.Equal(t, []string{"agent_ip", "check_name", "source_device"}, baseline.Columns("baseline_check_result"))

	detect, ok := provider.Lookup("detect")
	require.True(t, ok)
	require.Empty(t, detect.TimeSemantics)
	require.NotContains(t, detect.FieldMap(), "script _context")
	sev := detect.FieldMap()["severity"]
	require.Equal(t, "NUMBER", sev.Type)
	require.Len(t, sev.Enum, 2)
	require.Equal(t, float64(3), sev.Enum[1].Value)

	// 验证数据库不可用时可从本地快照文件冷启动降级，且工作台与补丁辅助表不会混入主数据种类。
	_, hasWorkbench := provider.Lookup("workbench")
	require.False(t, hasWorkbench)
	_, hasImpact := provider.Lookup("vul_patch_business_impact")
	require.False(t, hasImpact)

	fallback, err := NewXDRProvider(context.Background(), XDRConfig{
		Enabled:      true,
		DSN:          "postgres://127.0.0.1:1/unreachable?connect_timeout=1",
		SnapshotPath: snapPath,
	}, nil)
	require.NoError(t, err)
	require.Len(t, fallback.Kinds(), 2)

	// 验证在线激活 XDRProvider 后，无子类的内置 baseline 包仍命中内置字典，不会触发目录包加载 500。
	SetActiveProvider(provider)
	t.Cleanup(func() { ClearActiveProvider(provider) })

	builtinBaseWhenActive, ok := LookupForDataset("baseline")
	require.True(t, ok)
	require.Empty(t, builtinBaseWhenActive.DataTypes)

	xdrBaseWhenActive, ok := LookupForDataset("baseline", "baseline_check_result")
	require.True(t, ok)
	require.True(t, xdrBaseWhenActive.HasSubtype("baseline_check_result"))
}
