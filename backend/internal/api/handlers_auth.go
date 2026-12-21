package api

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yantinurhayati21/bugtrack/backend/internal/auth"
	"github.com/yantinurhayati21/bugtrack/backend/internal/domain"
	"github.com/yantinurhayati21/bugtrack/backend/internal/store"
)

type authResponse struct {
	Token     string     `json:"token"`
	ExpiresAt time.Time  `json:"expires_at"`
	User      store.User `json:"user"`
}

func (s *Server) issue(w http.ResponseWriter, r *http.Request, status int, u store.User) {
	tok, exp, err := s.tokens.Issue(auth.Claims{UserID: u.ID, Name: u.Name, Role: u.Role})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, status, authResponse{Token: tok, ExpiresAt: exp, User: u})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))

	errs := domain.FieldErrors{}
	if n := utf8.RuneCountInString(in.Name); n < 2 || n > 80 {
		errs["name"] = "Name must be 2 to 80 characters"
	}
	if addr, err := mail.ParseAddress(in.Email); err != nil || addr.Address != in.Email {
		errs["email"] = "Enter a valid email address"
	}
	if len(in.Password) < 8 || len(in.Password) > 72 {
		errs["password"] = "Password must be 8 to 72 characters"
	}
	if len(errs) > 0 {
		s.fail(w, r, errs)
		return
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	u, err := s.store.CreateUser(r.Context(), in.Name, in.Email, hash, "member")
	if errors.Is(err, store.ErrConflict) {
		s.fail(w, r, domain.FieldErrors{"email": "An account with this email already exists"})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.issue(w, r, http.StatusCreated, u)
}

// A valid bcrypt hash used when the email is unknown, so a failed login takes
// the same time whether or not the account exists.
var dummyHash, _ = auth.HashPassword("not-a-real-password")

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	u, err := s.store.UserByEmail(r.Context(), strings.TrimSpace(in.Email))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, r, err)
		return
	}
	hash := dummyHash
	if err == nil {
		hash = u.PasswordHash
	}
	if !auth.CheckPassword(hash, in.Password) || err != nil {
		s.fail(w, r, errUnauthorized("Incorrect email or password"))
		return
	}
	s.issue(w, r, http.StatusOK, u)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u, err := s.store.UserByID(r.Context(), claimsFrom(r).UserID)
	if errors.Is(err, store.ErrNotFound) {
		s.fail(w, r, errUnauthorized("Account no longer exists"))
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}
