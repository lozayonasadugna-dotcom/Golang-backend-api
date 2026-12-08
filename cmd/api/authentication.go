package main

import (
	"encoding/json"
	"net/http"

	"addis-eats-api/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// @Summary User login
// @Description Authenticates a user and returns access and refresh tokens.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body loginRequest true "User credentials"
// @Success 200 {object} envelope
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 429 {object} ErrorResponse
// @Router /v1/auth/login [post]
func (app *application) login(w http.ResponseWriter, r *http.Request) {
	if !app.loginRateLimit(w, r) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in loginRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON payload")
		return
	}

	// Clean telephone formatting
	req := &createOrderRequest{Phone: in.Phone}
	req.Normalise()
	phone := req.Phone

	u, err := app.users.ByPhone(phone)

	if err != nil {
		// Constant-time defense: Compare against dummy hash if user is missing
		_ = bcrypt.CompareHashAndPassword(user.DummyHash, []byte(in.Password))
		app.invalidCredentials(w, r)
		return
	}

	if !u.PasswordMatches(in.Password) {
		app.invalidCredentials(w, r)
		return
	}

	pair, err := app.tokens.GeneratePair(u)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": pair})
}

// @Summary Refresh access token
// @Description Rotates a single-use refresh token and returns a fresh token pair.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body refreshRequest true "Refresh token"
// @Success 200 {object} envelope
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /v1/auth/refresh [post]
func (app *application) refresh(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in refreshRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || in.RefreshToken == "" {
		app.badRequest(w, "refresh_token is required")
		return
	}

	userID, err := app.tokens.RotateRefreshToken(in.RefreshToken)
	if err != nil {
		app.invalidCredentials(w, r)
		return
	}

	u, err := app.users.ByID(userID)
	if err != nil {
		app.invalidCredentials(w, r)
		return
	}

	pair, err := app.tokens.GeneratePair(u)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": pair})
}
