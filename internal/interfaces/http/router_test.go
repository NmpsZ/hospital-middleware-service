package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"hospital-middleware-service/internal/application/usecase/patient"
	"hospital-middleware-service/internal/application/usecase/staff"
	"hospital-middleware-service/internal/domain/entity"
	"hospital-middleware-service/internal/domain/service"
	"hospital-middleware-service/internal/infrastructure/his"
	"hospital-middleware-service/internal/infrastructure/persistence"
	"hospital-middleware-service/internal/utils/auth"
	"time"
)

func testRouter() (*gin.Engine, func()) {
	gin.SetMode(gin.TestMode)
	mockHIS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/patient/search/1101700203451" {
			_ = json.NewEncoder(w).Encode(entity.Patient{
				FirstNameEN: "Somchai",
				LastNameEN:  "Jaidee",
				DateOfBirth: "1985-03-12",
				PatientHN:   "HNA0001",
				NationalID:  "1101700203451",
				Email:       "somchai@example.com",
				Gender:      "M",
			})
			return
		}
		http.Error(w, "not found", http.StatusNotFound)
	}))

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	_ = db.AutoMigrate(&entity.Hospital{}, &entity.Staff{}, &entity.Patient{})

	// Seed Hospitals for tests
	db.Create(&entity.Hospital{Name: "Hospital A", Code: "hospital-a", APIBaseURL: "http://localhost:8080"})
	db.Create(&entity.Hospital{Name: "Hospital B", Code: "hospital-b", APIBaseURL: "http://localhost:8081"})

	tokens := auth.NewTokenManager("test-secret", 24*time.Hour)
	// Repositories
	hospitalRepo := persistence.NewHospitalRepository(db)
	staffRepo := persistence.NewStaffRepository(db)
	patientRepo := persistence.NewPatientRepository(db)

	// Domain Services
	hospitalSvc := service.NewHospitalService(hospitalRepo)
	staffSvc := service.NewStaffService(staffRepo)
	patientSvc := service.NewPatientService(patientRepo)

	// External Adapters
	hospitalAClient := his.NewHospitalAClient(mockHIS.URL)

	// UseCases
	createStaffUC := staff.NewCreateStaffUseCase(staffSvc, hospitalSvc)
	loginStaffUC := staff.NewLoginStaffUseCase(staffSvc, hospitalSvc, tokens)
	searchPatientUC := patient.NewSearchPatientUseCase(patientSvc, hospitalSvc, hospitalAClient)

	router := NewRouter(
		createStaffUC,
		loginStaffUC,
		searchPatientUC,
		tokens,
	)

	return router, mockHIS.Close
}

func TestStaffCreateAndLogin(t *testing.T) {
	router, cleanup := testRouter()
	defer cleanup()

	res := request(router, http.MethodPost, "/staff/create", "", map[string]string{
		"username": "doctor1",
		"password": "secret123",
		"hospital": "hospital-a",
	})
	if res.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d", res.Code, http.StatusCreated)
	}

	res = request(router, http.MethodPost, "/staff/login", "", map[string]string{
		"username": "doctor1",
		"password": "secret123",
		"hospital": "hospital-a",
	})
	if res.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestStaffCreateDuplicate(t *testing.T) {
	router, cleanup := testRouter()
	defer cleanup()

	body := map[string]string{"username": "doctor1", "password": "secret123", "hospital": "hospital-a"}
	_ = request(router, http.MethodPost, "/staff/create", "", body)
	res := request(router, http.MethodPost, "/staff/create", "", body)
	if res.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want %d", res.Code, http.StatusConflict)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	router, cleanup := testRouter()
	defer cleanup()

	_ = request(router, http.MethodPost, "/staff/create", "", map[string]string{
		"username": "doctor1",
		"password": "secret123",
		"hospital": "hospital-a",
	})
	res := request(router, http.MethodPost, "/staff/login", "", map[string]string{
		"username": "doctor1",
		"password": "wrong",
		"hospital": "hospital-a",
	})
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("login status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}

func TestPatientSearchRequiresAuth(t *testing.T) {
	router, cleanup := testRouter()
	defer cleanup()

	res := request(router, http.MethodPost, "/patient/search", "", map[string]string{"national_id": "1101700203451"})
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("search status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}

func TestPatientSearchFetchesFromHISAndFiltersHospital(t *testing.T) {
	router, cleanup := testRouter()
	defer cleanup()

	tokenA := createAndLogin(t, router, "doctor1", "hospital-a")
	tokenB := createAndLogin(t, router, "doctor2", "hospital-b")

	res := request(router, http.MethodPost, "/patient/search", tokenA, map[string]string{"national_id": "1101700203451"})
	if res.Code != http.StatusOK {
		t.Fatalf("search status = %d, want %d", res.Code, http.StatusOK)
	}
	var parsed []entity.Patient
	if err := json.Unmarshal(res.Body.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 1 {
		t.Fatalf("unexpected patients: %+v", parsed)
	}

	res = request(router, http.MethodPost, "/patient/search", tokenB, map[string]string{"email": "somchai@example.com"})
	if res.Code != http.StatusOK {
		t.Fatalf("hospital b search status = %d, want %d", res.Code, http.StatusOK)
	}
	parsed = nil
	if err := json.Unmarshal(res.Body.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 0 {
		t.Fatalf("hospital b should not see hospital a patient: %+v", parsed)
	}
}

func createAndLogin(t *testing.T, router *gin.Engine, username, hospital string) string {
	t.Helper()
	body := map[string]string{"username": username, "password": "secret123", "hospital": hospital}
	_ = request(router, http.MethodPost, "/staff/create", "", body)
	res := request(router, http.MethodPost, "/staff/login", "", body)
	var parsed struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.AccessToken == "" {
		t.Fatal("missing token")
	}
	return parsed.AccessToken
}

func request(router *gin.Engine, method, path, token string, body any) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}


func TestHandlersBadJSON(t *testing.T) {
	router, cleanup := testRouter()
	defer cleanup()
	token := createAndLogin(t, router, "doctor_json", "hospital-a")

	// Create staff bad json
	res := request(router, http.MethodPost, "/staff/create", "", "not-a-json")
	if res.Code != http.StatusBadRequest {
		t.Fatalf("create bad json status = %d, want %d", res.Code, http.StatusBadRequest)
	}

	// Login staff bad json
	res = request(router, http.MethodPost, "/staff/login", "", "not-a-json")
	if res.Code != http.StatusBadRequest {
		t.Fatalf("login bad json status = %d, want %d", res.Code, http.StatusBadRequest)
	}

	// Search patient bad json
	res = request(router, http.MethodPost, "/patient/search", token, "not-a-json")
	if res.Code != http.StatusBadRequest {
		t.Fatalf("search bad json status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestHandlersInvalidInput(t *testing.T) {
	router, cleanup := testRouter()
	defer cleanup()

	// Create staff empty input
	res := request(router, http.MethodPost, "/staff/create", "", map[string]string{})
	if res.Code != http.StatusBadRequest {
		t.Fatalf("create invalid input status = %d, want %d", res.Code, http.StatusBadRequest)
	}

	// Login staff empty input
	res = request(router, http.MethodPost, "/staff/login", "", map[string]string{})
	if res.Code != http.StatusBadRequest {
		t.Fatalf("login invalid input status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}
