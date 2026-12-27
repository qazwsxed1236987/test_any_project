package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"slices"
	"time"

	"snackpos/internal/auth"
	"snackpos/internal/domain"
)

// SessionLifetime 是一次登入的有效時間,涵蓋一個營業日。
const SessionLifetime = 14 * time.Hour

const (
	loginAttempts   = 5  // 同一來源對同一帳號
	addressAttempts = 30 // 同一來源對所有帳號
	attemptWindow   = 5 * time.Minute
)

// UserRepository 是帳號與工作階段的資料存取能力。
type UserRepository interface {
	CountUsers(ctx context.Context) (int, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	GetUser(ctx context.Context, id int64) (domain.User, error)
	GetUserByName(ctx context.Context, username string) (domain.User, error)
	CreateUser(ctx context.Context, user *domain.User) error
	UpdateUser(ctx context.Context, user domain.User) error

	CreateSession(ctx context.Context, tokenHash string, userID int64, expires time.Time) error
	SessionUser(ctx context.Context, tokenHash string, now time.Time) (domain.User, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	DeleteUserSessions(ctx context.Context, userID int64, keepHash string) error
	DeleteExpiredSessions(ctx context.Context, now time.Time) error
}

// Session 是登入成功的結果。Token 只在這裡出現一次,資料庫只留雜湊。
type Session struct {
	Token   string
	Expires time.Time
	User    domain.User
}

// UserInput 是新增或修改帳號的資料。
type UserInput struct {
	Username    string      `json:"username"`
	DisplayName string      `json:"displayName"`
	Role        domain.Role `json:"role"`
	Active      bool        `json:"active"`
	Password    string      `json:"password"` // 修改時留空代表不改密碼
}

var errBadLogin = domain.Unauthorized("帳號或密碼錯誤")

// newSession 建立工作階段並寫入資料庫。
func (s *Service) newSession(ctx context.Context, repo Repository, user domain.User) (Session, error) {
	now := s.now()
	session := Session{Token: auth.NewToken(), Expires: now.Add(SessionLifetime), User: user}
	if err := repo.DeleteExpiredSessions(ctx, now); err != nil {
		return Session{}, err
	}
	err := repo.CreateSession(ctx, auth.HashToken(session.Token), user.ID, session.Expires)
	return session, err
}

// Login 驗證帳密。source 是來源位址,用於限制嘗試次數。
func (s *Service) Login(ctx context.Context, username, password, source string) (Session, error) {
	username = domain.NormalizeUsername(username)
	key := source + "|" + username
	now := s.now()
	if !s.addressLimit.Take(source, now) || !s.loginLimit.Take(key, now) {
		return Session{}, domain.TooMany("嘗試次數過多,請 %d 分鐘後再試", int(attemptWindow.Minutes()))
	}

	// 密碼雜湊很慢,故意放在交易外面,避免長時間鎖住資料庫。
	user, err := s.store.GetUserByName(ctx, username)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		// 帳號不存在也照樣算一次雜湊,讓回應時間差不多,
		// 避免別人藉由快慢猜出哪些帳號存在。
		auth.VerifyPassword(s.decoyHash, password)
		return Session{}, errBadLogin
	case err != nil:
		return Session{}, err
	}
	if !auth.VerifyPassword(user.PasswordHash, password) || !user.Active {
		return Session{}, errBadLogin
	}
	s.loginLimit.Reset(key)

	var session Session
	err = s.store.InTx(ctx, func(repo Repository) (err error) {
		// 驗證期間帳號可能被停用或改密碼,在交易內再確認一次。
		current, err := repo.GetUser(ctx, user.ID)
		if err != nil {
			return err
		}
		if !current.Active || current.PasswordHash != user.PasswordHash {
			return errBadLogin
		}
		session, err = s.newSession(ctx, repo, current)
		return err
	})
	return session, err
}

// Authenticate 由權杖找出目前使用者。每個需要登入的請求都會呼叫。
func (s *Service) Authenticate(ctx context.Context, token string) (domain.User, error) {
	if token == "" {
		return domain.User{}, domain.Unauthorized("請先登入")
	}
	user, err := s.store.SessionUser(ctx, auth.HashToken(token), s.now())
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, domain.Unauthorized("登入已過期,請重新登入")
	}
	return user, err
}

// Logout 讓權杖失效。
func (s *Service) Logout(ctx context.Context, token string) error {
	return s.store.DeleteSession(ctx, auth.HashToken(token))
}

// NeedsSetup 回報是否還沒有任何帳號。
func (s *Service) NeedsSetup(ctx context.Context) (bool, error) {
	n, err := s.store.CountUsers(ctx)
	return n == 0, err
}

// PrepareSetup 在沒有任何帳號時產生設定代碼(否則回傳空字串)。
//
// 代碼只顯示在伺服器的終端機:能看到的人才能建立第一個店長帳號,
// 避免同一網路的其他人搶先註冊。
func (s *Service) PrepareSetup(ctx context.Context) (string, error) {
	needed, err := s.NeedsSetup(ctx)
	if err != nil || !needed {
		return "", err
	}
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	if s.setupCode == "" {
		s.setupCode = auth.NewSetupCode()
	}
	return s.setupCode, nil
}

// Setup 建立第一個店長帳號並直接登入。
func (s *Service) Setup(ctx context.Context, code string, in UserInput, source string) (Session, error) {
	if !s.addressLimit.Take("setup|"+source, s.now()) {
		return Session{}, domain.TooMany("嘗試次數過多,請稍後再試")
	}
	s.setupMu.Lock()
	expected := auth.NormalizeCode(s.setupCode)
	s.setupMu.Unlock()
	if expected == "" || subtle.ConstantTimeCompare([]byte(auth.NormalizeCode(code)), []byte(expected)) != 1 {
		return Session{}, domain.Forbidden("設定代碼錯誤,請查看伺服器視窗顯示的代碼")
	}
	in.Role, in.Active = domain.RoleAdmin, true
	user, err := s.buildUser(in)
	if err != nil {
		return Session{}, err
	}
	var session Session
	err = s.store.InTx(ctx, func(repo Repository) error {
		n, err := repo.CountUsers(ctx)
		if err != nil {
			return err
		}
		if n > 0 {
			return domain.Conflict("系統已完成設定,請直接登入")
		}
		if err := repo.CreateUser(ctx, &user); err != nil {
			return err
		}
		session, err = s.newSession(ctx, repo, user)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	s.setupMu.Lock()
	s.setupCode = ""
	s.setupMu.Unlock()
	return session, nil
}

// buildUser 驗證輸入並算好密碼雜湊,產生新帳號。
func (s *Service) buildUser(in UserInput) (domain.User, error) {
	user := domain.User{
		Username:    in.Username,
		DisplayName: in.DisplayName,
		Role:        in.Role,
		Active:      in.Active,
		CreatedAt:   s.now(),
	}
	if err := user.Validate(); err != nil {
		return domain.User{}, err
	}
	if err := domain.ValidatePassword(user.Username, in.Password); err != nil {
		return domain.User{}, err
	}
	var err error
	user.PasswordHash, err = s.hasher.Hash(in.Password)
	return user, err
}

// Users 回傳所有帳號。
func (s *Service) Users(ctx context.Context) ([]domain.User, error) {
	return s.store.ListUsers(ctx)
}

// CreateUser 由店長新增帳號。
func (s *Service) CreateUser(ctx context.Context, in UserInput) (domain.User, error) {
	user, err := s.buildUser(in)
	if err != nil {
		return domain.User{}, err
	}
	err = s.store.InTx(ctx, func(repo Repository) error {
		return repo.CreateUser(ctx, &user)
	})
	return user, err
}

// UpdateUser 由店長修改帳號。actorID 是執行操作的店長。
func (s *Service) UpdateUser(ctx context.Context, actorID, id int64, in UserInput) (domain.User, error) {
	current, err := s.store.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	updated := current
	updated.DisplayName, updated.Role, updated.Active = in.DisplayName, in.Role, in.Active
	if err := updated.Validate(); err != nil {
		return domain.User{}, err
	}
	if actorID == id && (!updated.Active || updated.Role != domain.RoleAdmin) {
		return domain.User{}, domain.Conflict("不能停用自己或取消自己的店長權限")
	}
	newHash := ""
	if in.Password != "" {
		if actorID == id {
			return domain.User{}, domain.Conflict("請到「帳號」畫面修改自己的密碼")
		}
		if err := domain.ValidatePassword(updated.Username, in.Password); err != nil {
			return domain.User{}, err
		}
		if newHash, err = s.hasher.Hash(in.Password); err != nil {
			return domain.User{}, err
		}
	}

	err = s.store.InTx(ctx, func(repo Repository) error {
		fresh, err := repo.GetUser(ctx, id)
		if err != nil {
			return err
		}
		updated.PasswordHash = fresh.PasswordHash
		if newHash != "" {
			updated.PasswordHash = newHash
		}
		// 系統至少要保留一位啟用中的店長,否則沒有人能管理。
		users, err := repo.ListUsers(ctx)
		if err != nil {
			return err
		}
		otherAdmin := slices.ContainsFunc(users, func(u domain.User) bool {
			return u.ID != id && u.Active && u.Role == domain.RoleAdmin
		})
		if !otherAdmin && (!updated.Active || updated.Role != domain.RoleAdmin) {
			return domain.Conflict("至少要保留一位啟用中的店長")
		}
		if err := repo.UpdateUser(ctx, updated); err != nil {
			return err
		}
		// 密碼、角色或啟用狀態改變時,讓該帳號的裝置重新登入。
		if newHash != "" || updated.Role != fresh.Role || updated.Active != fresh.Active {
			return repo.DeleteUserSessions(ctx, id, "")
		}
		return nil
	})
	if err != nil {
		return domain.User{}, err
	}
	return updated, nil
}

// ChangePassword 讓使用者修改自己的密碼,其他裝置會被登出。
func (s *Service) ChangePassword(ctx context.Context, token, current, next string) error {
	user, err := s.Authenticate(ctx, token)
	if err != nil {
		return err
	}
	key := "password|" + user.Username
	if !s.loginLimit.Take(key, s.now()) {
		return domain.TooMany("嘗試次數過多,請稍後再試")
	}
	if !auth.VerifyPassword(user.PasswordHash, current) {
		// 用 400 而不是 401:目前的登入仍然有效,只是舊密碼打錯。
		return domain.Invalid("目前密碼錯誤")
	}
	s.loginLimit.Reset(key)
	if err := domain.ValidatePassword(user.Username, next); err != nil {
		return err
	}
	hash, err := s.hasher.Hash(next)
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(repo Repository) error {
		user.PasswordHash = hash
		if err := repo.UpdateUser(ctx, user); err != nil {
			return err
		}
		return repo.DeleteUserSessions(ctx, user.ID, auth.HashToken(token))
	})
}

// ResetPassword 給忘記密碼時用(只能在伺服器電腦上以指令執行)。
// 會產生臨時密碼、重新啟用帳號並登出所有裝置。
func (s *Service) ResetPassword(ctx context.Context, username string) (string, error) {
	temporary := auth.NewTemporaryPassword()
	hash, err := s.hasher.Hash(temporary)
	if err != nil {
		return "", err
	}
	err = s.store.InTx(ctx, func(repo Repository) error {
		user, err := repo.GetUserByName(ctx, domain.NormalizeUsername(username))
		if err != nil {
			return err
		}
		user.PasswordHash, user.Active = hash, true
		if err := repo.UpdateUser(ctx, user); err != nil {
			return err
		}
		return repo.DeleteUserSessions(ctx, user.ID, "")
	})
	if err != nil {
		return "", err
	}
	return temporary, nil
}
