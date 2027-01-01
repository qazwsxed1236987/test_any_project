package httpapi

import (
	"net/http"
	"strconv"

	"snackpos/internal/domain"
	"snackpos/internal/service"
)

// ---- 集點方案 ----

func (a *api) getLoyaltyRule(w http.ResponseWriter, r *http.Request) error {
	rule, err := a.svc.LoyaltyRule(r.Context())
	return respond(a, w, http.StatusOK, rule, err)
}

func (a *api) updateLoyaltyRule(w http.ResponseWriter, r *http.Request) error {
	var in domain.LoyaltyRule
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	rule, err := a.svc.SaveLoyaltyRule(r.Context(), in)
	return respond(a, w, http.StatusOK, rule, err)
}

// ---- 會員:結帳時使用 ----

// lookupMember 用完整的手機號碼查一位會員。
//
// 號碼放在 ? 後面而不是路徑裡:logRequests 只記錄路徑,號碼才不會寫進紀錄檔。
func (a *api) lookupMember(w http.ResponseWriter, r *http.Request) error {
	member, err := a.svc.FindMember(r.Context(), currentUser(r).ID, r.URL.Query().Get("phone"))
	return respond(a, w, http.StatusOK, member, err)
}

func (a *api) createMember(w http.ResponseWriter, r *http.Request) error {
	var in service.MemberInput
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	member, err := a.svc.JoinMember(r.Context(), currentUser(r).ID, in)
	return respond(a, w, http.StatusCreated, member, err)
}

// ---- 會員管理(店長) ----

func (a *api) listMembers(w http.ResponseWriter, r *http.Request) error {
	members, err := a.svc.Members(r.Context(), r.URL.Query().Get("q"))
	return respond(a, w, http.StatusOK, members, err)
}

// memberSummary 回傳會員總計。網址帶了集點方案的三個數字時,改用它來估算,
// 店長儲存新方案之前就能看到影響。
func (a *api) memberSummary(w http.ResponseWriter, r *http.Request) error {
	var rule *domain.LoyaltyRule
	if r.URL.RawQuery != "" {
		rule = &domain.LoyaltyRule{}
		for name, field := range map[string]*int{
			"spendPerPoint": &rule.SpendPerPoint,
			"redeemPoints":  &rule.RedeemPoints,
			"redeemAmount":  &rule.RedeemAmount,
		} {
			n, err := strconv.Atoi(r.URL.Query().Get(name))
			if err != nil {
				return domain.Invalid("集點方案的金額與點數需為整數")
			}
			*field = n
		}
	}
	summary, err := a.svc.MemberSummary(r.Context(), rule)
	return respond(a, w, http.StatusOK, summary, err)
}

func (a *api) updateMember(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in service.MemberInput
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	member, err := a.svc.UpdateMember(r.Context(), id, in)
	return respond(a, w, http.StatusOK, member, err)
}

func (a *api) deleteMember(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := a.svc.DeleteMember(r.Context(), id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (a *api) pointHistory(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	entries, err := a.svc.PointHistory(r.Context(), id)
	return respond(a, w, http.StatusOK, entries, err)
}

func (a *api) adjustPoints(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in domain.PointAdjustment
	if err := decodeJSON(w, r, &in); err != nil {
		return err
	}
	member, err := a.svc.AdjustPoints(r.Context(), currentUser(r).ID, id, in)
	return respond(a, w, http.StatusOK, member, err)
}
