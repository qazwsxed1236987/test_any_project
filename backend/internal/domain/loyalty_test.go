package domain

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

// 預設方案:每滿 20 元得 1 點,1 點折 1 元。
var defaultRule = LoyaltyRule{Earning: true, Redeeming: true, SpendPerPoint: 20, RedeemPoints: 1, RedeemAmount: 1}

// 集點卡形式:每滿 50 元得 1 點,10 點折 25 元。
var cardRule = LoyaltyRule{Earning: true, Redeeming: true, SpendPerPoint: 50, RedeemPoints: 10, RedeemAmount: 25}

func TestPointsFor(t *testing.T) {
	closed := defaultRule
	closed.Earning = false
	tests := []struct {
		name string
		rule LoyaltyRule
		paid int
		want int
	}{
		{"全額折抵", defaultRule, 0, 0},
		{"差 1 元", defaultRule, 19, 0},
		{"剛好", defaultRule, 20, 1},
		{"零頭捨去", defaultRule, 99, 4},
		{"100 元得 5 點", defaultRule, 100, 5},
		{"改成每滿 50 元後得 2 點", cardRule, 100, 2},
		{"沒有開放集點", closed, 100, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.rule.PointsFor(tt.paid); got != tt.want {
				t.Errorf("實付 %d 元得 %d 點,預期 %d", tt.paid, got, tt.want)
			}
		})
	}
}

// 訂單餐點金額是 90 元(見 newOrder)。
func TestCheckoutWithMember(t *testing.T) {
	closed := defaultRule
	closed.Redeeming = false
	noEarning := defaultRule
	noEarning.Earning = false
	due := func(n int) *int { return &n }

	tests := []struct {
		name    string
		rule    LoyaltyRule
		balance int // 結帳前的點數
		payment Payment
		wantErr error

		total, pointsDiscount, earned, left int // 應收、點數折抵金額、得到的點數、剩餘點數
	}{
		{name: "只集點", rule: defaultRule, balance: 3, payment: Payment{},
			total: 90, earned: 4, left: 7},
		{name: "先折扣再折點數,用實付金額給點", rule: defaultRule, balance: 12, payment: Payment{Discount: 10, UsePoints: 12},
			total: 68, pointsDiscount: 12, earned: 3, left: 3},
		{name: "折到 0 元就不給點", rule: defaultRule, balance: 100, payment: Payment{UsePoints: 90},
			total: 0, pointsDiscount: 90, earned: 0, left: 10},
		{name: "折扣加點數剛好折完", rule: defaultRule, balance: 100, payment: Payment{Discount: 50, UsePoints: 40},
			total: 0, pointsDiscount: 40, earned: 0, left: 60},
		{name: "集點卡:20 點折 50 元", rule: cardRule, balance: 25, payment: Payment{UsePoints: 20},
			total: 40, pointsDiscount: 50, earned: 0, left: 5},
		{name: "關閉集點仍可折抵", rule: noEarning, balance: 12, payment: Payment{UsePoints: 12},
			total: 78, pointsDiscount: 12, earned: 0, left: 0},
		{name: "畫面金額相符", rule: defaultRule, balance: 12, payment: Payment{UsePoints: 12, ExpectedTotal: due(78)},
			total: 78, pointsDiscount: 12, earned: 3, left: 3},

		{name: "畫面金額不符", rule: defaultRule, balance: 12, payment: Payment{UsePoints: 12, ExpectedTotal: due(90)}, wantErr: ErrConflict},
		{name: "點數不夠", rule: defaultRule, balance: 11, payment: Payment{UsePoints: 12}, wantErr: ErrConflict},
		{name: "折超過應收", rule: defaultRule, balance: 100, payment: Payment{UsePoints: 91}, wantErr: ErrInvalid},
		{name: "折扣後才超過應收", rule: defaultRule, balance: 100, payment: Payment{Discount: 50, UsePoints: 41}, wantErr: ErrInvalid},
		{name: "不是倍數", rule: cardRule, balance: 25, payment: Payment{UsePoints: 15}, wantErr: ErrInvalid},
		{name: "負的點數", rule: defaultRule, balance: 12, payment: Payment{UsePoints: -1}, wantErr: ErrInvalid},
		{name: "關閉折抵", rule: closed, balance: 12, payment: Payment{UsePoints: 12}, wantErr: ErrConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := newOrder()
			tt.payment.Method = PayCard
			member := PayingMember{Member: Member{ID: 7, Points: tt.balance}, Rule: tt.rule}
			err := o.Checkout(tt.payment, &member, time.Now())

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v,預期 %v", err, tt.wantErr)
				}
				if !reflect.DeepEqual(o, newOrder()) {
					t.Fatalf("結帳失敗時訂單不該被修改: %+v", o)
				}
				return
			}
			if err != nil {
				t.Fatalf("不預期的錯誤: %v", err)
			}
			if o.Total != tt.total || o.PointsUsed != tt.payment.UsePoints || o.PointsDiscount != tt.pointsDiscount || o.PointsEarned != tt.earned {
				t.Errorf("應收 %d、用 %d 點、折 %d 元、得 %d 點", o.Total, o.PointsUsed, o.PointsDiscount, o.PointsEarned)
			}
			if o.MemberID == nil || *o.MemberID != 7 || o.PointsBalance == nil || *o.PointsBalance != tt.left {
				t.Errorf("會員 %v、剩餘 %v,預期 7、%d", o.MemberID, o.PointsBalance, tt.left)
			}
			if o.Subtotal-o.Discount-o.PointsDiscount != o.Total {
				t.Errorf("金額對不起來: %+v", o)
			}
		})
	}
}

func TestCheckoutPointsNeedMember(t *testing.T) {
	o := newOrder()
	if err := o.Checkout(Payment{Method: PayCard, UsePoints: 1}, nil, time.Now()); !errors.Is(err, ErrInvalid) {
		t.Errorf("沒有會員卻要折抵: %v", err)
	}
	if err := o.Checkout(Payment{Method: PayCard}, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if o.MemberID != nil || o.PointsBalance != nil || o.PointsEarned != 0 {
		t.Errorf("沒有會員就不該有點數: %+v", o)
	}
}
