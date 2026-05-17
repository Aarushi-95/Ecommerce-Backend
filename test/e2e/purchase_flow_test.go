package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ecommerce/backend/internal/app"
	authModel "github.com/ecommerce/backend/internal/auth/model"
	cartModel "github.com/ecommerce/backend/internal/cart/model"
	catModel "github.com/ecommerce/backend/internal/categories/model"
	invModel "github.com/ecommerce/backend/internal/inventory/model"
	orderModel "github.com/ecommerce/backend/internal/orders/model"
	payModel "github.com/ecommerce/backend/internal/payments/model"
	prodModel "github.com/ecommerce/backend/internal/products/model"
	userModel "github.com/ecommerce/backend/internal/users/model"
	authServer "github.com/ecommerce/backend/internal/auth/server"
	payServer "github.com/ecommerce/backend/internal/payments/server"
	orderServer "github.com/ecommerce/backend/internal/orders/server"
	"github.com/ecommerce/backend/pkg/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type PurchaseFlowTestSuite struct {
	suite.Suite
	db        *gorm.DB
	engine    *gin.Engine
	app       *fx.App
	token     string
	adminToken string
}

func (s *PurchaseFlowTestSuite) SetupSuite() {
	ctx := context.Background()

	// 1. Start Postgres Container & Initialize DB (centralized)
	db, _ := testutils.SetupTestDB(s.T())
	s.db = db

	// 2. Initialize FX App but capture the Router
	s.app = fx.New(
		app.AppModule,
		fx.Replace(s.db),
		fx.Replace(zap.NewNop()),
		fx.Populate(&s.engine),
	)

	startCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	s.NoError(s.app.Start(startCtx))
}

func (s *PurchaseFlowTestSuite) TearDownSuite() {
	s.NoError(s.app.Stop(context.Background()))
}

func (s *PurchaseFlowTestSuite) TestFullPurchaseJourney() {
	// --- STEP 1: Register ---
	regReq := authModel.RegisterRequest{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@example.com",
		Password:  "password123",
	}
	w := s.doRequest("POST", "/api/v1/auth/register", regReq, "")
	s.Equal(http.StatusCreated, w.Code)

	// --- STEP 2: Login ---
	loginReq := authModel.LoginRequest{
		Email:    "john@example.com",
		Password: "password123",
	}
	w = s.doRequest("POST", "/api/v1/auth/login", loginReq, "")
	s.Equal(http.StatusOK, w.Code)
	
	var loginResp authServer.TokenResponse
	json.Unmarshal(w.Body.Bytes(), &loginResp)
	s.token = loginResp.AccessToken

	// --- STEP 3: Promote to Admin (Manual DB) ---
	s.db.Model(&userModel.User{}).Where("email = ?", "john@example.com").Update("role", "ADMIN")
	
	// Get fresh token for ADMIN role
	w = s.doRequest("POST", "/api/v1/auth/login", loginReq, "")
	json.Unmarshal(w.Body.Bytes(), &loginResp)
	s.adminToken = loginResp.AccessToken

	// --- STEP 4: Create Product (Admin) ---
	prodReq := prodModel.CreateProductRequest{
		Name:  "Test Laptop",
		Slug:  "test-laptop",
		SKU:   "LPT-123",
		Price: 1000.00,
		CategoryID: 1,
	}
	// Note: We need a category first
	s.db.Create(&catModel.Category{ID: 1, Name: "Tech", Slug: "tech", IsActive: true})
	
	w = s.doRequest("POST", "/api/v1/products", prodReq, s.adminToken)
	s.Equal(http.StatusCreated, w.Code)

	// --- STEP 5: Set Inventory ---
	invReq := invModel.SetStockRequest{
		ProductID:      1,
		QuantityOnHand: 10,
	}
	w = s.doRequest("POST", "/api/v1/inventory/set", invReq, s.adminToken)
	s.Equal(http.StatusOK, w.Code)

	// --- STEP 6: Add to Cart ---
	cartReq := cartModel.AddToCartRequest{
		ProductID: 1,
		Quantity:  2,
	}
	w = s.doRequest("POST", "/api/v1/cart/items", cartReq, s.token)
	s.Equal(http.StatusOK, w.Code)

	// --- STEP 7: Checkout ---
	orderReq := orderModel.CreateOrderRequest{
		ShippingAddress: "123 Test St",
		Items: []orderModel.CreateOrderItem{{ProductID: 1, Quantity: 2}}, // Corrected type
	}
	w = s.doRequest("POST", "/api/v1/orders", orderReq, s.token)
	s.Equal(http.StatusCreated, w.Code)

	// --- STEP 8: Initiate Payment ---
	payReq := payModel.InitiatePaymentRequest{
		OrderID:  1,
		Provider: "stripe",
		Method:   "card",
	}
	w = s.doRequest("POST", "/api/v1/payments/initiate", payReq, s.token)
	s.Equal(http.StatusCreated, w.Code)
	
	var payResp payServer.PaymentResponse
	json.Unmarshal(w.Body.Bytes(), &payResp)
	var providerRef string
	if payResp.ProviderRef != nil {
		providerRef = *payResp.ProviderRef
	}

	// --- STEP 9: Confirm Payment ---
	confirmReq := payModel.ConfirmPaymentRequest{
		ProviderRef: providerRef,
		Status:      "COMPLETED",
	}
	w = s.doRequest("POST", "/api/v1/payments/confirm", confirmReq, s.adminToken)
	s.Equal(http.StatusOK, w.Code)

	// --- STEP 10: Verify Order Status ---
	w = s.doRequest("GET", "/api/v1/orders/1", nil, s.token)
	s.Equal(http.StatusOK, w.Code)
	
	var orderResp orderServer.OrderResponse
	json.Unmarshal(w.Body.Bytes(), &orderResp)
	s.Equal("CONFIRMED", string(orderResp.Status))
}

func (s *PurchaseFlowTestSuite) doRequest(method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var bodyReader *bytes.Buffer
	if body != nil {
		b, _ := json.Marshal(body)
		bodyReader = bytes.NewBuffer(b)
	} else {
		bodyReader = bytes.NewBuffer([]byte{})
	}

	req, _ := http.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	s.engine.ServeHTTP(w, req)
	return w
}

func TestPurchaseFlowSuite(t *testing.T) {
	suite.Run(t, new(PurchaseFlowTestSuite))
}
