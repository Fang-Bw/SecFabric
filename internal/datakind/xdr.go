package datakind

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed xdr_baseline.json
var xdrBaselineBytes []byte

var (
	xdrSubtypeKey = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
	xdrFieldKey   = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9_]*|x-[a-z0-9]+(?:-[a-z0-9]+)*\.[a-z0-9_]+(?:\.[a-z0-9_]+)*)$`)

	xdrBaselineOnce  sync.Once
	xdrBaselineKinds []Kind

	activeMu       sync.RWMutex
	activeProvider *XDRProvider
)

// XDR 平台底层物理宽表映射关系（对应 xdr-common/pkg/metadata/hsmp/constant.go）。
// 优先以物理宽表字段定义（qt_hsmp_metadata_table_field）作为类型与字典真源，
// 避免历史子类型字段（qt_hsmp_metadata_field）上出现同名字段类型不一致（如 agent_ip 在部分子类被标为 STRING）。
var xdrKindTableMap = map[string]string{
	"manage_object": "qt_object",
	"asset":         "qt_asset",
	"vul":           "qt_vul",
	"detect":        "qt_detect",
	"baseline":      "qt_baseline",
}

// XDR 资产/风险/基线属于当前状态快照表（不按查询时间窗裁剪历史事件）；告警/爆破属于时间流事件表。
var xdrStateKinds = map[string]bool{
	"manage_object": true,
	"asset":         true,
	"vul":           true,
	"baseline":      true,
}

// xdrInternalFields 列出仅由 XDR 采集入库链路（Kafka/Flink/Doris）内部生成的平台字段。
// 在 SecFabric 面向 Agent 的联邦实时查询契约中屏蔽这些入库内部列，减少模型上下文噪音。
var xdrInternalFields = map[string]bool{
	"data_domain":        true,
	"tenant_id":          true,
	"com_id":             true,
	"node_id":            true,
	"node_ids":           true,
	"node_name":          true,
	"source_type":        true,
	"source_types":       true,
	"source_versions":    true,
	"source_name":        true,
	"source_version":     true,
	"schema_version":     true,
	"vul_corr_ids":       true,
	"unique_group_id":    true,
	"owner_id":           true,
	"first_process_time": true,
}

// IsXDRInternalField 判断字段是否属于应从联邦查询字典中剔除的入库内部字段或脏键名。
func IsXDRInternalField(key string) bool {
	if key == "" || strings.ContainsAny(key, " \t\r\n") || !xdrFieldKey.MatchString(key) {
		return true
	}
	if xdrInternalFields[key] {
		return true
	}
	return strings.HasPrefix(key, "owner_") && strings.HasSuffix(key, "_id")
}

// XDRConfig 定义直连 XDR PostgreSQL 元数据库的配置。
type XDRConfig struct {
	Enabled         bool
	DSN             string
	SnapshotPath    string
	RefreshInterval time.Duration
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// XDRProvider 负责从 XDR PostgreSQL 定期同步三级标准元数据，并在内存中提供无锁克隆读取。
type XDRProvider struct {
	db      *gorm.DB
	ownsDB  bool
	cfg     XDRConfig
	OnAlert func(string)

	mu    sync.RWMutex
	kinds []Kind
	byKey map[string]Kind
}

// NewXDRProvider 建立到 XDR PostgreSQL 的只读连接池并完成首次加载。
// 若首次连接失败且配置了本地快照文件，则降级加载快照以保障服务可启动；绝不在错误或日志中暴露 DSN。
func NewXDRProvider(ctx context.Context, cfg XDRConfig, onAlert func(string)) (*XDRProvider, error) {
	if strings.TrimSpace(cfg.DSN) == "" {
		return nil, errors.New("xdr metadata DSN is required when enabled")
	}
	db, err := gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{
		Logger:  logger.Default.LogMode(logger.Silent),
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		if kinds, snapErr := readSnapshotFile(cfg.SnapshotPath); snapErr == nil {
			p := &XDRProvider{cfg: cfg, OnAlert: onAlert}
			p.store(kinds)
			p.alert("xdr metadata database unavailable at startup; loaded local snapshot fallback")
			return p, nil
		}
		return nil, errors.New("open xdr metadata database: connection unavailable")
	}
	pool, err := db.DB()
	if err != nil {
		return nil, errors.New("open xdr metadata database: connection pool unavailable")
	}
	maxOpen, maxIdle, lifetime := cfg.MaxOpenConns, cfg.MaxIdleConns, cfg.ConnMaxLifetime
	if maxOpen <= 0 {
		maxOpen = 4
	}
	if maxIdle <= 0 || maxIdle > maxOpen {
		maxIdle = min(2, maxOpen)
	}
	if lifetime <= 0 {
		lifetime = 30 * time.Minute
	}
	pool.SetMaxOpenConns(maxOpen)
	pool.SetMaxIdleConns(maxIdle)
	pool.SetConnMaxLifetime(lifetime)

	p, err := NewXDRProviderWithDB(ctx, db, cfg, onAlert)
	if err != nil {
		_ = pool.Close()
		return nil, err
	}
	p.ownsDB = true
	return p, nil
}

// NewXDRProviderWithDB 使用现成 GORM 实例构造元数据提供器（便于离线 SQLite 集成测试复用完整加载逻辑）。
func NewXDRProviderWithDB(ctx context.Context, db *gorm.DB, cfg XDRConfig, onAlert func(string)) (*XDRProvider, error) {
	if cfg.RefreshInterval <= 0 {
		cfg.RefreshInterval = 5 * time.Minute
	}
	p := &XDRProvider{db: db, cfg: cfg, OnAlert: onAlert}
	if err := p.Refresh(ctx); err != nil {
		if kinds, snapErr := readSnapshotFile(cfg.SnapshotPath); snapErr == nil {
			p.store(kinds)
			p.alert("xdr metadata refresh failed at startup; loaded local snapshot fallback")
			return p, nil
		}
		return nil, err
	}
	return p, nil
}

func (p *XDRProvider) alert(msg string) {
	if p.OnAlert != nil {
		p.OnAlert(msg)
	}
}

// Refresh 重新从 XDR 数据库拉取元数据；若成功且配置了 SnapshotPath，则原子更新本地快照。
func (p *XDRProvider) Refresh(ctx context.Context) error {
	if p.db == nil {
		return errors.New("xdr metadata database is not connected")
	}
	loadCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	kinds, err := LoadXDRFromDB(loadCtx, p.db)
	if err != nil {
		return err
	}
	p.store(kinds)
	if p.cfg.SnapshotPath != "" {
		_ = writeSnapshotFile(p.cfg.SnapshotPath, kinds)
	}
	return nil
}

// Run 按 RefreshInterval 周期后台刷新元数据；单次刷新失败保留上一版内存快照并告警。
func (p *XDRProvider) Run(ctx context.Context) {
	interval := p.cfg.RefreshInterval
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := p.Refresh(ctx); err != nil && ctx.Err() == nil {
				p.alert("xdr metadata periodic refresh failed; keeping last good snapshot")
			}
		}
	}
}

// Close 释放独立持有的数据库连接池。
func (p *XDRProvider) Close() error {
	if !p.ownsDB || p.db == nil {
		return nil
	}
	pool, err := p.db.DB()
	if err != nil {
		return nil
	}
	return pool.Close()
}

func (p *XDRProvider) store(kinds []Kind) {
	cloned := make([]Kind, 0, len(kinds))
	byKey := make(map[string]Kind, len(kinds))
	for _, k := range kinds {
		// 仅暴露 XDR 五张主数据宽表对应的种类（对齐 xdr-common GetTableNameByKind），
		// 避免本地旧快照中的 workbench 或同名“风险”辅助表（vul_patch_business_impact）混入查询字典。
		if xdrKindTableMap[k.Key] == "" {
			continue
		}
		c := cloneKind(k)
		cloned = append(cloned, c)
		byKey[c.Key] = c
	}
	p.mu.Lock()
	p.kinds = cloned
	p.byKey = byKey
	p.mu.Unlock()
}

func (p *XDRProvider) Kinds() []Kind {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]Kind, len(p.kinds))
	for i, k := range p.kinds {
		out[i] = cloneKind(k)
	}
	return out
}

func (p *XDRProvider) Lookup(key string) (Kind, bool) {
	p.mu.RLock()
	k, ok := p.byKey[key]
	p.mu.RUnlock()
	if !ok {
		return Kind{}, false
	}
	return cloneKind(k), true
}

// SetActiveProvider 注册进程级活跃的 XDR 元数据提供器，供包解析与数据集编译统一感知。
func SetActiveProvider(p *XDRProvider) {
	activeMu.Lock()
	activeProvider = p
	activeMu.Unlock()
}

// ClearActiveProvider 在应用关闭时仅清理自身注册的提供器，防止并行测试间互相干扰。
func ClearActiveProvider(p *XDRProvider) {
	activeMu.Lock()
	if activeProvider == p {
		activeProvider = nil
	}
	activeMu.Unlock()
}

// ActiveProvider 返回当前注册的 XDR 元数据提供器（未开启时为 nil）。
func ActiveProvider() *XDRProvider {
	activeMu.RLock()
	p := activeProvider
	activeMu.RUnlock()
	return p
}

// LoadXDRBaseline 加载内嵌的离线 XDR 标准元数据基线（零敏感信息，供离线单测、pkg validate/test 与 catalog 生成使用）。
func LoadXDRBaseline() ([]Kind, error) {
	var kinds []Kind
	if err := json.Unmarshal(xdrBaselineBytes, &kinds); err != nil {
		return nil, fmt.Errorf("decode embedded xdr baseline: %w", err)
	}
	for i := range kinds {
		for j := range kinds[i].Fields {
			kinds[i].Fields[j].Operators = Operators(kinds[i].Fields[j].Type)
		}
		if err := ValidateXDRKind(kinds[i]); err != nil {
			return nil, err
		}
	}
	return kinds, nil
}

// LookupXDRBaseline 从离线 XDR 基线查找指定数据集大类。
func LookupXDRBaseline(key string) (Kind, bool) {
	xdrBaselineOnce.Do(func() {
		kinds, err := LoadXDRBaseline()
		if err != nil {
			panic(err)
		}
		xdrBaselineKinds = kinds
	})
	for _, k := range xdrBaselineKinds {
		if k.Key == key {
			return cloneKind(k), true
		}
	}
	return Kind{}, false
}

// LookupForDataset 按“在线活跃 XDR 提供器 -> 内置字典 -> 离线 XDR 基线”解析数据集所属 Kind。
// 之所以同时传入 dataTypes，是因为 asset 与 baseline 在内置字典与 XDR 字典中同名但子类完全不重叠
// （例如内置 asset 子类为 host/software，XDR asset 子类为 asset_install_pkg_win/asset_hardware_cpu 等），
// 这样离线执行 make catalog / go test ./... 时，既有 200+ 内置包与新增 XDR 对齐包可零冲突共存。
func LookupForDataset(key string, dataTypes ...string) (Kind, bool) {
	_, hasBuiltin := Lookup(key)
	if p := ActiveProvider(); p != nil {
		// 当 key 同时存在于内置字典与 XDR 字典（如 asset、baseline）时，
		// 仅在显式声明了匹配 XDR 子类的 dataTypes 时才优先命中在线 XDR 字典；
		// 未声明子类的内置包（如内置 baseline 无子类）回退命中内置字典，确保 200+ 内置目录包在 XDR 模式下可正常加载与安装。
		if k, ok := p.Lookup(key); ok && (!hasBuiltin || len(dataTypes) > 0) && matchesSubtypes(k, dataTypes) {
			return k, true
		}
	}
	if builtin, ok := Lookup(key); ok {
		if len(dataTypes) == 0 || matchesSubtypes(builtin, dataTypes) {
			return builtin, true
		}
	}
	if xdr, ok := LookupXDRBaseline(key); ok && (!hasBuiltin || len(dataTypes) > 0) && matchesSubtypes(xdr, dataTypes) {
		return xdr, true
	}
	return Lookup(key)
}

func matchesSubtypes(k Kind, dataTypes []string) bool {
	if len(dataTypes) == 0 {
		return true
	}
	for _, sub := range dataTypes {
		if !k.HasSubtype(sub) {
			return false
		}
	}
	return true
}

func cloneKind(k Kind) Kind {
	k.Categories = slices.Clone(k.Categories)
	k.DataTypes = slices.Clone(k.DataTypes)
	for i := range k.DataTypes {
		k.DataTypes[i].DefaultColumns = slices.Clone(k.DataTypes[i].DefaultColumns)
	}
	k.Fields = slices.Clone(k.Fields)
	for i := range k.Fields {
		k.Fields[i].Enum = slices.Clone(k.Fields[i].Enum)
		k.Fields[i].DataTypes = slices.Clone(k.Fields[i].DataTypes)
		k.Fields[i].Operators = slices.Clone(k.Fields[i].Operators)
	}
	k.DefaultColumns = slices.Clone(k.DefaultColumns)
	return k
}

// ValidateXDRKind 校验 XDR 元数据转换结果（放宽子类键支持大写与连字符如 QTAL-312，字段键支持驼峰如 deviceId）。
func ValidateXDRKind(k Kind) error {
	if !xdrFieldKey.MatchString(k.Key) || !titles(k.Title) {
		return fmt.Errorf("invalid xdr kind key or title: %s", k.Key)
	}
	seenSub := map[string]bool{}
	for _, s := range k.DataTypes {
		if !xdrSubtypeKey.MatchString(s.Key) || !titles(s.Title) || seenSub[s.Key] {
			return fmt.Errorf("invalid or duplicate xdr subtype %s on %s", s.Key, k.Key)
		}
		seenSub[s.Key] = true
	}
	seenField := map[string]bool{}
	for _, f := range k.Fields {
		if _, ok := operators[f.Type]; !ok || !xdrFieldKey.MatchString(f.Key) || !titles(f.Title) {
			return fmt.Errorf("invalid xdr field %s on %s", f.Key, k.Key)
		}
		if seenField[f.Key] {
			return fmt.Errorf("duplicate xdr field %s on %s", f.Key, k.Key)
		}
		seenField[f.Key] = true
		for _, sub := range f.DataTypes {
			if !seenSub[sub] {
				return fmt.Errorf("unknown subtype %s on field %s", sub, f.Key)
			}
		}
	}
	return nil
}

type xdrMetaTypeRow struct {
	ID          int64  `gorm:"column:id"`
	OwnerType   string `gorm:"column:owner_type"`
	TypeKey     string `gorm:"column:type_key"`
	TypeValue   string `gorm:"column:type_value"`
	Description string `gorm:"column:description"`
	Order       int64  `gorm:"column:order"`
	Enable      bool   `gorm:"column:enable"`
}

func (xdrMetaTypeRow) TableName() string { return "qt_hsmp_metadata_type" }

type xdrTableFieldRow struct {
	ID         int64  `gorm:"column:id"`
	Table      string `gorm:"column:table_name"`
	FieldKey   string `gorm:"column:field_key"`
	FieldName  string `gorm:"column:field_name"`
	FieldType  string `gorm:"column:field_type"`
	ColumnType string `gorm:"column:column_type"`
	Order      int64  `gorm:"column:order"`
	Enums      string `gorm:"column:enums"`
	DictUUID   string `gorm:"column:dict_uuid"`
}

func (xdrTableFieldRow) TableName() string { return "qt_hsmp_metadata_table_field" }

type xdrFieldRow struct {
	ID         int64  `gorm:"column:id"`
	TypeKey    string `gorm:"column:type_key"`
	TypeValue  string `gorm:"column:type_value"`
	FieldKey   string `gorm:"column:field_key"`
	FieldName  string `gorm:"column:field_name"`
	FieldType  string `gorm:"column:field_type"`
	ColumnType string `gorm:"column:column_type"`
	Hidden     bool   `gorm:"column:hidden"`
	SearchBar  bool   `gorm:"column:search_bar"`
	Order      int64  `gorm:"column:order"`
	Enums      string `gorm:"column:enums"`
}

func (xdrFieldRow) TableName() string { return "qt_hsmp_metadata_field" }

type xdrDictRow struct {
	DictUUID string `gorm:"column:dict_uuid"`
}

func (xdrDictRow) TableName() string { return "qt_core_data_dictionary" }

type xdrDictValRow struct {
	DictUUID         string `gorm:"column:dict_uuid"`
	ValueCode        string `gorm:"column:value_code"`
	ValueDisplayName string `gorm:"column:value_display_name"`
	Order            int64  `gorm:"column:order"`
}

func (xdrDictValRow) TableName() string { return "qt_core_data_dictionary_value" }

// LoadXDRFromDB 直接从 XDR PostgreSQL 的 5 张元数据表读取并组装 SecFabric 标准数据种类模型。
func LoadXDRFromDB(ctx context.Context, db *gorm.DB) ([]Kind, error) {
	tx := db.WithContext(ctx)
	var typeRows []xdrMetaTypeRow
	if err := tx.Where("deleted_at IS NULL").Order(`"order" ASC, id ASC`).Find(&typeRows).Error; err != nil {
		return nil, errors.New("query qt_hsmp_metadata_type failed")
	}
	dicts, err := loadXDRDictionaries(tx)
	if err != nil {
		return nil, err
	}
	tableFields, err := loadXDRTableFields(tx)
	if err != nil {
		return nil, err
	}
	var fieldRows []xdrFieldRow
	if err := tx.Where("deleted_at IS NULL").Order(`"order" ASC, id ASC`).Find(&fieldRows).Error; err != nil {
		return nil, errors.New("query qt_hsmp_metadata_field failed")
	}
	kinds := assembleXDRKinds(typeRows, tableFields, fieldRows, dicts)
	if len(kinds) == 0 {
		return nil, errors.New("xdr metadata database returned zero enabled kinds")
	}
	return kinds, nil
}

func loadXDRDictionaries(tx *gorm.DB) (map[string][]xdrDictValRow, error) {
	out := map[string][]xdrDictValRow{}
	if !tx.Migrator().HasTable(&xdrDictRow{}) || !tx.Migrator().HasTable(&xdrDictValRow{}) {
		return out, nil
	}
	var validDicts []xdrDictRow
	if err := tx.Where("deleted_at IS NULL").Find(&validDicts).Error; err != nil {
		return nil, errors.New("query qt_core_data_dictionary failed")
	}
	allowed := make(map[string]bool, len(validDicts))
	for _, d := range validDicts {
		allowed[d.DictUUID] = true
	}
	var vals []xdrDictValRow
	if err := tx.Where("deleted_at IS NULL").Order(`"order" ASC`).Find(&vals).Error; err != nil {
		return nil, errors.New("query qt_core_data_dictionary_value failed")
	}
	for _, v := range vals {
		if allowed[v.DictUUID] {
			out[v.DictUUID] = append(out[v.DictUUID], v)
		}
	}
	return out, nil
}

func loadXDRTableFields(tx *gorm.DB) (map[string][]xdrTableFieldRow, error) {
	cols := []string{"id", "table_name", "field_key", "field_name", "field_type", "column_type", `"order"`, "enums"}
	if tx.Migrator().HasColumn(&xdrTableFieldRow{}, "dict_uuid") {
		cols = append(cols, "dict_uuid")
	}
	var rows []xdrTableFieldRow
	if err := tx.Select(cols).Where("deleted_at IS NULL").Order(`"order" ASC, id ASC`).Find(&rows).Error; err != nil {
		return nil, errors.New("query qt_hsmp_metadata_table_field failed")
	}
	out := map[string][]xdrTableFieldRow{}
	for _, r := range rows {
		out[r.Table] = append(out[r.Table], r)
	}
	return out, nil
}

func assembleXDRKinds(
	typeRows []xdrMetaTypeRow,
	tableFields map[string][]xdrTableFieldRow,
	fieldRows []xdrFieldRow,
	dicts map[string][]xdrDictValRow,
) []Kind {
	// 注意：部分 category（例如 baseline_check）在 XDR 库中 enable=false，但其下属 data_type（baseline_check_result）enable=true。
	// 因此遵循 xdr-common/pkg/metadata/hsmp/datatype.go 逻辑：仅对 kind 与 data_type 检查 enable=true，category 不过滤 enable。
	var kindRows, catRows, subRows []xdrMetaTypeRow
	for _, r := range typeRows {
		switch r.TypeKey {
		case "kind":
			// 仅保留对应 XDR 五张主检索宽表的标准种类（对齐 xdr-common GetTableNameByKind），
			// 剔除 workbench（AI 工作台记录）及描述同为“风险”的辅助表 vul_patch_business_impact。
			if r.Enable && xdrFieldKey.MatchString(r.TypeValue) && xdrKindTableMap[r.TypeValue] != "" {
				kindRows = append(kindRows, r)
			}
		case "category":
			if xdrSubtypeKey.MatchString(r.TypeValue) {
				catRows = append(catRows, r)
			}
		case "data_type":
			if r.Enable && xdrSubtypeKey.MatchString(r.TypeValue) {
				subRows = append(subRows, r)
			}
		}
	}

	out := make([]Kind, 0, len(kindRows))
	for _, kr := range kindRows {
		kind := buildSingleXDRKind(kr, catRows, subRows, tableFields, fieldRows, dicts)
		if len(kind.Fields) == 0 {
			continue
		}
		out = append(out, kind)
	}
	return out
}

func buildSingleXDRKind(
	kr xdrMetaTypeRow,
	catRows, subRows []xdrMetaTypeRow,
	tableFields map[string][]xdrTableFieldRow,
	fieldRows []xdrFieldRow,
	dicts map[string][]xdrDictValRow,
) Kind {
	kind := Kind{
		Key:        kr.TypeValue,
		Title:      bilingual(kr.Description, kr.TypeValue),
		Categories: []Category{},
		DataTypes:  []Subtype{},
		Fields:     []Field{},
	}
	if xdrStateKinds[kind.Key] {
		kind.TimeSemantics = "state"
	}

	catSet := map[string]bool{}
	for _, cr := range catRows {
		if cr.OwnerType == kind.Key {
			catSet[cr.TypeValue] = true
			kind.Categories = append(kind.Categories, Category{
				Key:   cr.TypeValue,
				Title: bilingual(cr.Description, cr.TypeValue),
			})
		}
	}

	subIndex := map[string]int{}
	catToSubs := map[string][]string{}
	for _, sr := range subRows {
		belongsToCat := catSet[sr.OwnerType]
		if !belongsToCat && sr.OwnerType != kind.Key {
			continue
		}
		if _, dup := subIndex[sr.TypeValue]; dup {
			continue
		}
		catKey := ""
		if belongsToCat {
			catKey = sr.OwnerType
			catToSubs[catKey] = append(catToSubs[catKey], sr.TypeValue)
		}
		subIndex[sr.TypeValue] = len(kind.DataTypes)
		kind.DataTypes = append(kind.DataTypes, Subtype{
			Key:      sr.TypeValue,
			Category: catKey,
			Title:    bilingual(sr.Description, sr.TypeValue),
		})
	}

	fieldMap := map[string]*Field{}
	var fieldOrder []string
	addOrMergeField := func(f Field, attachSubtypes []string) {
		if IsXDRInternalField(f.Key) {
			return
		}
		existing, exists := fieldMap[f.Key]
		if !exists {
			copied := f
			copied.Operators = Operators(copied.Type)
			if len(attachSubtypes) > 0 && len(attachSubtypes) < len(kind.DataTypes) {
				copied.DataTypes = slices.Clone(attachSubtypes)
			}
			fieldMap[f.Key] = &copied
			fieldOrder = append(fieldOrder, f.Key)
			return
		}
		if f.Facet {
			existing.Facet = true
		}
		if f.DefaultColumn {
			existing.DefaultColumn = true
		}
		if len(existing.Enum) == 0 && len(f.Enum) > 0 {
			existing.Enum = slices.Clone(f.Enum)
		}
		// 若某字段最初仅挂在部分子类下，后续被全表或更多子类引用，则扩展其可见子类范围。
		if len(existing.DataTypes) > 0 {
			if len(attachSubtypes) == 0 || len(attachSubtypes) >= len(kind.DataTypes) {
				existing.DataTypes = nil
			} else {
				for _, sub := range attachSubtypes {
					if !slices.Contains(existing.DataTypes, sub) {
						existing.DataTypes = append(existing.DataTypes, sub)
					}
				}
				if len(existing.DataTypes) >= len(kind.DataTypes) {
					existing.DataTypes = nil
				}
			}
		}
	}

	// 1. 先加载物理宽表级标准字段（真源类型与字典）。
	baseTable := xdrKindTableMap[kind.Key]
	if baseTable == "" {
		baseTable = "qt_" + kind.Key
	}
	for _, tf := range tableFields[baseTable] {
		if IsXDRInternalField(tf.FieldKey) {
			continue
		}
		ft := normalizeXDRFieldType(tf.FieldType, tf.ColumnType)
		enums := resolveXDREnums(ft, tf.DictUUID, tf.Enums, dicts)
		addOrMergeField(Field{
			Key:   tf.FieldKey,
			Title: bilingual(tf.FieldName, tf.FieldKey),
			Type:  ft,
			Tier:  normalizeXDRTier(tf.ColumnType),
			Enum:  enums,
			Facet: ft != "JSON" && ft != "TIME",
		}, nil)
	}

	// 2. 叠加 qt_hsmp_metadata_field（补充子类专属字段、search_bar 分面以及 hidden=false 默认列顺序）。
	subDefaultCols := map[string][]string{}
	var kindDefaultCols []string
	for _, fr := range fieldRows {
		if IsXDRInternalField(fr.FieldKey) {
			continue
		}
		matchedSubs, matchesKind := matchXDRFieldScope(fr.TypeKey, fr.TypeValue, kind.Key, catToSubs, kind.DataTypes)
		if !matchesKind && len(matchedSubs) == 0 {
			continue
		}
		ft := normalizeXDRFieldType(fr.FieldType, fr.ColumnType)
		// 若物理宽表已定义该字段，则保持宽表级规范类型，防止历史子类元数据把 IP 降级为 STRING。
		if canonical, ok := fieldMap[fr.FieldKey]; ok {
			ft = canonical.Type
		}
		enums := resolveXDREnums(ft, "", fr.Enums, dicts)
		var attach []string
		if !matchesKind {
			attach = matchedSubs
		}
		addOrMergeField(Field{
			Key:           fr.FieldKey,
			Title:         bilingual(fr.FieldName, fr.FieldKey),
			Type:          ft,
			Tier:          normalizeXDRTier(fr.ColumnType),
			Enum:          enums,
			Facet:         fr.SearchBar && ft != "JSON",
			DefaultColumn: !fr.Hidden && ft != "JSON",
		}, attach)

		if !fr.Hidden && ft != "JSON" {
			if matchesKind {
				if !slices.Contains(kindDefaultCols, fr.FieldKey) {
					kindDefaultCols = append(kindDefaultCols, fr.FieldKey)
				}
			}
			for _, sub := range matchedSubs {
				if !slices.Contains(subDefaultCols[sub], fr.FieldKey) {
					subDefaultCols[sub] = append(subDefaultCols[sub], fr.FieldKey)
				}
			}
		}
	}

	// 3. 注入 SecFabric 联邦查询所需的溯源与公共字段（若宽表中尚未包含）。
	for _, common := range xdrSyntheticCommonFields() {
		addOrMergeField(common, nil)
	}

	for _, key := range fieldOrder {
		kind.Fields = append(kind.Fields, *fieldMap[key])
	}

	// 4. 组装子类与大类的有序默认列。
	for i := range kind.DataTypes {
		subKey := kind.DataTypes[i].Key
		cols := filterValidColumns(subDefaultCols[subKey], fieldMap)
		if len(cols) > 0 {
			if !slices.Contains(cols, "source_device") {
				cols = append(cols, "source_device")
			}
			kind.DataTypes[i].DefaultColumns = cols
		}
	}
	kind.DefaultColumns = filterValidColumns(kindDefaultCols, fieldMap)
	if len(kind.DefaultColumns) == 0 {
		kind.DefaultColumns = fallbackKindColumns(kind.Key, fieldMap)
	}
	return kind
}

func matchXDRFieldScope(
	typeKey, pattern, kindKey string,
	catToSubs map[string][]string,
	subtypes []Subtype,
) (matchedSubs []string, matchesKind bool) {
	switch typeKey {
	case "kind":
		if wildcardMatch(pattern, kindKey) {
			return nil, true
		}
	case "category":
		for cat, subs := range catToSubs {
			if wildcardMatch(pattern, cat) {
				matchedSubs = append(matchedSubs, subs...)
			}
		}
	case "data_type":
		for _, sub := range subtypes {
			if wildcardMatch(pattern, sub.Key) {
				matchedSubs = append(matchedSubs, sub.Key)
			}
		}
	}
	return matchedSubs, false
}

func wildcardMatch(pattern, value string) bool {
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(value, strings.TrimSuffix(pattern, "*"))
	}
	return pattern == value
}

func normalizeXDRFieldType(fieldType, columnType string) string {
	ft := strings.ToUpper(strings.TrimSpace(fieldType))
	ct := strings.ToUpper(strings.TrimSpace(columnType))
	if strings.HasPrefix(ft, "ARRAY") || strings.HasPrefix(ct, "ARRAY") {
		return "ARRAY"
	}
	switch ft {
	case "STRING", "VARCHAR", "TEXT":
		return "STRING"
	case "NUMBER", "INT", "INTEGER", "LONG", "BIGINT", "FLOAT", "DOUBLE":
		return "NUMBER"
	case "IP":
		return "IP"
	case "TIME", "DATETIME", "TIMESTAMP", "DATE":
		return "TIME"
	case "BOOL", "BOOLEAN":
		return "BOOL"
	case "JSON", "JSONB", "OBJECT", "MAP":
		return "JSON"
	default:
		return "STRING"
	}
}

func normalizeXDRTier(columnType string) string {
	ct := strings.ToLower(strings.TrimSpace(columnType))
	switch {
	case strings.Contains(ct, "common"):
		return "common"
	case strings.Contains(ct, "core"):
		return "core"
	default:
		return "other"
	}
}

// resolveXDREnums 将 XDR 数据字典或 JSON 枚举解析为与字段类型一致的 EnumValue。
// 仅对标量类型（STRING/NUMBER/INT/BOOL）生成枚举；ARRAY/IP/TIME/JSON 字段在 SecFabric 中不能挂载标量枚举值。
func resolveXDREnums(fieldType, dictUUID, rawJSON string, dicts map[string][]xdrDictValRow) []EnumValue {
	if fieldType != "STRING" && fieldType != "NUMBER" && fieldType != "INT" && fieldType != "BOOL" {
		return nil
	}
	var out []EnumValue
	seen := map[string]bool{}
	appendEnum := func(code, label string) {
		val, ok := coerceXDREnumValue(fieldType, code)
		if !ok || !ValidValue(fieldType, val) {
			return
		}
		encoded, _ := json.Marshal(val)
		key := string(encoded)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, EnumValue{
			Value: val,
			Title: bilingual(label, code),
		})
	}

	if dictUUID != "" {
		for _, item := range dicts[dictUUID] {
			appendEnum(item.ValueCode, item.ValueDisplayName)
		}
	}
	if len(out) > 0 {
		return out
	}
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" || trimmed == "{}" || trimmed == "null" {
		return nil
	}
	var kv map[string]any
	if err := json.Unmarshal([]byte(trimmed), &kv); err != nil || len(kv) == 0 {
		return nil
	}
	keys := make([]string, 0, len(kv))
	for k := range kv {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		appendEnum(k, fmt.Sprint(kv[k]))
	}
	return out
}

func coerceXDREnumValue(fieldType, code string) (any, bool) {
	switch fieldType {
	case "STRING":
		return code, code != ""
	case "NUMBER", "INT":
		n, err := strconv.ParseFloat(strings.TrimSpace(code), 64)
		return n, err == nil
	case "BOOL":
		b, err := strconv.ParseBool(strings.TrimSpace(code))
		return b, err == nil
	default:
		return nil, false
	}
}

func bilingual(zh, fallback string) Localized {
	zh = strings.TrimSpace(zh)
	fallback = strings.TrimSpace(fallback)
	if zh == "" {
		zh = fallback
	}
	if fallback == "" {
		fallback = zh
	}
	return Localized{"zh": zh, "en": fallback}
}

func xdrSyntheticCommonFields() []Field {
	return []Field{
		{Key: "kind", Title: Localized{"zh": "数据集类型", "en": "Kind"}, Type: "STRING", Tier: "common", Facet: true},
		{Key: "data_type", Title: Localized{"zh": "数据类型", "en": "Data type"}, Type: "STRING", Tier: "common", Facet: true},
		{Key: "process_time", Title: Localized{"zh": "数据处理时间", "en": "Process time"}, Type: "TIME", Tier: "common"},
		{Key: "source_id", Title: Localized{"zh": "原始数据ID", "en": "Source record ID"}, Type: "STRING", Tier: "common", Facet: true},
		{Key: "source_device_id", Title: Localized{"zh": "来源设备ID", "en": "Source device ID"}, Type: "NUMBER", Tier: "common", Facet: true},
		{Key: "source_device", Title: Localized{"zh": "来源设备", "en": "Source device"}, Type: "STRING", Tier: "common", Facet: true, DefaultColumn: true},
		{Key: "source_vendor", Title: Localized{"zh": "来源厂商", "en": "Source vendor"}, Type: "STRING", Tier: "common", Facet: true},
		{Key: "source_product", Title: Localized{"zh": "来源产品", "en": "Source product"}, Type: "STRING", Tier: "common", Facet: true},
		{Key: "raw", Title: Localized{"zh": "原始记录", "en": "Raw record"}, Type: "JSON", Tier: "common"},
	}
}

func filterValidColumns(cols []string, fields map[string]*Field) []string {
	var out []string
	for _, c := range cols {
		if f, ok := fields[c]; ok && f.Type != "JSON" && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

func fallbackKindColumns(kindKey string, fields map[string]*Field) []string {
	candidates := map[string][]string{
		"manage_object": {"agent_ip", "host_name", "os_type", "platform", "host_connection_status", "group_name", "process_time", "source_device"},
		"asset":         {"agent_ip", "host_name", "data_type", "pkg_name", "version", "brand", "process_time", "source_device"},
		"vul":           {"vul_id", "vul_name", "severity", "agent_ip", "vul_host_name", "update_time", "source_device"},
		"detect":        {"last_time", "name", "data_type", "severity", "agent_ip", "victim", "out_addr", "source_device"},
		"baseline":      {"agent_ip", "host_name", "check_name", "check_type", "flag", "check_time", "source_device"},
	}[kindKey]
	cols := filterValidColumns(candidates, fields)
	if len(cols) > 0 {
		return cols
	}
	for k, f := range fields {
		if f.DefaultColumn && f.Type != "JSON" {
			cols = append(cols, k)
		}
	}
	return cols
}

func writeSnapshotFile(path string, kinds []Kind) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(kinds, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readSnapshotFile(path string) ([]Kind, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("no snapshot path configured")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var kinds []Kind
	if err := json.Unmarshal(data, &kinds); err != nil {
		return nil, err
	}
	if len(kinds) == 0 {
		return nil, errors.New("empty xdr snapshot")
	}
	for i := range kinds {
		for j := range kinds[i].Fields {
			kinds[i].Fields[j].Operators = Operators(kinds[i].Fields[j].Type)
		}
	}
	return kinds, nil
}
