package models

import (
	"time"

	"gorm.io/gorm"
)

// Cluster represents a Kubernetes cluster
type Cluster struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"uniqueIndex;not null"`
	Description string    `json:"description"`
	Version     string    `json:"version"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relationships
	Namespaces []Namespace `json:"namespaces,omitempty"`
	Pods       []Pod       `json:"pods,omitempty"`
}

// Namespace represents a Kubernetes namespace
type Namespace struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ClusterID uint      `json:"cluster_id" gorm:"not null"`
	Name      string    `json:"name" gorm:"not null"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	Cluster *Cluster `json:"cluster,omitempty" gorm:"foreignKey:ClusterID"`
	Pods    []Pod    `json:"pods,omitempty"`
}

// Pod represents a Kubernetes pod
type Pod struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ClusterID   uint      `json:"cluster_id" gorm:"not null"`
	NamespaceID uint      `json:"namespace_id" gorm:"not null"`
	Name        string    `json:"name" gorm:"not null"`
	Status      string    `json:"status"`
	Phase       string    `json:"phase"`
	NodeName    string    `json:"node_name"`
	PodIP       string    `json:"pod_ip"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relationships
	Cluster    *Cluster    `json:"cluster,omitempty" gorm:"foreignKey:ClusterID"`
	Namespace  *Namespace  `json:"namespace,omitempty" gorm:"foreignKey:NamespaceID"`
	Containers []Container `json:"containers,omitempty"`
}

// Container represents a container within a pod
type Container struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	PodID     uint      `json:"pod_id" gorm:"not null"`
	Name      string    `json:"name" gorm:"not null"`
	Image     string    `json:"image" gorm:"not null"`
	Status    string    `json:"status"`
	Ready     bool      `json:"ready"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	Pod *Pod `json:"pod,omitempty" gorm:"foreignKey:PodID"`
}

// SecurityScan represents a security scan result
type SecurityScan struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	ClusterID     uint      `json:"cluster_id" gorm:"not null"`
	Namespace     string    `json:"namespace" gorm:"not null"`
	ResourceType  string    `json:"resource_type" gorm:"not null"`
	ResourceName  string    `json:"resource_name" gorm:"not null"`
	ScanType      string    `json:"scan_type" gorm:"not null"`
	Status        string    `json:"status" gorm:"not null"`
	Score         float64   `json:"score"`
	Summary       string    `json:"summary"`
	StartedAt     time.Time `json:"started_at"`
	CompletedAt   *time.Time `json:"completed_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// Relationships
	Cluster         *Cluster          `json:"cluster,omitempty" gorm:"foreignKey:ClusterID"`
	Vulnerabilities []Vulnerability   `json:"vulnerabilities,omitempty"`
	PolicyViolations []PolicyViolation `json:"policy_violations,omitempty"`
}

// Vulnerability represents a security vulnerability
type Vulnerability struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	SecurityScanID uint      `json:"security_scan_id" gorm:"not null"`
	CVE            string    `json:"cve"`
	Title          string    `json:"title" gorm:"not null"`
	Description    string    `json:"description"`
	Severity       string    `json:"severity" gorm:"not null"`
	Score          float64   `json:"score"`
	Package        string    `json:"package"`
	Version        string    `json:"version"`
	FixedVersion   string    `json:"fixed_version"`
	References     string    `json:"references" gorm:"type:text"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	// Relationships
	SecurityScan *SecurityScan `json:"security_scan,omitempty" gorm:"foreignKey:SecurityScanID"`
}

// PolicyViolation represents a policy violation
type PolicyViolation struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	SecurityScanID uint      `json:"security_scan_id" gorm:"not null"`
	PolicyName     string    `json:"policy_name" gorm:"not null"`
	RuleName       string    `json:"rule_name" gorm:"not null"`
	ResourceType   string    `json:"resource_type" gorm:"not null"`
	ResourceName   string    `json:"resource_name" gorm:"not null"`
	Namespace      string    `json:"namespace" gorm:"not null"`
	Severity       string    `json:"severity" gorm:"not null"`
	Message        string    `json:"message" gorm:"not null"`
	Remediation    string    `json:"remediation"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	// Relationships
	SecurityScan *SecurityScan `json:"security_scan,omitempty" gorm:"foreignKey:SecurityScanID"`
}

// Alert represents a security alert
type Alert struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	ClusterID    uint      `json:"cluster_id" gorm:"not null"`
	Title        string    `json:"title" gorm:"not null"`
	Description  string    `json:"description" gorm:"not null"`
	Severity     string    `json:"severity" gorm:"not null"`
	Status       string    `json:"status" gorm:"not null;default:'open'"`
	ResourceType string    `json:"resource_type"`
	ResourceName string    `json:"resource_name"`
	Namespace    string    `json:"namespace"`
	Labels       string    `json:"labels" gorm:"type:text"`
	Annotations  string    `json:"annotations" gorm:"type:text"`
	ResolvedAt   *time.Time `json:"resolved_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// Relationships
	Cluster *Cluster `json:"cluster,omitempty" gorm:"foreignKey:ClusterID"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	UserID       string    `json:"user_id" gorm:"not null"`
	Action       string    `json:"action" gorm:"not null"`
	ResourceType string    `json:"resource_type"`
	ResourceName string    `json:"resource_name"`
	Namespace    string    `json:"namespace"`
	Details      string    `json:"details" gorm:"type:text"`
	IPAddress    string    `json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	Timestamp    time.Time `json:"timestamp" gorm:"not null"`
}

// Metric represents a performance or security metric
type Metric struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	ClusterID    uint      `json:"cluster_id" gorm:"not null"`
	Name         string    `json:"name" gorm:"not null"`
	Value        float64   `json:"value" gorm:"not null"`
	Unit         string    `json:"unit"`
	ResourceType string    `json:"resource_type"`
	ResourceName string    `json:"resource_name"`
	Namespace    string    `json:"namespace"`
	Labels       string    `json:"labels" gorm:"type:text"`
	Timestamp    time.Time `json:"timestamp" gorm:"not null"`

	// Relationships
	Cluster *Cluster `json:"cluster,omitempty" gorm:"foreignKey:ClusterID"`
}

// BeforeCreate hook for Cluster
func (c *Cluster) BeforeCreate(tx *gorm.DB) error {
	if c.Status == "" {
		c.Status = "active"
	}
	return nil
}

// BeforeCreate hook for Namespace
func (n *Namespace) BeforeCreate(tx *gorm.DB) error {
	if n.Status == "" {
		n.Status = "active"
	}
	return nil
}

// BeforeCreate hook for Pod
func (p *Pod) BeforeCreate(tx *gorm.DB) error {
	if p.Status == "" {
		p.Status = "unknown"
	}
	return nil
}

// BeforeCreate hook for Container
func (c *Container) BeforeCreate(tx *gorm.DB) error {
	if c.Status == "" {
		c.Status = "unknown"
	}
	return nil
}

// BeforeCreate hook for SecurityScan
func (s *SecurityScan) BeforeCreate(tx *gorm.DB) error {
	if s.Status == "" {
		s.Status = "pending"
	}
	if s.StartedAt.IsZero() {
		s.StartedAt = time.Now().UTC()
	}
	return nil
}

// BeforeCreate hook for Alert
func (a *Alert) BeforeCreate(tx *gorm.DB) error {
	if a.Status == "" {
		a.Status = "open"
	}
	return nil
}