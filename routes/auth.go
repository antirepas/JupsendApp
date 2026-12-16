package routes

import (
	"net/http"
	"net/url"
	"strings"

	"emailtracker.com/auth"
	"emailtracker.com/config"
	"emailtracker.com/googleoauth"
	"emailtracker.com/model"
	"emailtracker.com/whop"
	"github.com/gin-gonic/gin"
)

func LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "auth_login.html", gin.H{
		"title":            "Login",
		"error":            c.Query("error"),
		"next":             c.Query("next"),
		"googleConfigured": googleoauth.IsConfigured(),
		"devLoginEnabled":  config.IsLocalDev(),
		"devLoginEmail":    config.DevLoginEmail(),
	})
}

func SignupPage(c *gin.Context) {
	plan := strings.ToLower(strings.TrimSpace(c.Query("plan")))
	if plan != "" && !model.IsValidSignupPlan(plan) {
		plan = ""
	}
	c.HTML(http.StatusOK, "auth_signup.html", gin.H{
		"title":            "Sign up",
		"error":            c.Query("error"),
		"plan":             plan,
		"googleConfigured": googleoauth.IsConfigured(),
	})
}

func SignupSubmit(c *gin.Context) {
	plan := strings.ToLower(strings.TrimSpace(c.PostForm("plan")))
	if plan != "" && !model.IsValidSignupPlan(plan) {
		plan = ""
	}
	fail := func(msg string) {
		q := url.Values{}
		q.Set("error", msg)
		if plan != "" {
			q.Set("plan", plan)
		}
		c.Redirect(http.StatusFound, "/signup?"+q.Encode())
	}

	email, errMsg := validateSignupCredentials(c.PostForm("email"), c.PostForm("password"), c.PostForm("confirm_password"))
	if errMsg != "" {
		fail(errMsg)
		return
	}
	if _, err := model.GetUserByEmail(email); err == nil {
		fail("An account with that email already exists. Sign in instead.")
		return
	}

	hash, err := auth.HashPassword(c.PostForm("password"))
	if err != nil {
		fail("Could not create account")
		return
	}
	userID, err := model.CreateUser(email, hash, config.BaseURL)
	if err != nil {
		fail("Could not create account")
		return
	}

	auth.SetUserSession(c, userID)
	_ = model.SetUserAdmin(userID, config.IsAdminEmail(email))
	if config.IsAdminEmail(email) {
		_ = model.EnsureAdminProAccess(userID)
		c.Redirect(http.StatusFound, "/")
		return
	}

	if plan != "" {
		tier := model.NormalizePlanTier(plan)
		_ = model.ApplyPlanLimitsToUser(userID, tier)
		_ = model.UpdateUserSubscription(userID, model.SubStatusPendingPayment, "", "", nil)
		redirectURL := strings.TrimRight(model.UserBaseURL(userID), "/") + "/onboarding/activate"
		purchaseURL, err := whop.CreateCheckout(userID, tier, redirectURL)
		if err != nil {
			c.Redirect(http.StatusFound, "/settings/billing?error="+url.QueryEscape(err.Error()))
			return
		}
		c.Redirect(http.StatusFound, purchaseURL)
		return
	}

	c.Redirect(http.StatusFound, "/settings/billing")
}

func LoginSubmit(c *gin.Context) {
	email := strings.TrimSpace(strings.ToLower(c.PostForm("email")))
	password := c.PostForm("password")
	next := c.PostForm("next")
	fail := func() {
		q := url.Values{}
		q.Set("error", "Invalid email or password")
		if next != "" {
			q.Set("next", next)
		}
		c.Redirect(http.StatusFound, "/login?"+q.Encode())
	}

	user, err := model.GetUserByEmail(email)
	if err != nil || user.PasswordHash == "" || !auth.CheckPassword(user.PasswordHash, password) {
		fail()
		return
	}

	auth.SetUserSession(c, user.ID)
	_ = model.SetUserAdmin(user.ID, config.IsAdminEmail(user.Email))
	if config.IsAdminEmail(user.Email) || user.IsAdmin {
		_ = model.EnsureAdminProAccess(user.ID)
	}
	c.Redirect(http.StatusFound, safeNext(next))
}

func validateSignupCredentials(email, password, confirm string) (string, string) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(email) > 254 || strings.ContainsAny(email, " \t") || !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return "", "Enter a valid email"
	}
	if len(password) < 8 {
		return "", "Password must be at least 8 characters"
	}
	if len(password) > 72 {
		return "", "Password must be at most 72 characters"
	}
	if password != confirm {
		return "", "Passwords do not match"
	}
	return email, ""
}

func Logout(c *gin.Context) {
	auth.ClearSession(c)
	c.Redirect(http.StatusFound, "/login")
}

func safeNext(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return "/"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host != "" {
		return "/"
	}
	return raw
}
