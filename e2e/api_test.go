package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

var (
	baseURL       = getEnv("BASE_URL", "http://localhost/api/v1")
	adminEmail    = getEnv("ADMIN_EMAIL", "admin@example.com")
	adminPassword = getEnv("ADMIN_PASSWORD", "qwerty1234")
)

var experimenterEmail string
var approverEmail string
var viewerEmail string
var experimenterID uuid.UUID
var approverID uuid.UUID

var flagKey string
var experimentID uuid.UUID

var purchaseMetricName string
var frontendErrorMetricName string
var purchaseMetricID uuid.UUID
var frontendErrorMetricID uuid.UUID

var adminToken string

var decisionID string

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

func login(t *testing.T, email, password string) string {
	payload := map[string]string{
		"email":    email,
		"password": password,
	}

	b, _ := json.Marshal(payload)

	resp, err := http.Post(baseURL+"/auth/login", "application/json", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var res struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	if res.Token == "" {
		t.Fatal("expected non-empty token")
	}

	return res.Token
}

func TestE2E_MainFlow(t *testing.T) {
	adminToken = login(t, adminEmail, adminPassword)

	flagKey = fmt.Sprintf("test_flag_%d", rand.Intn(1_000_000))
	experimenterEmail = fmt.Sprintf("expr_%d@example.com", rand.Intn(1_000_000))
	approverEmail = fmt.Sprintf("appr_%d@example.com", rand.Intn(1_000_000))
	viewerEmail = fmt.Sprintf("viewer_%d@example.com", rand.Intn(1_000_000))

	purchaseMetricName = fmt.Sprintf("revenue_%d", rand.Intn(1_000_000))
	frontendErrorMetricName = fmt.Sprintf("frontend_error_%d", rand.Intn(1_000_000))

	createExperimenter(t)
	createExperimenterAlreadyExists(t)
	createApprover(t)
	createViewer(t)
	bindApproverToExperimenter(t)

	createFlag(t)
	createFlagAlreadyExists(t)

	createPurchaseEventTypeAndMetric(t)
	createFrontendErrorEventTypeAndMetric(t)

	createExperiment(t)
	createExperimentUnexistentFlagKey(t)

	sendExperimentToReview(t)

	cantStartNotApproved(t)

	experimenterCantApprove(t)
	experimenterCantReject(t)

	viewerCantApprove(t)
	viewerCantReject(t)

	approveExperiment(t)

	cantFinishNotRunning(t)

	approverCantStart(t)
	viewerCantStart(t)

	startExperiment(t)

	cantStartAfterStart(t)

	cantApproveRunning(t)

	cantRejectRunning(t)

	cantSendToReviewRunning(t)

	t.Log("waiting for config update")
	time.Sleep(10 * time.Second) // ждем пока конфиг обновится в движке
	decide(t)
	exposure(t)
	generateTraffic(t)
}

type CreateUserResponse struct {
	ID uuid.UUID `json:"id"`
}

func createExperimenter(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"email":    experimenterEmail,
		"password": "password123",
		"role":     "EXPERIMENTER",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/users", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}

	var res CreateUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	if res.ID == uuid.Nil {
		t.Fatal("expected non-empty user ID")
	}

	experimenterID = res.ID
}

func createExperimenterAlreadyExists(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"email":    experimenterEmail,
		"password": "password123",
		"role":     "EXPERIMENTER",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/users", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", resp.StatusCode)
	}
}

func createApprover(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"email":    approverEmail,
		"password": "password123",
		"role":     "APPROVER",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/users", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}

	var res CreateUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	if res.ID == uuid.Nil {
		t.Fatal("expected non-empty user ID")
	}

	approverID = res.ID
}

func createViewer(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"email":    viewerEmail,
		"password": "password123",
		"role":     "VIEWER",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/users", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}

	var res CreateUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	if res.ID == uuid.Nil {
		t.Fatal("expected non-empty user ID")
	}
}

func bindApproverToExperimenter(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"approverId": approverID.String(),
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experimenters/%s/approvers", baseURL, experimenterID.String()), bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
}

func createFlag(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"key":          flagKey,
		"defaultValue": "testingdefault",
		"valueType":    "string",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/flags", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
}

func createFlagAlreadyExists(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"key":          flagKey,
		"defaultValue": "testingdefault",
		"valueType":    "string",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/flags", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", resp.StatusCode)
	}
}

type CreateMetricResponse struct {
	ID uuid.UUID `json:"id"`
}

func createPurchaseEventTypeAndMetric(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"name":        "purchase",
		"description": "smth",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/events/types", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected status 201 or 409, got %d", resp.StatusCode)
	}

	payload = map[string]any{
		"name":        "Выручка",
		"description": "smth",
		"type":        "continuous",
		"key":         purchaseMetricName,
		"eventName":   "purchase",
	}

	b, _ = json.Marshal(payload)

	req, err = http.NewRequest(http.MethodPost, baseURL+"/metrics", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}

	var res CreateMetricResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	if res.ID == uuid.Nil {
		t.Fatal("expected non-empty metric id")
	}

	purchaseMetricID = res.ID
}

func createFrontendErrorEventTypeAndMetric(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"name":        "frontend_error",
		"description": "ошибка на фронте",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/events/types", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected status 201 or 409, got %d", resp.StatusCode)
	}

	payload = map[string]any{
		"name":        "Ошибки на фронте",
		"description": "smth",
		"type":        "binomial",
		"key":         frontendErrorMetricName,
		"eventName":   "frontend_error",
	}

	b, _ = json.Marshal(payload)

	req, err = http.NewRequest(http.MethodPost, baseURL+"/metrics", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}

	var res CreateMetricResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	if res.ID == uuid.Nil {
		t.Fatal("expected non-empty metric id")
	}

	frontendErrorMetricID = res.ID
}

type CreateExperimentResponse struct {
	ID uuid.UUID `json:"id"`
}

func createExperiment(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"flagKey": flagKey,
		"name":    "Test Experiment",
		"variants": []map[string]any{
			{
				"name":      "Variant A",
				"value":     "variant_a",
				"weight":    80,
				"isControl": true,
			},
			{
				"name":      "Variant B",
				"value":     "variant_b",
				"weight":    20,
				"isControl": false,
			},
		},
		"traffic":   100, // 100 трафика чтоб в следующем тесте проверить decision
		"targeting": "country == 'RU'",
		"metrics": []map[string]any{
			{
				"id":        purchaseMetricID,
				"isPrimary": true,
			},
			{
				"id":        frontendErrorMetricID,
				"isPrimary": false,
			},
		},
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/experiments", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}

	var res CreateExperimentResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	if res.ID == uuid.Nil {
		t.Fatal("expected non-empty experiment ID")
	}

	experimentID = res.ID
}

func createExperimentUnexistentFlagKey(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	badFlagKey := fmt.Sprintf("unexistent_flag_%d", rand.Intn(1_000_000))
	payload := map[string]any{
		"flagKey": badFlagKey,
		"name":    "Test Experiment",
		"variants": []map[string]any{
			{
				"name":      "Variant A",
				"value":     "variant_a",
				"weight":    30,
				"isControl": true,
			},
			{
				"name":      "Variant B",
				"value":     "variant_b",
				"weight":    20,
				"isControl": false,
			},
		},
		"traffic":   50,
		"targeting": "country == 'RU'",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/experiments", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", resp.StatusCode)
	}
}

func sendExperimentToReview(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/review", baseURL, experimentID), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func cantStartNotApproved(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/start", baseURL, experimentID.String()), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func experimenterCantApprove(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/approve", baseURL, experimentID.String()), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func experimenterCantReject(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"comment": "smth",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/reject", baseURL, experimentID.String()), bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func viewerCantApprove(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/approve", baseURL, experimentID.String()), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, viewerEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func viewerCantReject(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"comment": "smth",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/reject", baseURL, experimentID.String()), bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, viewerEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func approveExperiment(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/approve", baseURL, experimentID.String()), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, approverEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func cantFinishNotRunning(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/stop", baseURL, experimentID.String()), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func approverCantStart(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/start", baseURL, experimentID), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, approverEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func viewerCantStart(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/start", baseURL, experimentID), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, viewerEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func startExperiment(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/start", baseURL, experimentID), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func cantStartAfterStart(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/start", baseURL, experimentID), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

type DecideResponse struct {
	Decisions []struct {
		DecisionID string `json:"decisionToken"`
	} `json:"decisions"`
}

func decide(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"flags":      []string{flagKey},
		"subjectKey": "u-12345",
		"subjectAttributes": map[string]any{
			"country": "RU", // попадаем в таргетинг
		},
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/decide", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var body DecideResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}

	if len(body.Decisions) == 0 {
		t.Fatal("expected at least one decision, got 0")
	}

	if len(body.Decisions[0].DecisionID) < 1 {
		t.Fatal("expected non-empty decision ID")
	}

	decisionID = body.Decisions[0].DecisionID
}

func exposure(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"events": []map[string]any{
			{
				"decisionToken": decisionID,
				"eventName":     "exposure",
			},
		},
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/events", bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected status 202, got %d", resp.StatusCode)
	}
}

func cantApproveRunning(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/approve", baseURL, experimentID.String()), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, approverEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func cantRejectRunning(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	payload := map[string]any{
		"comment": "smth",
	}

	b, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/reject", baseURL, experimentID.String()), bytes.NewBuffer(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, approverEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func cantSendToReviewRunning(t *testing.T) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/experiments/%s/review", baseURL, experimentID.String()), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login(t, experimenterEmail, "password123"))

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode)
	}
}

func generateTraffic(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}

	const userCount = 50

	for i := 0; i < userCount; i++ {
		userID := fmt.Sprintf("demo_user_%d", i)

		decideBody := map[string]any{
			"flags":      []string{flagKey},
			"subjectKey": userID,
			"subjectAttributes": map[string]any{
				"country": "RU",
			},
		}
		b, _ := json.Marshal(decideBody)
		req, _ := http.NewRequest(http.MethodPost, baseURL+"/decide", bytes.NewBuffer(b))
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			t.Logf("User %s decide failed: %v", userID, err)
			continue
		}
		defer func() {
			_ = resp.Body.Close()
		}()

		var resMap map[string][]map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&resMap); err != nil {
			t.Logf("Failed to decode decide response: %v", err)
			continue
		}

		decisionData := resMap["decisions"][0]

		decisionID := decisionData["decisionToken"].(string)
		val := decisionData["value"].(string)

		sendEvent(t, client, decisionID, "exposure", 0)

		r := rand.Float64()

		if val == "variant_b" {
			if r < 0.6 {
				checkAmount := 1000 + rand.Float64()*1000
				sendEvent(t, client, decisionID, "purchase", checkAmount)
			}
			if r > 0.9 {
				sendEvent(t, client, decisionID, "frontend_error", 0)
			}
		} else {
			if r < 0.2 {
				checkAmount := 100 + rand.Float64()*400
				sendEvent(t, client, decisionID, "purchase", checkAmount)
			}
		}

		time.Sleep(10 * time.Millisecond)
	}
}

func sendEvent(t *testing.T, client *http.Client, decisionID, name string, value float64) {
	evt := map[string]any{
		"decisionToken": decisionID,
		"eventName":     name,
		"id":            uuid.New().String(),
	}
	if value > 0 {
		evt["value"] = value
	}

	payload := map[string]any{
		"events": []map[string]any{evt},
	}

	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, baseURL+"/events", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Logf("Failed to send event %s: %v", name, err)
		return
	}
	defer func() {
		_ = resp.Body.Close()
	}()
}
