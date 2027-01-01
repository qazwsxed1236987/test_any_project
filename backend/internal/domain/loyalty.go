package domain

// maxRuleValue 是集點方案每個數字的上限,避免多打幾個 0。
const maxRuleValue = 10_000

// LoyaltyRule 是集點方案,全店只有一份,由店長控制。
type LoyaltyRule struct {
	Earning       bool `json:"earning"`       // 開放集點
	Redeeming     bool `json:"redeeming"`     // 開放折抵
	SpendPerPoint int  `json:"spendPerPoint"` // 每滿幾元得 1 點
	RedeemPoints  int  `json:"redeemPoints"`  // 每幾點…
	RedeemAmount  int  `json:"redeemAmount"`  // …折幾元
}

// PointsFor 回傳實付 paid 元可以得到幾點,不足 1 點的部分捨去。
func (r LoyaltyRule) PointsFor(paid int) int {
	if !r.Earning {
		return 0
	}
	return paid / r.SpendPerPoint
}

// DiscountFor 回傳用掉 points 點可以折幾元。balance 是會員目前的點數,due 是折抵前的應收金額。
func (r LoyaltyRule) DiscountFor(points, balance, due int) (int, error) {
	if points == 0 {
		return 0, nil
	}
	if !r.Redeeming {
		return 0, Conflict("目前沒有開放點數折抵")
	}
	if points < 0 || points%r.RedeemPoints != 0 {
		return 0, Invalid("折抵的點數需為 %d 的倍數", r.RedeemPoints)
	}
	if points > balance {
		return 0, Conflict("點數不足,目前剩 %d 點", balance)
	}
	discount := points / r.RedeemPoints * r.RedeemAmount
	if discount > due {
		return 0, Invalid("點數折抵不能超過應收的 %d 元", due)
	}
	return discount, nil
}

// PayingMember 是結帳時要集點的會員,以及當下的集點方案。
type PayingMember struct {
	Member Member
	Rule   LoyaltyRule
}

// Validate 檢查集點方案。
func (r LoyaltyRule) Validate() error {
	for _, n := range []int{r.SpendPerPoint, r.RedeemPoints, r.RedeemAmount} {
		if n < 1 || n > maxRuleValue {
			return Invalid("集點方案的金額與點數需介於 1 到 %d", maxRuleValue)
		}
	}
	// 花這麼多錢才存得到一次折抵。折的比花的還多,一定是打錯數字。
	if spend := r.SpendPerPoint * r.RedeemPoints; r.RedeemAmount > spend {
		return Invalid("花 %d 元就能折 %d 元,回饋比消費還多,請確認數字", spend, r.RedeemAmount)
	}
	return nil
}
