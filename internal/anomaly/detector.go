package anomaly

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"
	"sync"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	metricsv1beta1 "k8s.io/metrics/pkg/client/clientset/versioned"
)

// MetricPoint represents a single metric measurement
type MetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Labels    map[string]string `json:"labels"`
}

// Anomaly represents a detected anomaly
type Anomaly struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	Severity    string            `json:"severity"`
	Resource    string            `json:"resource"`
	Namespace   string            `json:"namespace"`
	Pod         string            `json:"pod,omitempty"`
	Metric      string            `json:"metric"`
	Value       float64           `json:"value"`
	Expected    float64           `json:"expected"`
	Deviation   float64           `json:"deviation"`
	Confidence  float64           `json:"confidence"`
	Timestamp   time.Time         `json:"timestamp"`
	Description string            `json:"description"`
	Labels      map[string]string `json:"labels"`
}

// TimeSeriesData holds historical metric data
type TimeSeriesData struct {
	Points []MetricPoint `json:"points"`
	mu     sync.RWMutex
}

// StatisticalModel holds statistical parameters for anomaly detection
type StatisticalModel struct {
	Mean       float64 `json:"mean"`
	StdDev     float64 `json:"std_dev"`
	Threshold  float64 `json:"threshold"`
	SampleSize int     `json:"sample_size"`
	LastUpdate time.Time `json:"last_update"`
}

// AnomalyDetector handles anomaly detection using various algorithms
type AnomalyDetector struct {
	kubeClient    kubernetes.Interface
	metricsClient metricsv1beta1.Interface
	
	// Time series storage
	timeSeries map[string]*TimeSeriesData
	models     map[string]*StatisticalModel
	
	// Configuration
	config DetectorConfig
	
	// Channels for communication
	anomalyChan chan Anomaly
	stopChan    chan struct{}
	
	mu sync.RWMutex
}

// DetectorConfig holds configuration for the anomaly detector
type DetectorConfig struct {
	// Detection parameters
	WindowSize       time.Duration `json:"window_size"`
	SampleInterval   time.Duration `json:"sample_interval"`
	MinSamples       int           `json:"min_samples"`
	ThresholdFactor  float64       `json:"threshold_factor"`
	
	// Sensitivity settings
	CPUThreshold     float64 `json:"cpu_threshold"`
	MemoryThreshold  float64 `json:"memory_threshold"`
	NetworkThreshold float64 `json:"network_threshold"`
	
	// Model parameters
	ModelUpdateInterval time.Duration `json:"model_update_interval"`
	MaxDataPoints       int           `json:"max_data_points"`
}

// NewAnomalyDetector creates a new anomaly detector
func NewAnomalyDetector(kubeClient kubernetes.Interface, metricsClient metricsv1beta1.Interface) *AnomalyDetector {
	config := DetectorConfig{
		WindowSize:          30 * time.Minute,
		SampleInterval:      1 * time.Minute,
		MinSamples:          10,
		ThresholdFactor:     2.5, // 2.5 standard deviations
		CPUThreshold:        80.0,
		MemoryThreshold:     85.0,
		NetworkThreshold:    90.0,
		ModelUpdateInterval: 5 * time.Minute,
		MaxDataPoints:       1000,
	}

	return &AnomalyDetector{
		kubeClient:    kubeClient,
		metricsClient: metricsClient,
		timeSeries:    make(map[string]*TimeSeriesData),
		models:        make(map[string]*StatisticalModel),
		config:        config,
		anomalyChan:   make(chan Anomaly, 100),
		stopChan:      make(chan struct{}),
	}
}

// Start begins the anomaly detection process
func (ad *AnomalyDetector) Start(ctx context.Context) error {
	log.Println("Starting anomaly detector...")
	
	// Start metric collection
	go ad.collectMetrics(ctx)
	
	// Start anomaly detection
	go ad.detectAnomalies(ctx)
	
	// Start model updates
	go ad.updateModels(ctx)
	
	return nil
}

// Stop stops the anomaly detection process
func (ad *AnomalyDetector) Stop() {
	log.Println("Stopping anomaly detector...")
	close(ad.stopChan)
}

// GetAnomalyChan returns the channel for receiving anomalies
func (ad *AnomalyDetector) GetAnomalyChan() <-chan Anomaly {
	return ad.anomalyChan
}

// collectMetrics collects metrics from Kubernetes
func (ad *AnomalyDetector) collectMetrics(ctx context.Context) {
	ticker := time.NewTicker(ad.config.SampleInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ad.stopChan:
			return
		case <-ticker.C:
			ad.collectPodMetrics(ctx)
			ad.collectNodeMetrics(ctx)
		}
	}
}

// collectPodMetrics collects pod-level metrics
func (ad *AnomalyDetector) collectPodMetrics(ctx context.Context) {
	if ad.metricsClient == nil {
		return
	}

	podMetrics, err := ad.metricsClient.MetricsV1beta1().PodMetricses("").List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Printf("Failed to get pod metrics: %v", err)
		return
	}

	timestamp := time.Now()
	
	for _, podMetric := range podMetrics.Items {
		namespace := podMetric.Namespace
		podName := podMetric.Name
		
		for _, container := range podMetric.Containers {
			// CPU metrics
			if cpu := container.Usage.Cpu(); cpu != nil {
				cpuValue := float64(cpu.MilliValue()) / 1000.0 // Convert to cores
				labels := map[string]string{
					"namespace": namespace,
					"pod":       podName,
					"container": container.Name,
					"metric":    "cpu",
				}
				
				key := fmt.Sprintf("pod_%s_%s_%s_cpu", namespace, podName, container.Name)
				ad.addMetricPoint(key, MetricPoint{
					Timestamp: timestamp,
					Value:     cpuValue,
					Labels:    labels,
				})
			}
			
			// Memory metrics
			if memory := container.Usage.Memory(); memory != nil {
				memoryValue := float64(memory.Value()) / (1024 * 1024 * 1024) // Convert to GB
				labels := map[string]string{
					"namespace": namespace,
					"pod":       podName,
					"container": container.Name,
					"metric":    "memory",
				}
				
				key := fmt.Sprintf("pod_%s_%s_%s_memory", namespace, podName, container.Name)
				ad.addMetricPoint(key, MetricPoint{
					Timestamp: timestamp,
					Value:     memoryValue,
					Labels:    labels,
				})
			}
		}
	}
}

// collectNodeMetrics collects node-level metrics
func (ad *AnomalyDetector) collectNodeMetrics(ctx context.Context) {
	if ad.metricsClient == nil {
		return
	}

	nodeMetrics, err := ad.metricsClient.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Printf("Failed to get node metrics: %v", err)
		return
	}

	timestamp := time.Now()
	
	for _, nodeMetric := range nodeMetrics.Items {
		nodeName := nodeMetric.Name
		
		// CPU metrics
		if cpu := nodeMetric.Usage.Cpu(); cpu != nil {
			cpuValue := float64(cpu.MilliValue()) / 1000.0
			labels := map[string]string{
				"node":   nodeName,
				"metric": "cpu",
			}
			
			key := fmt.Sprintf("node_%s_cpu", nodeName)
			ad.addMetricPoint(key, MetricPoint{
				Timestamp: timestamp,
				Value:     cpuValue,
				Labels:    labels,
			})
		}
		
		// Memory metrics
		if memory := nodeMetric.Usage.Memory(); memory != nil {
			memoryValue := float64(memory.Value()) / (1024 * 1024 * 1024)
			labels := map[string]string{
				"node":   nodeName,
				"metric": "memory",
			}
			
			key := fmt.Sprintf("node_%s_memory", nodeName)
			ad.addMetricPoint(key, MetricPoint{
				Timestamp: timestamp,
				Value:     memoryValue,
				Labels:    labels,
			})
		}
	}
}

// addMetricPoint adds a metric point to the time series
func (ad *AnomalyDetector) addMetricPoint(key string, point MetricPoint) {
	ad.mu.Lock()
	defer ad.mu.Unlock()
	
	if _, exists := ad.timeSeries[key]; !exists {
		ad.timeSeries[key] = &TimeSeriesData{
			Points: make([]MetricPoint, 0),
		}
	}
	
	ts := ad.timeSeries[key]
	ts.mu.Lock()
	defer ts.mu.Unlock()
	
	ts.Points = append(ts.Points, point)
	
	// Limit the number of data points
	if len(ts.Points) > ad.config.MaxDataPoints {
		ts.Points = ts.Points[len(ts.Points)-ad.config.MaxDataPoints:]
	}
}

// detectAnomalies performs anomaly detection on collected metrics
func (ad *AnomalyDetector) detectAnomalies(ctx context.Context) {
	ticker := time.NewTicker(ad.config.SampleInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ad.stopChan:
			return
		case <-ticker.C:
			ad.runAnomalyDetection()
		}
	}
}

// runAnomalyDetection runs anomaly detection algorithms
func (ad *AnomalyDetector) runAnomalyDetection() {
	ad.mu.RLock()
	defer ad.mu.RUnlock()
	
	for key, ts := range ad.timeSeries {
		ts.mu.RLock()
		if len(ts.Points) < ad.config.MinSamples {
			ts.mu.RUnlock()
			continue
		}
		
		// Get recent points within the window
		windowStart := time.Now().Add(-ad.config.WindowSize)
		var recentPoints []MetricPoint
		
		for _, point := range ts.Points {
			if point.Timestamp.After(windowStart) {
				recentPoints = append(recentPoints, point)
			}
		}
		ts.mu.RUnlock()
		
		if len(recentPoints) < ad.config.MinSamples {
			continue
		}
		
		// Detect anomalies using statistical methods
		anomalies := ad.detectStatisticalAnomalies(key, recentPoints)
		
		// Send detected anomalies
		for _, anomaly := range anomalies {
			select {
			case ad.anomalyChan <- anomaly:
			default:
				log.Println("Anomaly channel full, dropping anomaly")
			}
		}
	}
}

// detectStatisticalAnomalies detects anomalies using statistical methods
func (ad *AnomalyDetector) detectStatisticalAnomalies(key string, points []MetricPoint) []Anomaly {
	var anomalies []Anomaly
	
	if len(points) < ad.config.MinSamples {
		return anomalies
	}
	
	// Calculate statistics
	values := make([]float64, len(points))
	for i, point := range points {
		values[i] = point.Value
	}
	
	mean := calculateMean(values)
	stdDev := calculateStdDev(values, mean)
	
	// Update or create model
	ad.updateModel(key, mean, stdDev, len(values))
	
	// Detect anomalies in recent points
	threshold := ad.config.ThresholdFactor * stdDev
	
	for _, point := range points[len(points)-5:] { // Check last 5 points
		deviation := math.Abs(point.Value - mean)
		
		if deviation > threshold && stdDev > 0 {
			severity := ad.calculateSeverity(deviation, threshold)
			confidence := math.Min(deviation/threshold, 1.0)
			
			anomaly := Anomaly{
				ID:          fmt.Sprintf("anomaly_%d", time.Now().UnixNano()),
				Type:        "statistical",
				Severity:    severity,
				Resource:    ad.extractResource(key),
				Namespace:   point.Labels["namespace"],
				Pod:         point.Labels["pod"],
				Metric:      point.Labels["metric"],
				Value:       point.Value,
				Expected:    mean,
				Deviation:   deviation,
				Confidence:  confidence,
				Timestamp:   point.Timestamp,
				Description: ad.generateDescription(point, mean, deviation),
				Labels:      point.Labels,
			}
			
			anomalies = append(anomalies, anomaly)
		}
	}
	
	return anomalies
}

// updateModels periodically updates statistical models
func (ad *AnomalyDetector) updateModels(ctx context.Context) {
	ticker := time.NewTicker(ad.config.ModelUpdateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ad.stopChan:
			return
		case <-ticker.C:
			ad.updateAllModels()
		}
	}
}

// updateAllModels updates all statistical models
func (ad *AnomalyDetector) updateAllModels() {
	ad.mu.RLock()
	defer ad.mu.RUnlock()
	
	for key, ts := range ad.timeSeries {
		ts.mu.RLock()
		if len(ts.Points) >= ad.config.MinSamples {
			values := make([]float64, len(ts.Points))
			for i, point := range ts.Points {
				values[i] = point.Value
			}
			
			mean := calculateMean(values)
			stdDev := calculateStdDev(values, mean)
			
			ad.updateModel(key, mean, stdDev, len(values))
		}
		ts.mu.RUnlock()
	}
}

// updateModel updates a statistical model
func (ad *AnomalyDetector) updateModel(key string, mean, stdDev float64, sampleSize int) {
	if _, exists := ad.models[key]; !exists {
		ad.models[key] = &StatisticalModel{}
	}
	
	model := ad.models[key]
	model.Mean = mean
	model.StdDev = stdDev
	model.Threshold = ad.config.ThresholdFactor * stdDev
	model.SampleSize = sampleSize
	model.LastUpdate = time.Now()
}

// Helper functions

func calculateMean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func calculateStdDev(values []float64, mean float64) float64 {
	if len(values) <= 1 {
		return 0
	}
	
	sumSquares := 0.0
	for _, v := range values {
		diff := v - mean
		sumSquares += diff * diff
	}
	
	variance := sumSquares / float64(len(values)-1)
	return math.Sqrt(variance)
}

func (ad *AnomalyDetector) calculateSeverity(deviation, threshold float64) string {
	ratio := deviation / threshold
	
	if ratio >= 3.0 {
		return "critical"
	} else if ratio >= 2.0 {
		return "high"
	} else if ratio >= 1.5 {
		return "medium"
	}
	return "low"
}

func (ad *AnomalyDetector) extractResource(key string) string {
	// Extract resource type from key (e.g., "pod_default_nginx_cpu" -> "pod")
	parts := []string{}
	for _, part := range []string{"pod", "node", "service", "deployment"} {
		if len(key) > len(part) && key[:len(part)] == part {
			parts = append(parts, part)
		}
	}
	
	if len(parts) > 0 {
		return parts[0]
	}
	return "unknown"
}

func (ad *AnomalyDetector) generateDescription(point MetricPoint, expected, deviation float64) string {
	metricType := point.Labels["metric"]
	resource := point.Labels["pod"]
	if resource == "" {
		resource = point.Labels["node"]
	}
	
	return fmt.Sprintf("%s usage anomaly detected for %s: %.2f (expected: %.2f, deviation: %.2f)",
		metricType, resource, point.Value, expected, deviation)
}

// GetAnomalies returns recent anomalies
func (ad *AnomalyDetector) GetAnomalies(since time.Time) []Anomaly {
	// This would typically be stored in a database
	// For now, return empty slice as this is a streaming system
	return []Anomaly{}
}

// GetModels returns current statistical models
func (ad *AnomalyDetector) GetModels() map[string]*StatisticalModel {
	ad.mu.RLock()
	defer ad.mu.RUnlock()
	
	models := make(map[string]*StatisticalModel)
	for key, model := range ad.models {
		modelCopy := *model
		models[key] = &modelCopy
	}
	
	return models
}

// GetTimeSeries returns time series data for a specific key
func (ad *AnomalyDetector) GetTimeSeries(key string, since time.Time) []MetricPoint {
	ad.mu.RLock()
	defer ad.mu.RUnlock()
	
	ts, exists := ad.timeSeries[key]
	if !exists {
		return []MetricPoint{}
	}
	
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	
	var points []MetricPoint
	for _, point := range ts.Points {
		if point.Timestamp.After(since) {
			points = append(points, point)
		}
	}
	
	return points
}