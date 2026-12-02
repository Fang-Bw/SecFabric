// Package change is the shared authorization and governance boundary for device
// mutations. REST and future automation callers use these same service methods.
package change

import (
	"context"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/query"
	"gorm.io/gorm"
)

type Options struct {
	Now                               func() time.Time
	Interval, LeaseTTL, DeviceTimeout time.Duration
}
type Service struct {
	db                    *gorm.DB
	auth                  *auth.Service
	devices               *device.Service
	runner                *runner.Runner
	options               Options
	hookMu                sync.RWMutex
	lifecycleHook         func(context.Context, int64) error
	lifecycleRecoveryHook func(context.Context) error
	applyGuard            func(context.Context, int64) error
}

func New(db *gorm.DB, a *auth.Service, d *device.Service, e *executor.Executor, o Options) *Service {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Interval <= 0 {
		o.Interval = 30 * time.Second
	}
	if o.LeaseTTL <= 0 {
		o.LeaseTTL = 30 * time.Second
	}
	if o.DeviceTimeout <= 0 {
		o.DeviceTimeout = 60 * time.Second
	}
	return &Service{db: db, auth: a, devices: d, runner: runner.New(e), options: o}
}
func (s *Service) now() time.Time { return s.options.Now().UTC().Truncate(time.Microsecond) }

type Request struct {
	// DispatchGenerated is set only by internal ticket orchestration, never JSON.
	DispatchGenerated bool `json:"-"`
	// BatchSize preserves the full orchestration target count when each governed
	// change has device-specific input. It can only raise risk and is never decoded from JSON.
	BatchSize      int `json:"-"`
	targets        []capability.Target
	riskReasons    []string
	Capability     string         `json:"capability"`
	Selector       query.Selector `json:"selector"`
	Input          map[string]any `json:"input"`
	Reason         string         `json:"reason"`
	TTL            string         `json:"ttl"`
	IdempotencyKey string         `json:"idempotencyKey"`
	AllowInternal  bool           `json:"allowInternal"`
	DryRun         bool           `json:"dryRun"`
}
type PlanTarget struct {
	Irreversible   map[string]string `json:"irreversible,omitempty"`
	RollbackSteps  []map[string]any  `json:"rollbackSteps"`
	RiskReasons    []string          `json:"riskReasons"`
	DeviceID       int64             `json:"deviceId"`
	DeviceName     string            `json:"deviceName"`
	PackageName    string            `json:"packageName"`
	PackageVersion string            `json:"packageVersion"`
	DeviceRevision time.Time         `json:"deviceRevision"`
	Risk           string            `json:"risk"`
	Status         string            `json:"status"`
	Excluded       string            `json:"excluded,omitempty"`
	ErrorCode      string            `json:"errorCode,omitempty"`
	Message        string            `json:"message,omitempty"`
	Before         any               `json:"before"`
	Steps          []map[string]any  `json:"steps"`
}
type Timeline struct {
	Status string    `json:"status"`
	At     time.Time `json:"at"`
}
type Target struct {
	ID         int64  `json:"id"`
	DeviceID   int64  `json:"deviceId"`
	DeviceName string `json:"deviceName"`
	runner.MutationState
	Attempts int64 `json:"attempts"`
}
type Approval struct {
	ApproverID   int64     `json:"approverId"`
	ApproverName string    `json:"approverName"`
	Decision     string    `json:"decision"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"createdAt"`
}
type RollbackRecord struct {
	ActorKind string    `json:"actorKind"`
	ActorName string    `json:"actorName"`
	At        time.Time `json:"at"`
	Reason    string    `json:"reason"`
	Retry     bool      `json:"retry"`
}
type Detail struct {
	Effect            string              `json:"effect,omitempty"`
	Rollbacks         []RollbackRecord    `json:"rollbacks"`
	TTL               string              `json:"ttl"`
	TargetValues      []capability.Target `json:"targetValues"`
	ExcludedScope     int                 `json:"excludedScope"`
	CanApprove        bool                `json:"canApprove"`
	ID                int64               `json:"id"`
	Capability        string              `json:"capability"`
	CapabilityTitle   map[string]string   `json:"capabilityTitle,omitempty"`
	Input             map[string]any      `json:"input"`
	Reason            string              `json:"reason"`
	Risk              string              `json:"risk"`
	Status            string              `json:"status"`
	RequesterName     string              `json:"requesterName"`
	RequesterUserID   int64               `json:"requesterUserId"`
	ApprovalsRequired int64               `json:"approvalsRequired"`
	ApprovedBy        string              `json:"approvedBy"`
	ExpireAt          *time.Time          `json:"expireAt"`
	CreatedAt         time.Time           `json:"createdAt"`
	UpdatedAt         time.Time           `json:"updatedAt"`
	Drift             bool                `json:"drift"`
	Error             string              `json:"error"`
	Plan              []PlanTarget        `json:"plan"`
	Targets           []Target            `json:"targets"`
	Timeline          []Timeline          `json:"timeline"`
	Approvals         []Approval          `json:"approvals"`
	Idempotent        bool                `json:"idempotent"`
	DryRun            bool                `json:"dryRun"`
	Guards            []string            `json:"guards"`
}
type Filter struct {
	Page, PageSize                      int
	Status, Risk, Capability, Requester string
	Drift                               *bool
}
