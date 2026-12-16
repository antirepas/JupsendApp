package routes

import (
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"emailtracker.com/auth"
	"emailtracker.com/config"
	"emailtracker.com/db"
	"emailtracker.com/model"
	"emailtracker.com/util"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func testRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	ensureTestGoogleOAuthConfig()
	r := gin.New()
	store := cookie.NewStore([]byte("test-session-secret"))
	r.Use(sessions.Sessions("emailtracker_session", store))
	r.SetFuncMap(template.FuncMap{
		"assetURL": func(path string) string {
			return path + "?v=" + util.StaticAssetVersion()
		},
	})
	r.LoadHTMLFiles(
		"../templates/partials/head.html",
		"../templates/auth_login.html",
		"../templates/auth_signup.html",
	)
	r.GET("/login", LoginPage)
	r.POST("/login", LoginSubmit)
	r.GET("/signup", SignupPage)
	r.POST("/signup", SignupSubmit)
	r.POST("/logout", Logout)
	return r
}

func ensureTestGoogleOAuthConfig() {
	if config.GoogleClientID != "" {
		return
	}
	config.GoogleClientID = "test-client-id"
	config.GoogleClientSecret = "test-client-secret"
	config.GoogleOAuthRedirectURI = "http://localhost/settings/gmail/callback"
	config.GoogleAppOAuthRedirectURI = "http://localhost/auth/google/callback"
}

func TestLoginPageRenders(t *testing.T) {
	r := testRouter()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login page expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `name="password"`) {
		t.Fatalf("login page should offer email and password")
	}
	if !strings.Contains(w.Body.String(), "Continue with Google") {
		t.Fatalf("login page should offer Google sign-in")
	}
}

func TestSignupCreatesAccountAndPasswordLogin(t *testing.T) {
	db.OpenTestDB(t)
	config.BaseURL = "http://localhost"

	r := testRouter()
	email := fmt.Sprintf("auth-test-%d@test.com", time.Now().UnixNano())

	signup := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(
		fmt.Sprintf("email=%s&password=password123&confirm_password=password123", email),
	))
	signup.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, signup)
	if w.Code != http.StatusFound {
		t.Fatalf("signup expected redirect, got %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Header().Get("Location"), "/settings/billing") {
		t.Fatalf("expected redirect to billing, got %s", w.Header().Get("Location"))
	}

	user, err := model.GetUserByEmail(email)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.CheckPassword(user.PasswordHash, "password123") {
		t.Fatal("stored password does not match")
	}

	login := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(
		fmt.Sprintf("email=%s&password=password123", email),
	))
	login.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wLogin := httptest.NewRecorder()
	r.ServeHTTP(wLogin, login)
	if wLogin.Code != http.StatusFound || wLogin.Header().Get("Location") != "/" {
		t.Fatalf("login expected redirect to /, got %d %s", wLogin.Code, wLogin.Header().Get("Location"))
	}

	bad := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(
		fmt.Sprintf("email=%s&password=wrong-password", email),
	))
	bad.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, bad)
	if wBad.Code != http.StatusFound || !strings.Contains(wBad.Header().Get("Location"), "Invalid+email+or+password") && !strings.Contains(wBad.Header().Get("Location"), "Invalid%20email") {
		t.Fatalf("bad password expected login error, got %d %s", wBad.Code, wBad.Header().Get("Location"))
	}

	logout := httptest.NewRequest(http.MethodPost, "/logout", nil)
	logout.Header.Set("Cookie", wLogin.Header().Get("Set-Cookie"))
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, logout)
	if w2.Code != http.StatusFound || !strings.Contains(w2.Header().Get("Location"), "/login") {
		t.Fatalf("logout failed: %d %s", w2.Code, w2.Header().Get("Location"))
	}
}

func TestSignupRejectsMismatchedPassword(t *testing.T) {
	db.OpenTestDB(t)
	r := testRouter()
	email := fmt.Sprintf("mismatch-%d@test.com", time.Now().UnixNano())
	req := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(
		fmt.Sprintf("email=%s&password=password123&confirm_password=different1", email),
	))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusFound || !strings.Contains(w.Header().Get("Location"), "/signup") {
		t.Fatalf("expected signup error redirect, got %d %s", w.Code, w.Header().Get("Location"))
	}
	if _, err := model.GetUserByEmail(email); err == nil {
		t.Fatal("user should not be created")
	}
}
