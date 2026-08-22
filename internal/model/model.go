package model

import "time"

type Role string

const (
	RoleDispatcher Role = "dispatcher"
	RoleSupervisor Role = "supervisor"
	RoleAuditor    Role = "auditor"
)

type Operator struct {
	ID       int64
	Username string
	Role     Role
	Active   bool
}
type Session struct {
	ID         string
	OperatorID int64
	Role       Role
	ExpiresAt  time.Time
	Revoked    bool
}
type RoutePlan struct {
	ID       int64
	Name     string
	Mode     string
	Status   string
	Capacity int
	Version  int
	StartAt  time.Time
	EndAt    time.Time
}
type Reservation struct {
	ID             int64
	PlanID         int64
	VehicleID      string
	Weight         int
	Status         string
	IdempotencyKey string
}
type Incident struct {
	ID          int64
	PlanID      int64
	Severity    string
	State       string
	Description string
	CreatedAt   time.Time
}
type Telemetry struct {
	VehicleID   string
	PlanID      int64
	Speed       float64
	Temperature float64
	At          time.Time
}
type AuditEvent struct {
	ID         int64
	OperatorID int64
	Entity     string
	EntityID   int64
	Action     string
	Outcome    string
	RequestID  string
	At         time.Time
}
