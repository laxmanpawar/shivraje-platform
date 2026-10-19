package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	Base
	EmployeeCode string    `gorm:"unique;size:64;not null"`
	Mobile       string    `gorm:"unique;size:32;not null"`
	PasswordHash string    `gorm:"not null"`
	FullName     string    `gorm:"not null"`
	Role         string    `gorm:"not null;size:32"`
	IsActive     bool      `gorm:"not null;default:true"`
	Employee     *Employee `gorm:"foreignKey:UserID"`
}

func (User) TableName() string { return "users" }

type RefreshSession struct {
	Base
	UserID    uuid.UUID `gorm:"type:uuid;index;not null"`
	TokenHash string    `gorm:"unique;not null"`
	ExpiresAt time.Time `gorm:"not null"`
	RevokedAt *time.Time
}

type Employee struct {
	Base
	UserID              *uuid.UUID `gorm:"type:uuid;unique"`
	EmployeeCode        string     `gorm:"unique;size:64;not null"`
	FullName            string     `gorm:"not null"`
	Mobile              string     `gorm:"not null"`
	WorkerRole          string     `gorm:"not null;size:32"`
	OpeningBalancePaise int64      `gorm:"not null;default:0"`
	IsActive            bool       `gorm:"not null;default:true"`
}

type RateTemplate struct {
	Base
	Name     string                `gorm:"unique;not null"`
	Versions []RateTemplateVersion `gorm:"foreignKey:TemplateID"`
}

type RateTemplateVersion struct {
	Base
	TemplateID uuid.UUID                  `gorm:"type:uuid;index;not null"`
	Version    int                        `gorm:"not null"`
	IsCurrent  bool                       `gorm:"not null;default:true"`
	Rules      []RateTemplateCapacityRule `gorm:"foreignKey:VersionID"`
}

type RateTemplateCapacityRule struct {
	Base
	VersionID        uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_version_capacity;not null"`
	Capacity         string    `gorm:"uniqueIndex:idx_version_capacity;not null"`
	SitePoolPaise    int64     `gorm:"not null"`
	HelperSharePaise int64     `gorm:"not null"`
}

type Site struct {
	Base
	ProjectNo       *string
	BeneficiaryID   string `gorm:"unique;not null"`
	BeneficiaryName string `gorm:"not null"`
	ContactNo       *string
	City            *string
	Tehsil          *string
	Address         *string
	CompletionDate  *time.Time
	Aging           *int
	PumpCapacity    string `gorm:"size:16;not null;default:''"`
	Status          string `gorm:"not null;default:UNASSIGNED"`
}

type SiteStatusHistory struct {
	Base
	SiteID     uuid.UUID `gorm:"type:uuid;index;not null"`
	FromStatus *string
	ToStatus   string `gorm:"not null"`
	Reason     *string
}

type Assignment struct {
	Base
	SiteID                uuid.UUID `gorm:"type:uuid;index;not null"`
	Version               int       `gorm:"not null;default:1"`
	Status                string    `gorm:"not null;default:ACTIVE"`
	RateTemplateVersionID uuid.UUID `gorm:"type:uuid;not null"`
	Capacity              string    `gorm:"not null"`
	SitePoolPaise         int64     `gorm:"not null"`
	HelperSharePaise      int64     `gorm:"not null"`
	InstallerEarningPaise int64     `gorm:"not null"`
	HelperCount           int       `gorm:"not null;default:0"`
	Workers               []AssignmentWorker
}

type AssignmentWorker struct {
	Base
	AssignmentID uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_assign_emp_role,priority:1;not null"`
	EmployeeID   uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_assign_emp_role,priority:2;not null"`
	Role         string    `gorm:"uniqueIndex:idx_assign_emp_role,priority:3;not null"`
	EarningPaise int64     `gorm:"not null"`
	Employee     Employee  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

type InstallationEvent struct {
	Base
	SiteID       uuid.UUID `gorm:"type:uuid;index;not null"`
	AssignmentID uuid.UUID `gorm:"type:uuid;index;not null"`
	EventType    string    `gorm:"not null"`
	Notes        *string
	ClientOpID   *string `gorm:"unique"`
}

type Approval struct {
	Base
	AssignmentID   uuid.UUID `gorm:"type:uuid;unique;not null"`
	ApprovedBy     uuid.UUID `gorm:"type:uuid;not null"`
	IdempotencyKey *string   `gorm:"unique"`
}

type EarningBatch struct {
	Base
	AssignmentID  uuid.UUID     `gorm:"type:uuid;unique;not null"`
	SiteID        uuid.UUID     `gorm:"type:uuid;index;not null"`
	SitePoolPaise int64         `gorm:"not null"`
	Lines         []EarningLine `gorm:"foreignKey:BatchID"`
}

type EarningLine struct {
	Base
	BatchID     uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_batch_emp_role,priority:1;not null"`
	EmployeeID  uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_batch_emp_role,priority:2;not null"`
	Role        string    `gorm:"uniqueIndex:idx_batch_emp_role,priority:3;not null"`
	AmountPaise int64     `gorm:"not null"`
}

type LedgerEntry struct {
	Base
	EmployeeID   uuid.UUID  `gorm:"type:uuid;index;not null"`
	EntryType    string     `gorm:"not null"`
	AmountPaise  int64      `gorm:"not null"`
	Description  string     `gorm:"not null"`
	SiteID       *uuid.UUID `gorm:"type:uuid"`
	AssignmentID *uuid.UUID `gorm:"type:uuid"`
	PaymentID    *uuid.UUID `gorm:"type:uuid"`
	OccurredAt   time.Time  `gorm:"index;not null"`
}

type Payment struct {
	Base
	EmployeeID     uuid.UUID `gorm:"type:uuid;index;not null"`
	AmountPaise    int64     `gorm:"not null"`
	Method         string    `gorm:"not null"`
	Reference      *string
	Description    string  `gorm:"not null"`
	IdempotencyKey *string `gorm:"unique"`
	OccurredAt     time.Time
}

type ImportBatch struct {
	Base
	Filename    *string
	RowCount    int
	UpsertCount int
	ErrorCount  int
}

type AuditEvent struct {
	Base
	Action     string `gorm:"not null"`
	EntityType string `gorm:"not null"`
	EntityID   *string
	Detail     string
}

func All() []any {
	return []any{
		&User{},
		&RefreshSession{},
		&Employee{},
		&RateTemplate{},
		&RateTemplateVersion{},
		&RateTemplateCapacityRule{},
		&Site{},
		&SiteStatusHistory{},
		&Assignment{},
		&AssignmentWorker{},
		&InstallationEvent{},
		&Approval{},
		&EarningBatch{},
		&EarningLine{},
		&LedgerEntry{},
		&Payment{},
		&ImportBatch{},
		&AuditEvent{},
	}
}
