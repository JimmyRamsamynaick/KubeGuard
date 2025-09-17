package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/JimmyRamsamynaick/KubeGuard/internal/kubernetes"
	"github.com/JimmyRamsamynaick/KubeGuard/internal/models"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SecurityScanner handles security scanning of Kubernetes resources
type SecurityScanner struct {
	k8sClient *kubernetes.Client
	db        *gorm.DB
	logger    *logrus.Logger
}

// ScanResult represents the result of a security scan
type ScanResult struct {
	ResourceType     string                `json:"resource_type"`
	ResourceName     string                `json:"resource_name"`
	Namespace        string                `json:"namespace"`
	Vulnerabilities  []VulnerabilityResult `json:"vulnerabilities"`
	PolicyViolations []PolicyViolation     `json:"policy_violations"`
	Score            float64               `json:"score"`
	Summary          string                `json:"summary"`
}

// VulnerabilityResult represents a vulnerability finding
type VulnerabilityResult struct {
	CVE          string  `json:"cve"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Severity     string  `json:"severity"`
	Score        float64 `json:"score"`
	Package      string  `json:"package"`
	Version      string  `json:"version"`
	FixedVersion string  `json:"fixed_version"`
	References   []string `json:"references"`
}

// PolicyViolation represents a policy violation
type PolicyViolation struct {
	PolicyName   string `json:"policy_name"`
	RuleName     string `json:"rule_name"`
	Severity     string `json:"severity"`
	Message      string `json:"message"`
	Remediation  string `json:"remediation"`
}

// NewSecurityScanner creates a new security scanner instance
func NewSecurityScanner(k8sClient *kubernetes.Client, db *gorm.DB) *SecurityScanner {
	return &SecurityScanner{
		k8sClient: k8sClient,
		db:        db,
		logger:    logrus.New(),
	}
}

// StartPeriodicScans starts periodic security scans
func (s *SecurityScanner) StartPeriodicScans(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute) // Scan every 5 minutes
	defer ticker.Stop()

	s.logger.Info("Starting periodic security scans")

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Stopping periodic security scans")
			return
		case <-ticker.C:
			if err := s.ScanAllNamespaces(ctx); err != nil {
				s.logger.WithError(err).Error("Failed to perform periodic scan")
			}
		}
	}
}

// ScanAllNamespaces scans all namespaces in the cluster
func (s *SecurityScanner) ScanAllNamespaces(ctx context.Context) error {
	namespaces, err := s.k8sClient.Clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list namespaces: %w", err)
	}

	for _, ns := range namespaces.Items {
		if err := s.ScanNamespace(ctx, ns.Name); err != nil {
			s.logger.WithError(err).WithField("namespace", ns.Name).Error("Failed to scan namespace")
		}
	}

	return nil
}

// ScanNamespace scans all resources in a specific namespace
func (s *SecurityScanner) ScanNamespace(ctx context.Context, namespace string) error {
	s.logger.WithField("namespace", namespace).Info("Starting namespace scan")

	// Scan pods
	if err := s.scanPods(ctx, namespace); err != nil {
		return fmt.Errorf("failed to scan pods in namespace %s: %w", namespace, err)
	}

	return nil
}

// scanPods scans all pods in a namespace
func (s *SecurityScanner) scanPods(ctx context.Context, namespace string) error {
	pods, err := s.k8sClient.Clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list pods: %w", err)
	}

	for _, pod := range pods.Items {
		result, err := s.scanPod(ctx, &pod)
		if err != nil {
			s.logger.WithError(err).WithFields(logrus.Fields{
				"namespace": namespace,
				"pod":       pod.Name,
			}).Error("Failed to scan pod")
			continue
		}

		if err := s.saveScanResult(result); err != nil {
			s.logger.WithError(err).Error("Failed to save scan result")
		}
	}

	return nil
}

// scanPod performs security scanning on a single pod
func (s *SecurityScanner) scanPod(ctx context.Context, pod *corev1.Pod) (*ScanResult, error) {
	result := &ScanResult{
		ResourceType: "Pod",
		ResourceName: pod.Name,
		Namespace:    pod.Namespace,
	}

	var violations []PolicyViolation
	var vulnerabilities []VulnerabilityResult

	// Check for privileged containers
	for _, container := range pod.Spec.Containers {
		if container.SecurityContext != nil && container.SecurityContext.Privileged != nil && *container.SecurityContext.Privileged {
			violations = append(violations, PolicyViolation{
				PolicyName:  "Security Context",
				RuleName:    "No Privileged Containers",
				Severity:    "HIGH",
				Message:     fmt.Sprintf("Container '%s' is running in privileged mode", container.Name),
				Remediation: "Remove privileged: true from container security context",
			})
		}

		// Check for root user
		if container.SecurityContext != nil && container.SecurityContext.RunAsUser != nil && *container.SecurityContext.RunAsUser == 0 {
			violations = append(violations, PolicyViolation{
				PolicyName:  "Security Context",
				RuleName:    "No Root User",
				Severity:    "MEDIUM",
				Message:     fmt.Sprintf("Container '%s' is running as root user", container.Name),
				Remediation: "Set runAsUser to a non-root user ID",
			})
		}

		// Check for missing resource limits
		if container.Resources.Limits == nil || len(container.Resources.Limits) == 0 {
			violations = append(violations, PolicyViolation{
				PolicyName:  "Resource Management",
				RuleName:    "Resource Limits Required",
				Severity:    "MEDIUM",
				Message:     fmt.Sprintf("Container '%s' has no resource limits defined", container.Name),
				Remediation: "Define CPU and memory limits for the container",
			})
		}

		// Check for image vulnerabilities (simplified)
		if strings.Contains(container.Image, "latest") {
			violations = append(violations, PolicyViolation{
				PolicyName:  "Image Security",
				RuleName:    "No Latest Tags",
				Severity:    "LOW",
				Message:     fmt.Sprintf("Container '%s' uses 'latest' tag", container.Name),
				Remediation: "Use specific version tags instead of 'latest'",
			})
		}
	}

	// Check for host network usage
	if pod.Spec.HostNetwork {
		violations = append(violations, PolicyViolation{
			PolicyName:  "Network Security",
			RuleName:    "No Host Network",
			Severity:    "HIGH",
			Message:     "Pod is using host network",
			Remediation: "Remove hostNetwork: true from pod specification",
		})
	}

	// Check for host PID usage
	if pod.Spec.HostPID {
		violations = append(violations, PolicyViolation{
			PolicyName:  "Process Security",
			RuleName:    "No Host PID",
			Severity:    "HIGH",
			Message:     "Pod is using host PID namespace",
			Remediation: "Remove hostPID: true from pod specification",
		})
	}

	// Check for host IPC usage
	if pod.Spec.HostIPC {
		violations = append(violations, PolicyViolation{
			PolicyName:  "IPC Security",
			RuleName:    "No Host IPC",
			Severity:    "MEDIUM",
			Message:     "Pod is using host IPC namespace",
			Remediation: "Remove hostIPC: true from pod specification",
		})
	}

	result.PolicyViolations = violations
	result.Vulnerabilities = vulnerabilities
	result.Score = s.calculateSecurityScore(violations, vulnerabilities)
	result.Summary = s.generateSummary(violations, vulnerabilities)

	return result, nil
}

// calculateSecurityScore calculates a security score based on findings
func (s *SecurityScanner) calculateSecurityScore(violations []PolicyViolation, vulnerabilities []VulnerabilityResult) float64 {
	score := 100.0

	for _, violation := range violations {
		switch violation.Severity {
		case "CRITICAL":
			score -= 25
		case "HIGH":
			score -= 15
		case "MEDIUM":
			score -= 10
		case "LOW":
			score -= 5
		}
	}

	for _, vuln := range vulnerabilities {
		switch vuln.Severity {
		case "CRITICAL":
			score -= 20
		case "HIGH":
			score -= 12
		case "MEDIUM":
			score -= 8
		case "LOW":
			score -= 3
		}
	}

	if score < 0 {
		score = 0
	}

	return score
}

// generateSummary generates a human-readable summary of the scan results
func (s *SecurityScanner) generateSummary(violations []PolicyViolation, vulnerabilities []VulnerabilityResult) string {
	if len(violations) == 0 && len(vulnerabilities) == 0 {
		return "No security issues found"
	}

	var summary strings.Builder
	
	if len(violations) > 0 {
		summary.WriteString(fmt.Sprintf("Found %d policy violations", len(violations)))
		
		criticalCount := 0
		highCount := 0
		for _, v := range violations {
			switch v.Severity {
			case "CRITICAL":
				criticalCount++
			case "HIGH":
				highCount++
			}
		}
		
		if criticalCount > 0 || highCount > 0 {
			summary.WriteString(" (")
			if criticalCount > 0 {
				summary.WriteString(fmt.Sprintf("%d critical", criticalCount))
			}
			if highCount > 0 {
				if criticalCount > 0 {
					summary.WriteString(", ")
				}
				summary.WriteString(fmt.Sprintf("%d high", highCount))
			}
			summary.WriteString(")")
		}
	}

	if len(vulnerabilities) > 0 {
		if summary.Len() > 0 {
			summary.WriteString("; ")
		}
		summary.WriteString(fmt.Sprintf("Found %d vulnerabilities", len(vulnerabilities)))
	}

	return summary.String()
}

// saveScanResult saves the scan result to the database
func (s *SecurityScanner) saveScanResult(result *ScanResult) error {
	// Create security scan record
	scan := &models.SecurityScan{
		ClusterID:    1, // TODO: Get actual cluster ID
		Namespace:    result.Namespace,
		ResourceType: result.ResourceType,
		ResourceName: result.ResourceName,
		ScanType:     "security",
		Status:       "completed",
		Score:        result.Score,
		Summary:      result.Summary,
		StartedAt:    time.Now().UTC(),
		CompletedAt:  &[]time.Time{time.Now().UTC()}[0],
	}

	if err := s.db.Create(scan).Error; err != nil {
		return fmt.Errorf("failed to create security scan record: %w", err)
	}

	// Save vulnerabilities
	for _, vuln := range result.Vulnerabilities {
		vulnerability := &models.Vulnerability{
			SecurityScanID: scan.ID,
			CVE:            vuln.CVE,
			Title:          vuln.Title,
			Description:    vuln.Description,
			Severity:       vuln.Severity,
			Score:          vuln.Score,
			Package:        vuln.Package,
			Version:        vuln.Version,
			FixedVersion:   vuln.FixedVersion,
		}

		if len(vuln.References) > 0 {
			refs, _ := json.Marshal(vuln.References)
			vulnerability.References = string(refs)
		}

		if err := s.db.Create(vulnerability).Error; err != nil {
			s.logger.WithError(err).Error("Failed to save vulnerability")
		}
	}

	// Save policy violations
	for _, violation := range result.PolicyViolations {
		policyViolation := &models.PolicyViolation{
			SecurityScanID: scan.ID,
			PolicyName:     violation.PolicyName,
			RuleName:       violation.RuleName,
			ResourceType:   result.ResourceType,
			ResourceName:   result.ResourceName,
			Namespace:      result.Namespace,
			Severity:       violation.Severity,
			Message:        violation.Message,
			Remediation:    violation.Remediation,
		}

		if err := s.db.Create(policyViolation).Error; err != nil {
			s.logger.WithError(err).Error("Failed to save policy violation")
		}
	}

	return nil
}