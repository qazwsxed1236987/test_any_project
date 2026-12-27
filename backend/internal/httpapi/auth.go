package httpapi

import (
	"context"
	"net"
	"net/http"
	"slices"
	"time"

	"snackpos/internal/domain"
	"snackpos/internal/service"
)

const sessionCookie = "snackpos_session"

// 各路由允許的角色。
var (
	anyRole   = []domain.Role{domain.RoleAdmin, domain.RoleStaff, domain.RoleKitchen}
	floorRole = []domain.Role{domain.RoleAdmin, domain.RoleStaff}
	adminRole = []domain.Role{domain.RoleAdmin}
)

// userKey 是自訂型別,避免和其他套件放進 context 的鍵相撞。
type userKey struct{}

// currentUser 取出 allow 放進 context 的使用者。
func currentUser(r *http.Request) domain.User {
	user, _ := r.Context().Value(userKey{}).(domain.User)
	return user
}

// allow 是權限檢查的 middleware:先確認登入,再確認角色。
func (a *api) allow(roles []domain.Role, h handlerFunc) http.HandlerFunc {
	return a.handle(func(w http.ResponseWriter, r *http.Request) error {
		user, err := a.svc.Authenticate(r.Context(), sessionToken(r))
		if err != nil {
			return err
		}
		if !slices.Contains(roles, user.Role) {
			return domain.Forbidden("你的帳號沒有這個權限")
		}
		return h(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// setSessionCookie 設定登入 cookie。maxAge < 0 代表刪除。
func setSessionCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,                    // JavaScript 讀不到,降低 XSS 偷走權杖的風險
		SameSite: http.SameSiteStrictMode, // 其他網站發出的請求不帶這個 cookie
		Secure:   r.TLS != nil,            // 走 HTTPS 時,瀏覽器只在 HTTPS 送出
	})
}

// clientAddress 取得來源 IP(不含連接埠)。
// 不讀 X-Forwarded-For:本系統前面沒有反向代理,那個標頭任何人都能偽造。
func clientAddress(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (a *api) startSession(w http.ResponseWriter, r *http.Request, session service.Session, err error) error {
	if err != nil {
		return err
	}
	setSessionCookie(w, r, session.Token, int(service.SessionLifetime/time.Second))
	a.writeJSON(w, http.StatusOK, session.User)
	return nil
}

type authStatus struct {
	SetupRequired bool         `json:"setupRequired"`
	User          *domain.User `json:"user"` // 未登入時是 null
}

// status 讓前端決定要顯示設定、登入或主畫面。
func (a *api) status(w http.ResponseWriter, r *http.Request) error {
	needed, err := a.svc.NeedsSetup(r.Context())
	if err != nil {
		return err
	}
	result := authStatus{SetupRequired: needed}
	if token := sessionToken(r); token != "" {
		user, err := a.svc.Authenticate(r.Context(), token)
		switch {
		case err == nil:
			result.User = &user
		case !isUnauthorized(err):
			return err
		}
	}
	a.writeJSON(w, http.StatusOK, result)
	return nil
}

func (a *api) setup(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Code        string `json:"code"`
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
		Password    string `json:"password"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	session, err := a.svc.Setup(r.Context(), in.Code, service.UserInput{
		Username:    in.Username,
		DisplayName: in.DisplayName,
		Password:    in.Password,
	}, clientAddress(r))
	return a.startSession(w, r, session, err)
}

func (a *api) login(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	session, err := a.svc.Login(r.Context(), in.Username, in.Password, clientAddress(r))
	return a.startSession(w, r, session, err)
}

func (a *api) logout(w http.ResponseWriter, r *http.Request) error {
	if err := a.svc.Logout(r.Context(), sessionToken(r)); err != nil {
		return err
	}
	setSessionCookie(w, r, "", -1)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (a *api) changePassword(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Current string `json:"current"`
		Next    string `json:"next"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	if err := a.svc.ChangePassword(r.Context(), sessionToken(r), in.Current, in.Next); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- 帳號管理(店長) ----

func (a *api) listUsers(w http.ResponseWriter, r *http.Request) error {
	users, err := a.svc.Users(r.Context())
	return respond(a, w, http.StatusOK, users, err)
}

func (a *api) createUser(w http.ResponseWriter, r *http.Request) error {
	var in service.UserInput
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	user, err := a.svc.CreateUser(r.Context(), in)
	return respond(a, w, http.StatusCreated, user, err)
}

func (a *api) updateUser(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in service.UserInput
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	user, err := a.svc.UpdateUser(r.Context(), currentUser(r).ID, id, in)
	return respond(a, w, http.StatusOK, user, err)
}
