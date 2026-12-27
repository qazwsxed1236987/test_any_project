package service_test

import (
	"errors"
	"testing"
	"time"

	"snackpos/internal/domain"
	"snackpos/internal/service"
)

const fixturePassword = "fixture-password-1"

func TestSessionExpiresAndResetPassword(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	_, err := f.svc.CreateUser(ctx, service.UserInput{
		Username: "amy", DisplayName: "Amy", Role: domain.RoleStaff, Active: true, Password: fixturePassword,
	})
	if err != nil {
		t.Fatal(err)
	}
	session, err := f.svc.Login(ctx, "amy", fixturePassword, "10.0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	f.clock = f.clock.Add(service.SessionLifetime - time.Minute)
	if _, err := f.svc.Authenticate(ctx, session.Token); err != nil {
		t.Errorf("到期前應有效: %v", err)
	}
	f.clock = f.clock.Add(2 * time.Minute)
	if _, err := f.svc.Authenticate(ctx, session.Token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("到期後應失效: %v", err)
	}

	temporary, err := f.svc.ResetPassword(ctx, "AMY")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Login(ctx, "amy", fixturePassword, "10.0.0.3"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("舊密碼應失效: %v", err)
	}
	if _, err := f.svc.Login(ctx, "amy", temporary, "10.0.0.3"); err != nil {
		t.Errorf("臨時密碼應可登入: %v", err)
	}
	if _, err := f.svc.ResetPassword(ctx, "nobody"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("不存在的帳號: %v", err)
	}
}

func TestLoginLimitResetsAfterWindow(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	for range 5 {
		f.svc.Login(ctx, "ghost", "x", "10.0.0.9")
	}
	if _, err := f.svc.Login(ctx, "ghost", "x", "10.0.0.9"); !errors.Is(err, domain.ErrTooMany) {
		t.Errorf("err = %v,預期 ErrTooMany", err)
	}
	f.clock = f.clock.Add(6 * time.Minute)
	if _, err := f.svc.Login(ctx, "ghost", "x", "10.0.0.9"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("時間過後應可再試: %v", err)
	}
}
