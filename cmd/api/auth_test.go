package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"addis-eats-api/internal/menu"
	"addis-eats-api/internal/order"
	"addis-eats-api/internal/user"
)

func TestLoginAndRefreshRoutes(t *testing.T) {
	app := newTestApplication()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login",
		strings.NewReader(`{"phone":"0911223344","password":"Customer123!"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200; body: %s", rec.Code, rec.Body)
	}
	var response struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if response.Data.AccessToken == "" || response.Data.RefreshToken == "" {
		t.Fatal("login response should contain access and refresh tokens")
	}

	refreshBody := `{"refresh_token":"` + response.Data.RefreshToken + `"}`
	refreshReq := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", strings.NewReader(refreshBody))
	refreshRec := httptest.NewRecorder()
	app.routes().ServeHTTP(refreshRec, refreshReq)
	if refreshRec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d, want 200; body: %s", refreshRec.Code, refreshRec.Body)
	}

	replayRec := httptest.NewRecorder()
	replayReq := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", strings.NewReader(refreshBody))
	app.routes().ServeHTTP(replayRec, replayReq)
	if replayRec.Code != http.StatusUnauthorized {
		t.Errorf("replayed refresh status = %d, want 401", replayRec.Code)
	}
}

func TestOrderRoutesRequireAuthAndCustomerRole(t *testing.T) {
	app := newTestApplication()
	body := `{"area":"Bole","phone":"0911223344","dish_ids":["d1"]}`

	req := httptest.NewRequest(http.MethodPost, "/v1/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated create status = %d, want 401", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withTestPhone(t, app, req, "0922334455")
	rec = httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("courier create status = %d, want 403; body: %s", rec.Code, rec.Body)
	}

	unknownRole := user.User{ID: "unknown-role-user", Role: user.Role("administrator")}
	req = httptest.NewRequest(http.MethodGet, "/v1/orders", nil)
	withTestIdentity(t, app, req, unknownRole)
	rec = httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("unknown role status = %d, want 401", rec.Code)
	}
}

func TestOrderAccessIsScopedToAuthenticatedUser(t *testing.T) {
	app := newTestApplication()
	req := httptest.NewRequest(http.MethodPost, "/v1/orders",
		strings.NewReader(`{"area":"Bole","phone":"0911223344","dish_ids":["d1"]}`))
	req.Header.Set("Content-Type", "application/json")
	withTestPhone(t, app, req, "0911223344")
	rec := httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body: %s", rec.Code, rec.Body)
	}
	var created struct {
		Data order.Order `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created order: %v", err)
	}
	if created.Data.UserID != "u-7f3a" {
		t.Fatalf("order user_id = %q, want authenticated user u-7f3a", created.Data.UserID)
	}

	otherCustomer := user.User{ID: "different-customer", Role: user.RoleCustomer}
	showReq := httptest.NewRequest(http.MethodGet, "/v1/orders/"+created.Data.ID, nil)
	withTestIdentity(t, app, showReq, otherCustomer)
	showRec := httptest.NewRecorder()
	app.routes().ServeHTTP(showRec, showReq)
	if showRec.Code != http.StatusNotFound {
		t.Errorf("other customer's order status = %d, want 404", showRec.Code)
	}
	patchReq := httptest.NewRequest(http.MethodPatch, "/v1/orders/"+created.Data.ID,
		strings.NewReader(`{"status":"accepted"}`))
	withTestPhone(t, app, patchReq, "0911223344")
	patchRec := httptest.NewRecorder()
	app.routes().ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusNotFound {
		t.Errorf("customer status update should be hidden, got %d", patchRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/v1/orders", nil)
	withTestIdentity(t, app, listReq, otherCustomer)
	listRec := httptest.NewRecorder()
	app.routes().ServeHTTP(listRec, listReq)
	if !strings.Contains(listRec.Body.String(), `"data":[]`) {
		t.Errorf("other customer should see no orders, got %s", listRec.Body)
	}
}

func TestCustomerCanCancelOnlyOwnPlacedOrder(t *testing.T) {
	app := newTestApplication()
	o := order.NewForUser("u-7f3a", "Bole", "0911223344", []menu.Dish{{ID: "d1", PriceSantim: 12000}})
	if _, err := o.ComputeTotal(); err != nil {
		t.Fatalf("compute total: %v", err)
	}
	if err := app.orders.Create(&o); err != nil {
		t.Fatalf("create order: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/orders/"+o.ID, nil)
	withTestPhone(t, app, req, "0922334455")
	rec := httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("courier cancellation status = %d, want 403", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/orders/"+o.ID, nil)
	withTestPhone(t, app, req, "0911223344")
	rec = httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("owner cancellation status = %d, want 200; body: %s", rec.Code, rec.Body)
	}
}
