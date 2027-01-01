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
