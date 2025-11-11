package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	delivery "github.com/metro771/linkhub/internal/delivery/http"
	"github.com/metro771/linkhub/internal/domain"
)

// //gRPC layer
type mockGrpcClient struct {
	shouldFail bool
}

func (g *mockGrpcClient) Verify(ctx context.Context, token string) error {
	if g.shouldFail {
		return errors.New("invalid token")
	}
	return nil
}

func (g *mockGrpcClient) Login(ctx context.Context, email, password string) (string, error) {
	return "", nil
}

func (g *mockGrpcClient) Register(ctx context.Context, email, password string) error {
	return nil
}

// //service layer
type mockService struct{}

func (m *mockService) Create(ctx context.Context, url string, expiredAt *time.Time) (*domain.Link, error) {
	return &domain.Link{
		Code: "xyz123",
		URL:  url,
	}, nil
}

func (m *mockService) GetByCode(ctx context.Context, code string) (*domain.Link, error) {
	return &domain.Link{
		Code: code,
		URL:  "google.com/",
	}, nil
}

// test for Get handler : geting url by code
func Test_GetLinkHandler(t *testing.T) {
	app := fiber.New()
	service := &mockService{}
	auth := &mockGrpcClient{shouldFail: false}
	router := delivery.NewRouter(app, service, auth)
	router.Register()

	body := "code123"
	data, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/code123", bytes.NewReader(data))

	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("excepted 302 got :%d", resp.StatusCode)
	}

}

// /testing postHandler: creating shortUrl by url
func Test_PostHandler(t *testing.T) {
	app := fiber.New()

	svc := &mockService{}

	client := &mockGrpcClient{
		shouldFail: false,
	}
	router := delivery.NewRouter(app, svc, client)

	router.Register()

	body := map[string]string{"url": "example.com/"}

	data, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/reg/links", bytes.NewReader(data))
	req.Header.Set("Authorization", "Bearer validToken")
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("response error:%v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Excepted 201,got:%d", resp.StatusCode)
	}

	var respBody map[string]string
	json.NewDecoder(resp.Body).Decode(&respBody)
	if respBody["code"] != "xyz123" {
		t.Fatalf("expected code xyz123, got %s", respBody["code"])
	}
}
