package contract_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"leetkob/internal/auth"
	"leetkob/internal/model"
	"leetkob/internal/server"
)

const testJWTSecret = "contract-test-jwt-secret"

type problemDoc struct {
	Type         string              `json:"type"`
	Title        string              `json:"title"`
	Status       int                 `json:"status"`
	Detail       string              `json:"detail"`
	Instance     string              `json:"instance"`
	DueAt        string              `json:"dueAt"`
	PendingCount int                 `json:"pendingCount"`
	Errors       []map[string]string `json:"errors"`
}

type publishResponse struct {
	LabID       int64  `json:"labId"`
	Status      string `json:"status"`
	PublishedAt string `json:"publishedAt"`
	PublishedBy int64  `json:"publishedBy"`
	Replayed    bool   `json:"replayed"`
}

func lookupTestDSN() string {
	for _, envKey := range []string{"TEST_DATABASE_URL", "DATABASE_URL"} {
		if dsn := strings.TrimSpace(os.Getenv(envKey)); dsn != "" {
			return dsn
		}
	}
	candidates := []string{
		filepath.Join("..", "..", "..", ".env"),
		filepath.Join("..", "..", ".env"),
		filepath.Join("..", ".env"),
		".env",
	}
	for _, candidate := range candidates {
		f, err := os.Open(candidate)
		if err != nil {
			continue
		}
		vals := map[string]string{}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if k, v, ok := strings.Cut(line, "="); ok {
				vals[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
			}
		}
		_ = f.Close()
		if v := vals["TEST_DATABASE_URL"]; v != "" {
			return v
		}
		if v := vals["DATABASE_URL"]; v != "" {
			return v
		}
	}
	return ""
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := lookupTestDSN()
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL is not set (set it in environment or in .env at repo root)")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("connect test postgres (%s): %v", dsn, err)
	}

	if err := db.AutoMigrate(&model.User{}, &model.ClassMember{}, &model.Lab{}, &model.ReviewItem{}); err != nil {
		t.Fatalf("automigrate test tables: %v", err)
	}

	if err := db.Exec("TRUNCATE TABLE review_items, labs, class_members, users RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatalf("truncate test tables: %v", err)
	}

	return db
}

type seededFixture struct {
	taClassA      model.User
	taClassB      model.User
	studentClassA model.User
	adminUser     model.User
	labPastReady  model.Lab
}

func seedBaseFixture(t *testing.T, db *gorm.DB, now time.Time) seededFixture {
	t.Helper()

	fx := seededFixture{
		taClassA:      model.User{Email: "ta_a@example.edu", Role: "ta"},
		taClassB:      model.User{Email: "ta_b@example.edu", Role: "ta"},
		studentClassA: model.User{Email: "stu_a@example.edu", Role: "student"},
		adminUser:     model.User{Email: "admin@example.edu", Role: "admin"},
	}

	for _, u := range []*model.User{&fx.taClassA, &fx.taClassB, &fx.studentClassA, &fx.adminUser} {
		if err := db.Create(u).Error; err != nil {
			t.Fatalf("seed user %s: %v", u.Email, err)
		}
	}

	members := []model.ClassMember{
		{ClassID: 101, UserID: fx.taClassA.ID, Role: "ta"},
		{ClassID: 101, UserID: fx.studentClassA.ID, Role: "student"},
		{ClassID: 202, UserID: fx.taClassB.ID, Role: "ta"},
	}
	if err := db.Create(&members).Error; err != nil {
		t.Fatalf("seed class_members: %v", err)
	}

	fx.labPastReady = model.Lab{
		ClassID: 101,
		Title:   "Lab 01 - Merge Sort",
		DueAt:   now.Add(-1 * time.Hour).UTC(),
	}
	if err := db.Create(&fx.labPastReady).Error; err != nil {
		t.Fatalf("seed lab: %v", err)
	}

	return fx
}

func mustToken(t *testing.T, u model.User, now time.Time) string {
	t.Helper()
	tok, err := auth.SignToken(testJWTSecret, u.ID, u.Role, now.Add(1*time.Hour))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return tok
}

func assertLabStillUnpublished(t *testing.T, db *gorm.DB, labID int64) {
	t.Helper()
	var lab model.Lab
	if err := db.First(&lab, labID).Error; err != nil {
		t.Fatalf("reload lab %d: %v", labID, err)
	}
	if lab.PublishedAt != nil || lab.PublishedBy != nil {
		t.Fatalf("expected lab %d to remain unpublished in DB, got published_at=%v published_by=%v", labID, lab.PublishedAt, lab.PublishedBy)
	}
}

func assertProblemResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantType string) problemDoc {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("expected HTTP %d, got %d (body: %s)", wantStatus, rec.Code, rec.Body.String())
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("expected Content-Type application/problem+json, got %q", ct)
	}

	var prob problemDoc
	if err := json.Unmarshal(rec.Body.Bytes(), &prob); err != nil {
		t.Fatalf("decode problem+json: %v (raw: %s)", err, rec.Body.String())
	}
	if prob.Status != wantStatus {
		t.Fatalf("expected problem.status=%d, got %d", wantStatus, prob.Status)
	}
	if prob.Type != wantType {
		t.Fatalf("expected problem.type=%q, got %q", wantType, prob.Type)
	}
	if strings.TrimSpace(prob.Title) == "" || strings.TrimSpace(prob.Detail) == "" {
		t.Fatalf("expected non-empty title and detail, got %+v", prob)
	}
	return prob
}

func TestPublishLab_Section2_MissingOrInvalidToken_Returns401AndLeavesUnpublished(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	fx := seedBaseFixture(t, db, now)
	router := server.NewRouter(db, testJWTSecret, func() time.Time { return now })

	expiredTok, err := auth.SignToken(testJWTSecret, fx.taClassA.ID, "ta", now.Add(-1*time.Minute))
	if err != nil {
		t.Fatalf("sign expired token: %v", err)
	}

	cases := []struct {
		name       string
		authHeader string
	}{
		{name: "missing header", authHeader: ""},
		{name: "wrong scheme", authHeader: "Basic abcdef"},
		{name: "tampered token", authHeader: "Bearer invalid.jwt.token"},
		{name: "expired token", authHeader: "Bearer " + expiredTok},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/labs/%d/publish", fx.labPastReady.ID), nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			assertProblemResponse(t, rec, http.StatusUnauthorized, "https://leetkob.dev/problems/auth-required")
			if !strings.Contains(rec.Header().Get("WWW-Authenticate"), "Bearer") {
				t.Fatalf("expected WWW-Authenticate: Bearer header on 401, got %q", rec.Header().Get("WWW-Authenticate"))
			}
			assertLabStillUnpublished(t, db, fx.labPastReady.ID)
		})
	}
}

func TestPublishLab_Section2_NonTARole_Returns403AndLeavesUnpublished(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	fx := seedBaseFixture(t, db, now)
	router := server.NewRouter(db, testJWTSecret, func() time.Time { return now })

	for _, caller := range []model.User{fx.studentClassA, fx.adminUser} {
		t.Run(caller.Role, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/labs/%d/publish", fx.labPastReady.ID), nil)
			req.Header.Set("Authorization", "Bearer "+mustToken(t, caller, now))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			assertProblemResponse(t, rec, http.StatusForbidden, "https://leetkob.dev/problems/forbidden-role")
			assertLabStillUnpublished(t, db, fx.labPastReady.ID)
		})
	}
}

func TestPublishLab_Section2_TAOfAnotherClassOrUnknownLab_Returns404AndLeavesUnpublished(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	fx := seedBaseFixture(t, db, now)
	router := server.NewRouter(db, testJWTSecret, func() time.Time { return now })

	t.Run("TA of class B cannot publish class A lab", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/labs/%d/publish", fx.labPastReady.ID), nil)
		req.Header.Set("Authorization", "Bearer "+mustToken(t, fx.taClassB, now))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assertProblemResponse(t, rec, http.StatusNotFound, "https://leetkob.dev/problems/lab-not-found")
		assertLabStillUnpublished(t, db, fx.labPastReady.ID)
	})

	t.Run("non-existent lab returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/labs/999999/publish", nil)
		req.Header.Set("Authorization", "Bearer "+mustToken(t, fx.taClassA, now))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assertProblemResponse(t, rec, http.StatusNotFound, "https://leetkob.dev/problems/lab-not-found")
	})
}

func TestPublishLab_Section3_InvalidLabIDOrMalformedBody_Returns400AndLeavesUnpublished(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	fx := seedBaseFixture(t, db, now)
	router := server.NewRouter(db, testJWTSecret, func() time.Time { return now })
	token := mustToken(t, fx.taClassA, now)

	for _, badID := range []string{"0", "-3", "abc", "+1"} {
		t.Run("invalid labId "+badID, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/labs/"+badID+"/publish", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			prob := assertProblemResponse(t, rec, http.StatusBadRequest, "https://leetkob.dev/problems/invalid-lab-id")
			if len(prob.Errors) == 0 || prob.Errors[0]["pointer"] != "/labId" {
				t.Fatalf("expected errors[0].pointer == '/labId', got %+v", prob.Errors)
			}
		})
	}

	t.Run("malformed non-empty JSON body", func(t *testing.T) {
		req := httptest.NewRequest(
			http.MethodPost,
			fmt.Sprintf("/api/v1/labs/%d/publish", fx.labPastReady.ID),
			bytes.NewBufferString("{broken-json"),
		)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assertProblemResponse(t, rec, http.StatusBadRequest, "https://leetkob.dev/problems/malformed-body")
		assertLabStillUnpublished(t, db, fx.labPastReady.ID)
	})
}

func TestPublishLab_Section4_BeforeDeadline_Returns409LabNotClosedAndLeavesUnpublished(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	fx := seedBaseFixture(t, db, now)

	openLab := model.Lab{
		ClassID: 101,
		Title:   "Open Lab",
		DueAt:   now.Add(30 * time.Minute).UTC(),
	}
	if err := db.Create(&openLab).Error; err != nil {
		t.Fatalf("seed open lab: %v", err)
	}

	router := server.NewRouter(db, testJWTSecret, func() time.Time { return now })
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/labs/%d/publish", openLab.ID), nil)
	req.Header.Set("Authorization", "Bearer "+mustToken(t, fx.taClassA, now))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	prob := assertProblemResponse(t, rec, http.StatusConflict, "https://leetkob.dev/problems/lab-not-closed")
	if prob.DueAt != openLab.DueAt.UTC().Format(time.RFC3339) {
		t.Fatalf("expected dueAt=%q, got %q", openLab.DueAt.UTC().Format(time.RFC3339), prob.DueAt)
	}
	assertLabStillUnpublished(t, db, openLab.ID)
}

func TestPublishLab_Section4_ReviewsPending_Returns409WithCountAndLeavesUnpublished(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	fx := seedBaseFixture(t, db, now)

	items := []model.ReviewItem{
		{LabID: fx.labPastReady.ID, Status: "reviewed"},
		{LabID: fx.labPastReady.ID, Status: "pending"},
		{LabID: fx.labPastReady.ID, Status: "pending"},
	}
	if err := db.Create(&items).Error; err != nil {
		t.Fatalf("seed review_items: %v", err)
	}

	router := server.NewRouter(db, testJWTSecret, func() time.Time { return now })
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/labs/%d/publish", fx.labPastReady.ID), nil)
	req.Header.Set("Authorization", "Bearer "+mustToken(t, fx.taClassA, now))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	prob := assertProblemResponse(t, rec, http.StatusConflict, "https://leetkob.dev/problems/reviews-pending")
	if prob.PendingCount != 2 {
		t.Fatalf("expected pendingCount=2, got %d", prob.PendingCount)
	}
	assertLabStillUnpublished(t, db, fx.labPastReady.ID)
}

func TestPublishLab_Section4And5_FirstPublishAndIdempotentRepeat_PreservesPublishedAt(t *testing.T) {
	db := openTestDB(t)
	currentClock := time.Date(2026, 12, 1, 15, 4, 5, 0, time.UTC)
	fx := seedBaseFixture(t, db, currentClock)

	// Add a segunda TA in the same class to also verify publishedBy does not change on replay!
	secondTA := model.User{Email: "ta_a2@example.edu", Role: "ta"}
	if err := db.Create(&secondTA).Error; err != nil {
		t.Fatalf("seed second TA: %v", err)
	}
	if err := db.Create(&model.ClassMember{ClassID: 101, UserID: secondTA.ID, Role: "ta"}).Error; err != nil {
		t.Fatalf("seed second TA membership: %v", err)
	}
	if err := db.Create(&model.ReviewItem{LabID: fx.labPastReady.ID, Status: "reviewed"}).Error; err != nil {
		t.Fatalf("seed reviewed item: %v", err)
	}

	router := server.NewRouter(db, testJWTSecret, func() time.Time { return currentClock })

	// 1. First publish call at 15:04:05Z
	req1 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/labs/%d/publish", fx.labPastReady.ID), bytes.NewBufferString(`{"unknownClientField":true}`))
	req1.Header.Set("Authorization", "Bearer "+mustToken(t, fx.taClassA, currentClock))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("X-Request-ID", "req-first-publish")
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)

	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on first publish, got %d (%s)", rec1.Code, rec1.Body.String())
	}
	if rec1.Header().Get("X-Request-ID") != "req-first-publish" {
		t.Fatalf("expected echoed X-Request-ID, got %q", rec1.Header().Get("X-Request-ID"))
	}
	if rec1.Header().Get("Idempotent-Replayed") != "false" {
		t.Fatalf("expected Idempotent-Replayed=false on first publish, got %q", rec1.Header().Get("Idempotent-Replayed"))
	}

	var resp1 publishResponse
	if err := json.Unmarshal(rec1.Body.Bytes(), &resp1); err != nil {
		t.Fatalf("decode first publish response: %v", err)
	}
	if resp1.LabID != fx.labPastReady.ID || resp1.Status != "published" || resp1.Replayed || resp1.PublishedBy != fx.taClassA.ID {
		t.Fatalf("unexpected first publish body: %+v", resp1)
	}
	if resp1.PublishedAt != "2026-12-01T15:04:05Z" {
		t.Fatalf("expected publishedAt=2026-12-01T15:04:05Z, got %q", resp1.PublishedAt)
	}

	// 2. Advance clock by 10 minutes and call publish again as secondTA -> must replay original publishedAt & publishedBy!
	currentClock = currentClock.Add(10 * time.Minute)
	req2 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/labs/%d/publish", fx.labPastReady.ID), nil)
	req2.Header.Set("Authorization", "Bearer "+mustToken(t, secondTA, currentClock))
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on repeated publish, got %d (%s)", rec2.Code, rec2.Body.String())
	}
	if rec2.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("expected Idempotent-Replayed=true on repeated publish, got %q", rec2.Header().Get("Idempotent-Replayed"))
	}

	var resp2 publishResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp2); err != nil {
		t.Fatalf("decode repeated publish response: %v", err)
	}
	if !resp2.Replayed || resp2.PublishedAt != "2026-12-01T15:04:05Z" || resp2.PublishedBy != fx.taClassA.ID {
		t.Fatalf("expected repeated publish to preserve original publishedAt and publishedBy, got %+v", resp2)
	}

	// Verify DB row matches original publish
	var stored model.Lab
	if err := db.First(&stored, fx.labPastReady.ID).Error; err != nil {
		t.Fatalf("load published lab from DB: %v", err)
	}
	if stored.PublishedAt == nil || stored.PublishedAt.UTC().Format(time.RFC3339) != "2026-12-01T15:04:05Z" || stored.PublishedBy == nil || *stored.PublishedBy != fx.taClassA.ID {
		t.Fatalf("unexpected DB state after replay: %+v", stored)
	}
}
