package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/JimmyRamsamynaick/KubeGuard/internal/config"
	"github.com/JimmyRamsamynaick/KubeGuard/internal/kubernetes"
	"github.com/JimmyRamsamynaick/KubeGuard/internal/models"
	"github.com/JimmyRamsamynaick/KubeGuard/internal/scanner"
	"github.com/JimmyRamsamynaick/KubeGuard/internal/websocket"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Server represents the API server
type Server struct {
	config    *config.Config
	db        *gorm.DB
	k8sClient *kubernetes.Client
	scanner   *scanner.SecurityScanner
	wsHub     *websocket.Hub
}

// NewServer creates a new API server instance
func NewServer(cfg *config.Config, db *gorm.DB, k8sClient *kubernetes.Client, scanner *scanner.SecurityScanner, wsHub *websocket.Hub) *Server {
	return &Server{
		config:    cfg,
		db:        db,
		k8sClient: k8sClient,
		scanner:   scanner,
		wsHub:     wsHub,
	}
}

// RegisterRoutes registers all API routes
func (s *Server) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		// Cluster endpoints
		api.GET("/cluster/info", s.getClusterInfo)
		api.GET("/cluster/health", s.getClusterHealth)

		// Namespace endpoints
		api.GET("/namespaces", s.getNamespaces)
		api.GET("/namespaces/:namespace/pods", s.getNamespacePods)

		// Security scan endpoints
		api.GET("/scans", s.getSecurityScans)
		api.GET("/scans/:id", s.getSecurityScan)
		api.POST("/scans/namespace/:namespace", s.triggerNamespaceScan)
		api.GET("/scans/:id/vulnerabilities", s.getScanVulnerabilities)
		api.GET("/scans/:id/violations", s.getScanViolations)

		// Dashboard endpoints
		api.GET("/dashboard/stats", s.getDashboardStats)
		api.GET("/dashboard/alerts", s.getAlerts)
		api.GET("/dashboard/metrics", s.getMetrics)

		// Alert endpoints
		api.GET("/alerts", s.getAlerts)
		api.PUT("/alerts/:id/resolve", s.resolveAlert)

		// WebSocket endpoint
		api.GET("/ws", gin.WrapH(http.HandlerFunc(s.wsHub.HandleWebSocket)))
	}
}

// getClusterInfo returns cluster information
func (s *Server) getClusterInfo(c *gin.Context) {
	info := s.k8sClient.GetClusterInfo()
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   info,
	})
}

// getClusterHealth checks cluster health
func (s *Server) getClusterHealth(c *gin.Context) {
	err := s.k8sClient.IsHealthy(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "error",
			"error":  "Cluster is not healthy",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"healthy": true,
			"message": "Cluster is healthy",
		},
	})
}

// getNamespaces returns all namespaces
func (s *Server) getNamespaces(c *gin.Context) {
	namespaces, err := s.k8sClient.Clientset.CoreV1().Namespaces().List(c.Request.Context(), metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to get namespaces",
			"details": err.Error(),
		})
		return
	}

	var result []gin.H
	for _, ns := range namespaces.Items {
		result = append(result, gin.H{
			"name":       ns.Name,
			"status":     string(ns.Status.Phase),
			"created_at": ns.CreationTimestamp,
			"labels":     ns.Labels,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   result,
	})
}

// getNamespacePods returns pods in a specific namespace
func (s *Server) getNamespacePods(c *gin.Context) {
	namespace := c.Param("namespace")
	
	pods, err := s.k8sClient.Clientset.CoreV1().Pods(namespace).List(c.Request.Context(), metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to get pods",
			"details": err.Error(),
		})
		return
	}

	var result []gin.H
	for _, pod := range pods.Items {
		result = append(result, gin.H{
			"name":       pod.Name,
			"namespace":  pod.Namespace,
			"status":     string(pod.Status.Phase),
			"node":       pod.Spec.NodeName,
			"created_at": pod.CreationTimestamp,
			"labels":     pod.Labels,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   result,
	})
}

// getSecurityScans returns security scan results
func (s *Server) getSecurityScans(c *gin.Context) {
	var scans []models.SecurityScan
	
	query := s.db.Preload("Vulnerabilities").Preload("PolicyViolations")
	
	// Add filters
	if namespace := c.Query("namespace"); namespace != "" {
		query = query.Where("namespace = ?", namespace)
	}
	if resourceType := c.Query("resource_type"); resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&scans).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to get security scans",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   scans,
	})
}

// getSecurityScan returns a specific security scan
func (s *Server) getSecurityScan(c *gin.Context) {
	id := c.Param("id")
	
	var scan models.SecurityScan
	if err := s.db.Preload("Vulnerabilities").Preload("PolicyViolations").First(&scan, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"status": "error",
				"error":  "Security scan not found",
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to get security scan",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   scan,
	})
}

// triggerNamespaceScan triggers a security scan for a namespace
func (s *Server) triggerNamespaceScan(c *gin.Context) {
	namespace := c.Param("namespace")
	
	go func() {
		if err := s.scanner.ScanNamespace(c.Request.Context(), namespace); err != nil {
			// Log error and potentially send notification
			return
		}
		
		// Broadcast scan completion
		s.wsHub.BroadcastMessage("scan_completed", gin.H{
			"namespace": namespace,
			"timestamp": time.Now(),
		})
	}()

	c.JSON(http.StatusAccepted, gin.H{
		"status": "success",
		"message": "Security scan initiated for namespace " + namespace,
	})
}

// getScanVulnerabilities returns vulnerabilities for a specific scan
func (s *Server) getScanVulnerabilities(c *gin.Context) {
	scanID := c.Param("id")
	
	var vulnerabilities []models.Vulnerability
	if err := s.db.Where("security_scan_id = ?", scanID).Find(&vulnerabilities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to get vulnerabilities",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   vulnerabilities,
	})
}

// getScanViolations returns policy violations for a specific scan
func (s *Server) getScanViolations(c *gin.Context) {
	scanID := c.Param("id")
	
	var violations []models.PolicyViolation
	if err := s.db.Where("security_scan_id = ?", scanID).Find(&violations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to get policy violations",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   violations,
	})
}

// getDashboardStats returns dashboard statistics
func (s *Server) getDashboardStats(c *gin.Context) {
	var stats struct {
		TotalScans        int64 `json:"total_scans"`
		ActiveAlerts      int64 `json:"active_alerts"`
		CriticalIssues    int64 `json:"critical_issues"`
		HighIssues        int64 `json:"high_issues"`
		ConnectedClients  int   `json:"connected_clients"`
	}

	// Get scan count
	s.db.Model(&models.SecurityScan{}).Count(&stats.TotalScans)
	
	// Get active alerts
	s.db.Model(&models.Alert{}).Where("status = ?", "open").Count(&stats.ActiveAlerts)
	
	// Get critical issues
	s.db.Model(&models.PolicyViolation{}).Where("severity = ?", "CRITICAL").Count(&stats.CriticalIssues)
	
	// Get high issues
	s.db.Model(&models.PolicyViolation{}).Where("severity = ?", "HIGH").Count(&stats.HighIssues)
	
	// Get connected WebSocket clients
	stats.ConnectedClients = s.wsHub.GetClientCount()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   stats,
	})
}

// getAlerts returns security alerts
func (s *Server) getAlerts(c *gin.Context) {
	var alerts []models.Alert
	
	query := s.db.Model(&models.Alert{})
	
	// Add filters
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if severity := c.Query("severity"); severity != "" {
		query = query.Where("severity = ?", severity)
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&alerts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to get alerts",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   alerts,
	})
}

// resolveAlert resolves a security alert
func (s *Server) resolveAlert(c *gin.Context) {
	id := c.Param("id")
	
	var alert models.Alert
	if err := s.db.First(&alert, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"status": "error",
				"error":  "Alert not found",
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to get alert",
			"details": err.Error(),
		})
		return
	}

	now := time.Now()
	alert.Status = "resolved"
	alert.ResolvedAt = &now

	if err := s.db.Save(&alert).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to resolve alert",
			"details": err.Error(),
		})
		return
	}

	// Broadcast alert resolution
	s.wsHub.BroadcastMessage("alert_resolved", gin.H{
		"alert_id":  alert.ID,
		"timestamp": now,
	})

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   alert,
	})
}

// getMetrics returns performance metrics
func (s *Server) getMetrics(c *gin.Context) {
	var metrics []models.Metric
	
	query := s.db.Model(&models.Metric{})
	
	// Add filters
	if name := c.Query("name"); name != "" {
		query = query.Where("name = ?", name)
	}
	if resourceType := c.Query("resource_type"); resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}

	// Time range filter
	if from := c.Query("from"); from != "" {
		query = query.Where("timestamp >= ?", from)
	}
	if to := c.Query("to"); to != "" {
		query = query.Where("timestamp <= ?", to)
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	offset := (page - 1) * limit

	if err := query.Offset(offset).Limit(limit).Order("timestamp DESC").Find(&metrics).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Failed to get metrics",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   metrics,
	})
}