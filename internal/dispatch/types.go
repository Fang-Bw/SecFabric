// Package dispatch routes normalized events through governed ticket changes.
package dispatch

import (
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/query"
	"gorm.io/gorm"
	"sync"
	"time"
)

type Options struct{ Now func() time.Time }
type Service struct {
	assets      *assetCache
	db          *gorm.DB
	auth        *auth.Service
	query       *query.Service
	changes     *change.Service
	options     Options
	wake        chan struct{}
	replayMu    sync.Mutex
	replayAfter int64
}

func New(db *gorm.DB, a *auth.Service, q *query.Service, c *change.Service, o Options) *Service {
	if o.Now == nil {
		o.Now = time.Now
	}
	return &Service{assets: newAssetCache(), db: db, auth: a, query: q, changes: c, options: o, wake: make(chan struct{}, 1)}
}
func (s *Service) now() time.Time { return s.options.Now().UTC().Truncate(time.Microsecond) }

type Rule struct {
	Warnings           []AssignmentWarning `json:"warnings"`
	OrderSpecified     bool                `json:"-"`
	TargetDevices      []TargetDevice      `json:"targetDevices"`
	Hits24h            int64               `json:"hits24h"`
	Failures24h        int64               `json:"failures24h"`
	ID                 int64               `json:"id"`
	Name               string              `json:"name"`
	Enabled            bool                `json:"enabled"`
	Order              int                 `json:"order"`
	Type               string              `json:"type"`
	Kind               string              `json:"kind"`
	Filter             filter.Node         `json:"filter"`
	Target             query.Selector      `json:"target"`
	CMDB               query.Selector      `json:"cmdb"`
	TicketType         string              `json:"ticketType"`
	Template           Template            `json:"template"`
	DedupKeyTemplate   string              `json:"dedupKeyTemplate"`
	WindowSeconds      int                 `json:"windowSeconds"`
	WindowLimit        int                 `json:"windowLimit"`
	SuppressionSeconds int                 `json:"suppressionSeconds"`
	ContinueMatching   bool                `json:"continueMatching"`
	CreatedAt          time.Time           `json:"createdAt"`
	UpdatedAt          time.Time           `json:"updatedAt"`
}
type Template struct {
	Title           string            `json:"title"`
	Description     string            `json:"description"`
	Priority        string            `json:"priority"`
	PriorityField   string            `json:"priorityField"`
	PriorityMap     map[string]string `json:"priorityMap"`
	AssignmentGroup string            `json:"assignmentGroup"`
	Category        string            `json:"category"`
	Assignee        string            `json:"assignee"`
}
type Request struct {
	Kind           string         `json:"kind"`
	Event          map[string]any `json:"event"`
	Reason         string         `json:"reason"`
	IdempotencyKey string         `json:"idempotencyKey"`
}
type Match struct {
	DeviceName       string `json:"deviceName"`
	DeviceVendor     string `json:"deviceVendor"`
	FailureCode      string `json:"failureCode"`
	FailureMessage   string `json:"failureMessage"`
	EnrichmentMethod string `json:"enrichmentMethod"`
	batchSize        int
	RuleID           int64          `json:"ruleId"`
	RuleName         string         `json:"ruleName"`
	DeviceID         int64          `json:"deviceId"`
	Ticket           map[string]any `json:"ticket"`
	DedupKey         string         `json:"dedupKey"`
	Result           string         `json:"result"`
	ChangeID         int64          `json:"changeId"`
	TicketID         string         `json:"ticketId"`
	TicketNumber     string         `json:"ticketNumber"`
	TicketURL        string         `json:"ticketUrl"`
	EnrichmentError  string         `json:"enrichmentError"`
	SuppressedCount  int64          `json:"suppressedCount"`
}
type Response struct {
	Warnings []AssignmentWarning `json:"warnings"`
	Matches  []Match             `json:"matches"`
}
type Record struct {
	EventStatus      string    `json:"eventStatus"`
	Comment          string    `json:"comment"`
	RuleName         string    `json:"ruleName"`
	DeviceName       string    `json:"deviceName"`
	DeviceVendor     string    `json:"deviceVendor"`
	FailureMessage   string    `json:"failureMessage"`
	EnrichmentMethod string    `json:"enrichmentMethod"`
	FailureCode      string    `json:"failureCode"`
	ID               int64     `json:"id"`
	RuleID           int64     `json:"ruleId"`
	DedupKey         string    `json:"dedupKey"`
	DeviceID         int64     `json:"deviceId"`
	TicketID         string    `json:"ticketId"`
	TicketNumber     string    `json:"ticketNumber"`
	TicketURL        string    `json:"ticketUrl"`
	ChangeID         int64     `json:"changeId"`
	SourceChangeID   int64     `json:"sourceChangeId"`
	Result           string    `json:"result"`
	EnrichmentError  string    `json:"enrichmentError"`
	SuppressedCount  int64     `json:"suppressedCount"`
	CreatedAt        time.Time `json:"createdAt"`
}

// TargetDevice exposes only metadata needed to select a dispatch destination.
type TargetDevice struct {
	Assignment   map[string]map[string]AssignmentSupport `json:"assignment"`
	ID           int64                                   `json:"id"`
	Name         string                                  `json:"name"`
	Vendor       string                                  `json:"vendor"`
	Labels       map[string]string                       `json:"labels"`
	Capabilities []string                                `json:"capabilities"`
	TicketTypes  []string                                `json:"ticketTypes"`
}
type RecordFilter struct {
	RecordID                         *int64 `json:"recordId"`
	RuleID, SourceChangeID, ChangeID int64
	Result, From, To                 string
}
