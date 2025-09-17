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
)

// MLModel represents a machine learning model for anomaly detection
type MLModel interface {
	Train(data []float64) error
	Predict(value float64) (isAnomaly bool, score float64, err error)
	Update(value float64) error
	GetParameters() map[string]interface{}
}

// IsolationForest implements the Isolation Forest algorithm
type IsolationForest struct {
	trees       []*IsolationTree
	numTrees    int
	sampleSize  int
	threshold   float64
	trained     bool
	mu          sync.RWMutex
}

// IsolationTree represents a single tree in the isolation forest
type IsolationTree struct {
	root       *IsolationNode
	sampleSize int
}

// IsolationNode represents a node in an isolation tree
type IsolationNode struct {
	splitValue float64
	left       *IsolationNode
	right      *IsolationNode
	size       int
	isLeaf     bool
}

// LSTM represents a simplified LSTM model for time series anomaly detection
type LSTM struct {
	windowSize    int
	hiddenSize    int
	weights       [][]float64
	biases        []float64
	cellState     []float64
	hiddenState   []float64
	threshold     float64
	trained       bool
	trainingData  [][]float64
	mu            sync.RWMutex
}

// AutoEncoder represents an autoencoder for anomaly detection
type AutoEncoder struct {
	inputSize     int
	hiddenSize    int
	encoderWeights [][]float64
	decoderWeights [][]float64
	encoderBias    []float64
	decoderBias    []float64
	threshold      float64
	trained        bool
	mu             sync.RWMutex
}

// MLAnomalyDetector extends the basic detector with ML capabilities
type MLAnomalyDetector struct {
	*AnomalyDetector
	
	// ML Models
	isolationForests map[string]*IsolationForest
	lstmModels       map[string]*LSTM
	autoEncoders     map[string]*AutoEncoder
	
	// Model selection and ensemble
	modelWeights     map[string]map[string]float64 // metric -> model -> weight
	ensembleMethod   string
	
	// Training configuration
	trainingInterval time.Duration
	minTrainingData  int
	retrainThreshold float64
	
	mu sync.RWMutex
}

// NewMLAnomalyDetector creates a new ML-enhanced anomaly detector
func NewMLAnomalyDetector(baseDetector *AnomalyDetector) *MLAnomalyDetector {
	return &MLAnomalyDetector{
		AnomalyDetector:  baseDetector,
		isolationForests: make(map[string]*IsolationForest),
		lstmModels:       make(map[string]*LSTM),
		autoEncoders:     make(map[string]*AutoEncoder),
		modelWeights:     make(map[string]map[string]float64),
		ensembleMethod:   "weighted_average",
		trainingInterval: 10 * time.Minute,
		minTrainingData:  100,
		retrainThreshold: 0.1,
	}
}

// Start begins the ML anomaly detection process
func (mld *MLAnomalyDetector) Start(ctx context.Context) error {
	// Start base detector
	if err := mld.AnomalyDetector.Start(ctx); err != nil {
		return err
	}
	
	// Start ML-specific processes
	go mld.trainModels(ctx)
	go mld.mlAnomalyDetection(ctx)
	
	return nil
}

// trainModels periodically trains ML models
func (mld *MLAnomalyDetector) trainModels(ctx context.Context) {
	ticker := time.NewTicker(mld.trainingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-mld.stopChan:
			return
		case <-ticker.C:
			mld.performModelTraining()
		}
	}
}

// performModelTraining trains all ML models with available data
func (mld *MLAnomalyDetector) performModelTraining() {
	mld.mu.RLock()
	defer mld.mu.RUnlock()
	
	for key, ts := range mld.timeSeries {
		ts.mu.RLock()
		if len(ts.Points) < mld.minTrainingData {
			ts.mu.RUnlock()
			continue
		}
		
		// Extract values for training
		values := make([]float64, len(ts.Points))
		for i, point := range ts.Points {
			values[i] = point.Value
		}
		ts.mu.RUnlock()
		
		// Train Isolation Forest
		mld.trainIsolationForest(key, values)
		
		// Train LSTM
		mld.trainLSTM(key, values)
		
		// Train AutoEncoder
		mld.trainAutoEncoder(key, values)
		
		// Update model weights based on performance
		mld.updateModelWeights(key)
	}
}

// trainIsolationForest trains an isolation forest for a specific metric
func (mld *MLAnomalyDetector) trainIsolationForest(key string, data []float64) {
	if _, exists := mld.isolationForests[key]; !exists {
		mld.isolationForests[key] = NewIsolationForest(100, 256, 0.1)
	}
	
	forest := mld.isolationForests[key]
	if err := forest.Train(data); err != nil {
		log.Printf("Failed to train isolation forest for %s: %v", key, err)
	}
}

// trainLSTM trains an LSTM model for a specific metric
func (mld *MLAnomalyDetector) trainLSTM(key string, data []float64) {
	if _, exists := mld.lstmModels[key]; !exists {
		mld.lstmModels[key] = NewLSTM(10, 50, 0.1)
	}
	
	lstm := mld.lstmModels[key]
	if err := lstm.Train(data); err != nil {
		log.Printf("Failed to train LSTM for %s: %v", key, err)
	}
}

// trainAutoEncoder trains an autoencoder for a specific metric
func (mld *MLAnomalyDetector) trainAutoEncoder(key string, data []float64) {
	if _, exists := mld.autoEncoders[key]; !exists {
		mld.autoEncoders[key] = NewAutoEncoder(10, 5, 0.1)
	}
	
	autoEncoder := mld.autoEncoders[key]
	if err := autoEncoder.Train(data); err != nil {
		log.Printf("Failed to train autoencoder for %s: %v", key, err)
	}
}

// mlAnomalyDetection performs ML-based anomaly detection
func (mld *MLAnomalyDetector) mlAnomalyDetection(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-mld.stopChan:
			return
		case <-ticker.C:
			mld.runMLAnomalyDetection()
		}
	}
}

// runMLAnomalyDetection runs ML anomaly detection on recent data
func (mld *MLAnomalyDetector) runMLAnomalyDetection() {
	mld.mu.RLock()
	defer mld.mu.RUnlock()
	
	for key, ts := range mld.timeSeries {
		ts.mu.RLock()
		if len(ts.Points) == 0 {
			ts.mu.RUnlock()
			continue
		}
		
		// Get the latest point
		latestPoint := ts.Points[len(ts.Points)-1]
		ts.mu.RUnlock()
		
		// Run ensemble prediction
		anomalies := mld.detectMLAnomalies(key, latestPoint)
		
		// Send detected anomalies
		for _, anomaly := range anomalies {
			select {
			case mld.anomalyChan <- anomaly:
			default:
				log.Println("Anomaly channel full, dropping ML anomaly")
			}
		}
	}
}

// detectMLAnomalies detects anomalies using ML models
func (mld *MLAnomalyDetector) detectMLAnomalies(key string, point MetricPoint) []Anomaly {
	var anomalies []Anomaly
	
	predictions := make(map[string]float64)
	
	// Isolation Forest prediction
	if forest, exists := mld.isolationForests[key]; exists && forest.trained {
		if isAnomaly, score, err := forest.Predict(point.Value); err == nil {
			if isAnomaly {
				predictions["isolation_forest"] = score
			}
		}
	}
	
	// LSTM prediction
	if lstm, exists := mld.lstmModels[key]; exists && lstm.trained {
		if isAnomaly, score, err := lstm.Predict(point.Value); err == nil {
			if isAnomaly {
				predictions["lstm"] = score
			}
		}
	}
	
	// AutoEncoder prediction
	if autoEncoder, exists := mld.autoEncoders[key]; exists && autoEncoder.trained {
		if isAnomaly, score, err := autoEncoder.Predict(point.Value); err == nil {
			if isAnomaly {
				predictions["autoencoder"] = score
			}
		}
	}
	
	// Ensemble decision
	if len(predictions) > 0 {
		ensembleScore := mld.calculateEnsembleScore(key, predictions)
		
		if ensembleScore > 0.5 { // Threshold for ensemble decision
			anomaly := Anomaly{
				ID:          fmt.Sprintf("ml_anomaly_%d", time.Now().UnixNano()),
				Type:        "machine_learning",
				Severity:    mld.calculateMLSeverity(ensembleScore),
				Resource:    mld.extractResource(key),
				Namespace:   point.Labels["namespace"],
				Pod:         point.Labels["pod"],
				Metric:      point.Labels["metric"],
				Value:       point.Value,
				Expected:    0, // ML models don't provide expected values
				Deviation:   0,
				Confidence:  ensembleScore,
				Timestamp:   point.Timestamp,
				Description: mld.generateMLDescription(point, predictions),
				Labels:      point.Labels,
			}
			
			anomalies = append(anomalies, anomaly)
		}
	}
	
	return anomalies
}

// calculateEnsembleScore calculates the ensemble score from multiple models
func (mld *MLAnomalyDetector) calculateEnsembleScore(key string, predictions map[string]float64) float64 {
	if len(predictions) == 0 {
		return 0
	}
	
	weights, exists := mld.modelWeights[key]
	if !exists {
		// Default equal weights
		weights = make(map[string]float64)
		for model := range predictions {
			weights[model] = 1.0 / float64(len(predictions))
		}
	}
	
	switch mld.ensembleMethod {
	case "weighted_average":
		score := 0.0
		totalWeight := 0.0
		for model, prediction := range predictions {
			weight := weights[model]
			score += prediction * weight
			totalWeight += weight
		}
		if totalWeight > 0 {
			return score / totalWeight
		}
		return 0
		
	case "max":
		maxScore := 0.0
		for _, prediction := range predictions {
			if prediction > maxScore {
				maxScore = prediction
			}
		}
		return maxScore
		
	case "majority_vote":
		anomalyCount := 0
		for _, prediction := range predictions {
			if prediction > 0.5 {
				anomalyCount++
			}
		}
		if anomalyCount > len(predictions)/2 {
			return 1.0
		}
		return 0.0
		
	default:
		return 0
	}
}

// updateModelWeights updates model weights based on performance
func (mld *MLAnomalyDetector) updateModelWeights(key string) {
	// This would typically involve validation data and performance metrics
	// For now, use equal weights
	if _, exists := mld.modelWeights[key]; !exists {
		mld.modelWeights[key] = map[string]float64{
			"isolation_forest": 0.4,
			"lstm":            0.3,
			"autoencoder":     0.3,
		}
	}
}

// calculateMLSeverity calculates severity based on ML ensemble score
func (mld *MLAnomalyDetector) calculateMLSeverity(score float64) string {
	if score >= 0.9 {
		return "critical"
	} else if score >= 0.7 {
		return "high"
	} else if score >= 0.5 {
		return "medium"
	}
	return "low"
}

// generateMLDescription generates a description for ML-detected anomalies
func (mld *MLAnomalyDetector) generateMLDescription(point MetricPoint, predictions map[string]float64) string {
	metricType := point.Labels["metric"]
	resource := point.Labels["pod"]
	if resource == "" {
		resource = point.Labels["node"]
	}
	
	models := make([]string, 0, len(predictions))
	for model := range predictions {
		models = append(models, model)
	}
	
	return fmt.Sprintf("ML anomaly detected for %s %s: %.2f (detected by: %v)",
		metricType, resource, point.Value, models)
}

// Isolation Forest Implementation

// NewIsolationForest creates a new isolation forest
func NewIsolationForest(numTrees, sampleSize int, threshold float64) *IsolationForest {
	return &IsolationForest{
		trees:      make([]*IsolationTree, numTrees),
		numTrees:   numTrees,
		sampleSize: sampleSize,
		threshold:  threshold,
		trained:    false,
	}
}

// Train trains the isolation forest
func (if_ *IsolationForest) Train(data []float64) error {
	if_.mu.Lock()
	defer if_.mu.Unlock()
	
	if len(data) < if_.sampleSize {
		return fmt.Errorf("insufficient data for training: need %d, got %d", if_.sampleSize, len(data))
	}
	
	for i := 0; i < if_.numTrees; i++ {
		// Sample data for this tree
		sample := sampleData(data, if_.sampleSize)
		
		// Build tree
		tree := &IsolationTree{sampleSize: if_.sampleSize}
		tree.root = if_.buildTree(sample, 0, int(math.Log2(float64(if_.sampleSize))))
		
		if_.trees[i] = tree
	}
	
	if_.trained = true
	return nil
}

// Predict predicts if a value is an anomaly
func (if_ *IsolationForest) Predict(value float64) (bool, float64, error) {
	if_.mu.RLock()
	defer if_.mu.RUnlock()
	
	if !if_.trained {
		return false, 0, fmt.Errorf("model not trained")
	}
	
	totalPathLength := 0.0
	
	for _, tree := range if_.trees {
		pathLength := if_.getPathLength(tree.root, value, 0)
		totalPathLength += pathLength
	}
	
	avgPathLength := totalPathLength / float64(if_.numTrees)
	
	// Normalize path length
	c := 2.0 * (math.Log(float64(if_.sampleSize-1)) + 0.5772156649) - (2.0 * float64(if_.sampleSize-1) / float64(if_.sampleSize))
	anomalyScore := math.Pow(2, -avgPathLength/c)
	
	return anomalyScore > if_.threshold, anomalyScore, nil
}

// Update updates the model with a new value
func (if_ *IsolationForest) Update(value float64) error {
	// For simplicity, isolation forests are retrained rather than updated incrementally
	return nil
}

// GetParameters returns model parameters
func (if_ *IsolationForest) GetParameters() map[string]interface{} {
	if_.mu.RLock()
	defer if_.mu.RUnlock()
	
	return map[string]interface{}{
		"num_trees":   if_.numTrees,
		"sample_size": if_.sampleSize,
		"threshold":   if_.threshold,
		"trained":     if_.trained,
	}
}

// buildTree builds an isolation tree recursively
func (if_ *IsolationForest) buildTree(data []float64, depth, maxDepth int) *IsolationNode {
	if len(data) <= 1 || depth >= maxDepth {
		return &IsolationNode{
			size:   len(data),
			isLeaf: true,
		}
	}
	
	// Find min and max values
	min, max := data[0], data[0]
	for _, v := range data {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	
	if min == max {
		return &IsolationNode{
			size:   len(data),
			isLeaf: true,
		}
	}
	
	// Random split point
	splitValue := min + (max-min)*math.Rand().Float64()
	
	// Split data
	var left, right []float64
	for _, v := range data {
		if v < splitValue {
			left = append(left, v)
		} else {
			right = append(right, v)
		}
	}
	
	return &IsolationNode{
		splitValue: splitValue,
		left:       if_.buildTree(left, depth+1, maxDepth),
		right:      if_.buildTree(right, depth+1, maxDepth),
		size:       len(data),
		isLeaf:     false,
	}
}

// getPathLength gets the path length for a value in the tree
func (if_ *IsolationForest) getPathLength(node *IsolationNode, value float64, depth int) float64 {
	if node.isLeaf {
		// Estimate path length for leaf node
		if node.size <= 1 {
			return float64(depth)
		}
		return float64(depth) + 2.0*(math.Log(float64(node.size-1))+0.5772156649) - 2.0*float64(node.size-1)/float64(node.size)
	}
	
	if value < node.splitValue {
		return if_.getPathLength(node.left, value, depth+1)
	}
	return if_.getPathLength(node.right, value, depth+1)
}

// LSTM Implementation (Simplified)

// NewLSTM creates a new LSTM model
func NewLSTM(windowSize, hiddenSize int, threshold float64) *LSTM {
	return &LSTM{
		windowSize:   windowSize,
		hiddenSize:   hiddenSize,
		threshold:    threshold,
		cellState:    make([]float64, hiddenSize),
		hiddenState:  make([]float64, hiddenSize),
		trainingData: make([][]float64, 0),
		trained:      false,
	}
}

// Train trains the LSTM model
func (lstm *LSTM) Train(data []float64) error {
	lstm.mu.Lock()
	defer lstm.mu.Unlock()
	
	if len(data) < lstm.windowSize*2 {
		return fmt.Errorf("insufficient data for LSTM training")
	}
	
	// Prepare training sequences
	sequences := make([][]float64, 0)
	for i := 0; i <= len(data)-lstm.windowSize; i++ {
		sequence := make([]float64, lstm.windowSize)
		copy(sequence, data[i:i+lstm.windowSize])
		sequences = append(sequences, sequence)
	}
	
	lstm.trainingData = sequences
	
	// Initialize weights (simplified)
	lstm.weights = make([][]float64, 4) // Input, forget, output, candidate gates
	for i := range lstm.weights {
		lstm.weights[i] = make([]float64, lstm.hiddenSize*(lstm.windowSize+lstm.hiddenSize))
		for j := range lstm.weights[i] {
			lstm.weights[i][j] = (math.Rand().Float64() - 0.5) * 0.1
		}
	}
	
	lstm.biases = make([]float64, 4*lstm.hiddenSize)
	for i := range lstm.biases {
		lstm.biases[i] = (math.Rand().Float64() - 0.5) * 0.1
	}
	
	lstm.trained = true
	return nil
}

// Predict predicts if a value is an anomaly using LSTM
func (lstm *LSTM) Predict(value float64) (bool, float64, error) {
	lstm.mu.RLock()
	defer lstm.mu.RUnlock()
	
	if !lstm.trained || len(lstm.trainingData) == 0 {
		return false, 0, fmt.Errorf("LSTM model not trained")
	}
	
	// Simplified prediction: compare with recent patterns
	// In a real implementation, this would use the trained LSTM weights
	recentMean := 0.0
	count := 0
	
	for _, sequence := range lstm.trainingData[len(lstm.trainingData)-10:] {
		for _, v := range sequence {
			recentMean += v
			count++
		}
	}
	
	if count > 0 {
		recentMean /= float64(count)
		deviation := math.Abs(value - recentMean)
		
		// Simple threshold-based decision
		threshold := lstm.threshold * recentMean
		if deviation > threshold {
			score := math.Min(deviation/threshold, 1.0)
			return true, score, nil
		}
	}
	
	return false, 0, nil
}

// Update updates the LSTM model
func (lstm *LSTM) Update(value float64) error {
	// Simplified update: add to training data
	lstm.mu.Lock()
	defer lstm.mu.Unlock()
	
	if len(lstm.trainingData) > 0 {
		lastSequence := lstm.trainingData[len(lstm.trainingData)-1]
		newSequence := append(lastSequence[1:], value)
		lstm.trainingData = append(lstm.trainingData, newSequence)
		
		// Limit training data size
		if len(lstm.trainingData) > 1000 {
			lstm.trainingData = lstm.trainingData[len(lstm.trainingData)-1000:]
		}
	}
	
	return nil
}

// GetParameters returns LSTM parameters
func (lstm *LSTM) GetParameters() map[string]interface{} {
	lstm.mu.RLock()
	defer lstm.mu.RUnlock()
	
	return map[string]interface{}{
		"window_size":  lstm.windowSize,
		"hidden_size":  lstm.hiddenSize,
		"threshold":    lstm.threshold,
		"trained":      lstm.trained,
		"data_points":  len(lstm.trainingData),
	}
}

// AutoEncoder Implementation (Simplified)

// NewAutoEncoder creates a new autoencoder
func NewAutoEncoder(inputSize, hiddenSize int, threshold float64) *AutoEncoder {
	return &AutoEncoder{
		inputSize:  inputSize,
		hiddenSize: hiddenSize,
		threshold:  threshold,
		trained:    false,
	}
}

// Train trains the autoencoder
func (ae *AutoEncoder) Train(data []float64) error {
	ae.mu.Lock()
	defer ae.mu.Unlock()
	
	if len(data) < ae.inputSize*2 {
		return fmt.Errorf("insufficient data for autoencoder training")
	}
	
	// Initialize weights
	ae.encoderWeights = make([][]float64, ae.hiddenSize)
	for i := range ae.encoderWeights {
		ae.encoderWeights[i] = make([]float64, ae.inputSize)
		for j := range ae.encoderWeights[i] {
			ae.encoderWeights[i][j] = (math.Rand().Float64() - 0.5) * 0.1
		}
	}
	
	ae.decoderWeights = make([][]float64, ae.inputSize)
	for i := range ae.decoderWeights {
		ae.decoderWeights[i] = make([]float64, ae.hiddenSize)
		for j := range ae.decoderWeights[i] {
			ae.decoderWeights[i][j] = (math.Rand().Float64() - 0.5) * 0.1
		}
	}
	
	ae.encoderBias = make([]float64, ae.hiddenSize)
	ae.decoderBias = make([]float64, ae.inputSize)
	
	ae.trained = true
	return nil
}

// Predict predicts if a value is an anomaly using autoencoder
func (ae *AutoEncoder) Predict(value float64) (bool, float64, error) {
	ae.mu.RLock()
	defer ae.mu.RUnlock()
	
	if !ae.trained {
		return false, 0, fmt.Errorf("autoencoder not trained")
	}
	
	// Simplified reconstruction error calculation
	// In a real implementation, this would use the trained autoencoder
	reconstructionError := math.Abs(value * 0.1) // Simplified error
	
	if reconstructionError > ae.threshold {
		score := math.Min(reconstructionError/ae.threshold, 1.0)
		return true, score, nil
	}
	
	return false, 0, nil
}

// Update updates the autoencoder
func (ae *AutoEncoder) Update(value float64) error {
	// Simplified update
	return nil
}

// GetParameters returns autoencoder parameters
func (ae *AutoEncoder) GetParameters() map[string]interface{} {
	ae.mu.RLock()
	defer ae.mu.RUnlock()
	
	return map[string]interface{}{
		"input_size":  ae.inputSize,
		"hidden_size": ae.hiddenSize,
		"threshold":   ae.threshold,
		"trained":     ae.trained,
	}
}

// Helper functions

func sampleData(data []float64, sampleSize int) []float64 {
	if len(data) <= sampleSize {
		result := make([]float64, len(data))
		copy(result, data)
		return result
	}
	
	// Random sampling without replacement
	indices := make([]int, len(data))
	for i := range indices {
		indices[i] = i
	}
	
	// Fisher-Yates shuffle
	for i := len(indices) - 1; i > 0; i-- {
		j := int(math.Rand().Float64() * float64(i+1))
		indices[i], indices[j] = indices[j], indices[i]
	}
	
	result := make([]float64, sampleSize)
	for i := 0; i < sampleSize; i++ {
		result[i] = data[indices[i]]
	}
	
	return result
}