package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type CookieSettings struct {
	Secure bool
	Domain string
}

func SetAuthCookies(c *gin.Context, result *AuthResult, settings CookieSettings) {
	setCookie(c, AccessCookieName, result.AccessToken, int(result.AccessTTL.Seconds()), settings)
	setCookie(c, RefreshCookieName, result.RefreshToken, int(result.RefreshTTL.Seconds()), settings)
}

func ClearAuthCookies(c *gin.Context, settings CookieSettings) {
	setCookie(c, AccessCookieName, "", -1, settings)
	setCookie(c, RefreshCookieName, "", -1, settings)
}

func setCookie(c *gin.Context, name, value string, maxAge int, settings CookieSettings) {
	// Cross-site browsers (Vercel frontend → Render API) require SameSite=None + Secure.
	sameSite := http.SameSiteLaxMode
	if settings.Secure {
		sameSite = http.SameSiteNoneMode
	}

	cookie := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   settings.Secure,
		SameSite: sameSite,
	}
	if settings.Domain != "" {
		cookie.Domain = settings.Domain
	}
	if maxAge > 0 {
		cookie.Expires = time.Now().UTC().Add(time.Duration(maxAge) * time.Second)
	} else {
		cookie.Expires = time.Unix(0, 0)
	}
	http.SetCookie(c.Writer, cookie)
}

func AccessTokenFromRequest(c *gin.Context) string {
	if authHeader := c.GetHeader("Authorization"); len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		return authHeader[7:]
	}
	if cookie, err := c.Cookie(AccessCookieName); err == nil {
		return cookie
	}
	return ""
}

func RefreshTokenFromRequest(c *gin.Context) string {
	if cookie, err := c.Cookie(RefreshCookieName); err == nil {
		return cookie
	}
	return ""
}
