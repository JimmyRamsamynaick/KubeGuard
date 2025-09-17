package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	socketio "github.com/googollee/go-socket.io"
	"github.com/sirupsen/logrus"
)

func main() {
	// Set up logging
	logrus.SetLevel(logrus.InfoLevel)
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	// Create Gin router
	r := gin.Default()

	// Configure CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowCredentials = true
	r.Use(cors.New(config))

	// Create Socket.IO server
	server := socketio.NewServer(nil)

	// Socket.IO event handlers
	server.OnConnect("/", func(s socketio.Conn) error {
		s.SetContext("")
		logrus.Info("Socket.IO client connected:", s.ID())
		return nil
	})

	server.OnEvent("/", "subscribe", func(s socketio.Conn, data map[string]interface{}) {
		logrus.Info("Client subscribed to events:", data)
		s.Emit("subscribed", map[string]interface{}{
			"status": "success",
			"events": data["events"],
		})
	})

	server.OnEvent("/", "ping", func(s socketio.Conn, data map[string]interface{}) {
		logrus.Info("Received ping from client:", s.ID())
		s.Emit("pong", map[string]interface{}{
			"timestamp": time.Now().Unix(),
			"clientId":  s.ID(),
		})
	})

	server.OnDisconnect("/", func(s socketio.Conn, reason string) {
		logrus.Info("Socket.IO client disconnected:", s.ID(), "reason:", reason)
	})

	// Start periodic data broadcasting
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				// Broadcast real-time metrics to all connected clients
				metrics := map[string]interface{}{
					"type": "metrics",
					"data": map[string]interface{}{
						"timestamp": time.Now().Format(time.RFC3339),
						"cpu":       fmt.Sprintf("%.1f", 60.0+10.0*float64(time.Now().Second())/60.0),
						"memory":    fmt.Sprintf("%.1f", 70.0+5.0*float64(time.Now().Second())/60.0),
						"pods":      45 + time.Now().Second()%5,
						"alerts":    3 + time.Now().Second()%3,
					},
				}
				server.BroadcastToNamespace("/", "metrics", metrics)

				// Occasionally send alerts
				if time.Now().Second()%15 == 0 {
					alert := map[string]interface{}{
						"type": "alert",
						"data": map[string]interface{}{
							"id":        fmt.Sprintf("alert-%d", time.Now().Unix()),
							"severity":  "warning",
							"message":   "High CPU usage detected in namespace 'default'",
							"timestamp": time.Now().Format(time.RFC3339),
							"namespace": "default",
						},
					}
					server.BroadcastToNamespace("/", "alert", alert)
				}
			}
		}
	}()

	// API Routes
	api := r.Group("/api")
	{
		api.GET("/cluster/info", getClusterInfo)
		api.GET("/cluster/nodes", getNodes)
		api.GET("/cluster/namespaces", getNamespaces)
		api.GET("/dashboard/metrics", getDashboardMetrics)
		api.GET("/alerts", getAlerts)
		api.GET("/security/scans", getSecurityScans)
		api.GET("/security/vulnerabilities", getVulnerabilities)
		api.GET("/security/policies", getSecurityPolicies)
		api.GET("/anomalies", getAnomalies)
		api.GET("/anomalies/models", getAnomalyModels)
	}

	// Socket.IO endpoint
	r.GET("/socket.io/*any", gin.WrapH(server))
	r.POST("/socket.io/*any", gin.WrapH(server))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "timestamp": time.Now().Format(time.RFC3339)})
	})

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// Start server in a goroutine
	go func() {
		logrus.Info("Server starting on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.Fatal("Server forced to shutdown:", err)
	}

	logrus.Info("Server exited")
}

func getClusterInfo(c *gin.Context) {
	c.JSON(200, gin.H{
		"name":        "development-cluster",
		"version":     "v1.28.0",
		"nodes":       3,
		"namespaces":  12,
		"pods":        45,
		"services":    23,
		"status":      "healthy",
		"lastUpdate": time.Now().Format(time.RFC3339),
	})
}

func getNodes(c *gin.Context) {
	c.JSON(200, []gin.H{
		{
			"name":   "node-1",
			"status": "Ready",
			"cpu":    "2.5/4",
			"memory": "6.2/8",
			"pods":   "15/20",
		},
		{
			"name":   "node-2",
			"status": "Ready",
			"cpu":    "1.8/4",
			"memory": "4.1/8",
			"pods":   "12/20",
		},
		{
			"name":   "node-3",
			"status": "Ready",
			"cpu":    "3.1/4",
			"memory": "7.5/8",
			"pods":   "18/20",
		},
	})
}

func getNamespaces(c *gin.Context) {
	c.JSON(200, []gin.H{
		{"name": "default", "status": "Active", "pods": 15},
		{"name": "kube-system", "status": "Active", "pods": 12},
		{"name": "monitoring", "status": "Active", "pods": 8},
		{"name": "ingress-nginx", "status": "Active", "pods": 3},
	})
}

func getDashboardMetrics(c *gin.Context) {
	c.JSON(200, gin.H{
		"totalPods":      45,
		"healthyPods":    42,
		"unhealthyPods":  3,
		"totalNodes":     3,
		"readyNodes":     3,
		"notReadyNodes":  0,
		"namespaces":     12,
		"services":       23,
		"deployments":    18,
		"vulnerabilities": gin.H{
			"critical": 2,
			"high":     5,
			"medium":   12,
			"low":      8,
		},
		"alerts": gin.H{
			"critical": 1,
			"warning":  4,
			"info":     2,
		},
		"cpuUsage":    fmt.Sprintf("%.1f", 65.0+10.0*float64(time.Now().Second())/60.0),
		"memoryUsage": fmt.Sprintf("%.1f", 72.0+8.0*float64(time.Now().Second())/60.0),
		"timestamp":   time.Now().Format(time.RFC3339),
	})
}

func getAlerts(c *gin.Context) {
	c.JSON(200, []gin.H{
		{
			"id":          "alert-001",
			"severity":    "critical",
			"title":       "Pod CrashLoopBackOff",
			"description": "Pod 'webapp-deployment-xyz' is in CrashLoopBackOff state",
			"namespace":   "default",
			"timestamp":   time.Now().Add(-time.Hour).Format(time.RFC3339),
			"status":      "active",
		},
		{
			"id":          "alert-002",
			"severity":    "warning",
			"title":       "High CPU Usage",
			"description": "Node 'node-3' CPU usage is above 80%",
			"namespace":   "kube-system",
			"timestamp":   time.Now().Add(-30 * time.Minute).Format(time.RFC3339),
			"status":      "active",
		},
		{
			"id":          "alert-003",
			"severity":    "info",
			"title":       "Deployment Scaled",
			"description": "Deployment 'api-service' scaled to 5 replicas",
			"namespace":   "default",
			"timestamp":   time.Now().Add(-15 * time.Minute).Format(time.RFC3339),
			"status":      "resolved",
		},
	})
}

func getSecurityScans(c *gin.Context) {
	c.JSON(200, []gin.H{
		{
			"id":          "scan-001",
			"namespace":   "default",
			"timestamp":   time.Now().Add(-time.Hour).Format(time.RFC3339),
			"status":      "completed",
			"duration":    "2m 34s",
			"imagesScanned": 8,
			"vulnerabilities": gin.H{
				"critical": 1,
				"high":     2,
				"medium":   3,
				"low":      1,
			},
		},
		{
			"id":          "scan-002",
			"namespace":   "kube-system",
			"timestamp":   time.Now().Add(-2 * time.Hour).Format(time.RFC3339),
			"status":      "completed",
			"duration":    "1m 45s",
			"imagesScanned": 5,
			"vulnerabilities": gin.H{
				"critical": 0,
				"high":     1,
				"medium":   2,
				"low":      0,
			},
		},
	})
}

func getVulnerabilities(c *gin.Context) {
	c.JSON(200, []gin.H{
		{
			"id":          "vuln-001",
			"cve":         "CVE-2023-1234",
			"severity":    "critical",
			"title":       "Remote Code Execution in nginx",
			"description": "A critical vulnerability allows remote code execution",
			"package":     "nginx:1.20.1",
			"namespace":   "default",
			"pod":         "webapp-deployment-xyz",
			"fixVersion":  "1.20.2",
			"publishedDate": time.Now().Add(-7 * 24 * time.Hour).Format(time.RFC3339),
		},
		{
			"id":          "vuln-002",
			"cve":         "CVE-2023-5678",
			"severity":    "high",
			"title":       "SQL Injection in PostgreSQL",
			"description": "SQL injection vulnerability in PostgreSQL driver",
			"package":     "postgresql:13.7",
			"namespace":   "database",
			"pod":         "postgres-deployment-abc",
			"fixVersion":  "13.8",
			"publishedDate": time.Now().Add(-3 * 24 * time.Hour).Format(time.RFC3339),
		},
	})
}

func getSecurityPolicies(c *gin.Context) {
	c.JSON(200, []gin.H{
		{
			"name":        "pod-security-policy",
			"namespace":   "default",
			"type":        "PodSecurityPolicy",
			"status":      "active",
			"violations":  2,
			"lastUpdated": time.Now().Add(-24 * time.Hour).Format(time.RFC3339),
		},
		{
			"name":        "network-policy-deny-all",
			"namespace":   "production",
			"type":        "NetworkPolicy",
			"status":      "active",
			"violations":  0,
			"lastUpdated": time.Now().Add(-48 * time.Hour).Format(time.RFC3339),
		},
	})
}

func getAnomalies(c *gin.Context) {
	c.JSON(200, []gin.H{
		{
			"id":          "anomaly-001",
			"type":        "resource_usage",
			"severity":    "medium",
			"title":       "Unusual CPU Spike",
			"description": "CPU usage increased by 300% compared to baseline",
			"namespace":   "default",
			"pod":         "api-service-xyz",
			"timestamp":   time.Now().Add(-30 * time.Minute).Format(time.RFC3339),
			"confidence":  0.85,
			"baseline":    "15%",
			"current":     "60%",
		},
		{
			"id":          "anomaly-002",
			"type":        "network_traffic",
			"severity":    "high",
			"title":       "Suspicious Network Activity",
			"description": "Unusual outbound traffic pattern detected",
			"namespace":   "production",
			"pod":         "worker-deployment-abc",
			"timestamp":   time.Now().Add(-15 * time.Minute).Format(time.RFC3339),
			"confidence":  0.92,
			"baseline":    "10MB/s",
			"current":     "150MB/s",
		},
	})
}

func getAnomalyModels(c *gin.Context) {
	c.JSON(200, []gin.H{
		{
			"id":           "model-001",
			"name":         "CPU Usage Anomaly Detection",
			"type":         "resource_monitoring",
			"status":       "active",
			"accuracy":     0.94,
			"lastTrained":  time.Now().Add(-7 * 24 * time.Hour).Format(time.RFC3339),
			"dataPoints":   15000,
			"anomaliesDetected": 23,
		},
		{
			"id":           "model-002",
			"name":         "Network Traffic Analysis",
			"type":         "network_monitoring",
			"status":       "active",
			"accuracy":     0.89,
			"lastTrained":  time.Now().Add(-3 * 24 * time.Hour).Format(time.RFC3339),
			"dataPoints":   8500,
			"anomaliesDetected": 12,
		},
	})
}