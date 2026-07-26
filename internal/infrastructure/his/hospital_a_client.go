package his

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"hospital-middleware-service/internal/application/port"
	"hospital-middleware-service/internal/domain/entity"
)

var (
	ErrNotFound      = errors.New("patient not found in HIS")
	ErrRequestFailed = errors.New("HIS request failed")
)

type hospitalAClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewHospitalAClient(baseURL string) port.HISClient {
	return &hospitalAClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *hospitalAClient) Supports(hospitalCode string) bool {
	return hospitalCode == "hospital-a"
}

func (c *hospitalAClient) FetchPatient(ctx context.Context, patientID string) (entity.Patient, error) {
	if c.baseURL == "" {
		return entity.Patient{}, nil
	}

	url := c.baseURL + "/patient/search/" + patientID
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return entity.Patient{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return entity.Patient{}, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return entity.Patient{}, ErrNotFound
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return entity.Patient{}, ErrRequestFailed
	}

	var patient entity.Patient
	if err := json.NewDecoder(res.Body).Decode(&patient); err != nil {
		return entity.Patient{}, err
	}

	return patient, nil
}
