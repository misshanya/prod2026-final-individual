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
)

const baseURL = "http://localhost/api/v1"
const adminEmail = "admin@example.com"
const adminPassword = "qwerty1234"

var experimenterEmail = fmt.Sprintf("expr_%d@example.com", rand.Intn(1_000_000))
var approverEmail = fmt.Sprintf("appr_%d@example.com", rand.Intn(1_000_000))
var flagKey = fmt.Sprintf("test_flag_%d", rand.Intn(1_000_000))

var adminToken string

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

func TestMain(m *testing.M) {
	t := &testing.T{}
	adminToken = login(t, adminEmail, adminPassword)

	os.Exit(m.Run())
}

func TestCreateExperimenter(t *testing.T) {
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
}

func TestCreateExperimenterAlreadyExists(t *testing.T) {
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

func TestCreateApprover(t *testing.T) {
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
}

func TestCreateFlag(t *testing.T) {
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

func TestCreateAlreadyExists(t *testing.T) {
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

func TestCreateExperiment(t *testing.T) {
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

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
}
