package service

import (
	"context"
	"strconv"
	"strings"
	"time"

	"snackpos/internal/domain"
)

const (
	memberListLimit = 50  // 名單一次最多列幾位,再多就用搜尋縮小範圍
	pointEntryLimit = 100 // 一位會員最多列出最近幾筆點數紀錄

	// 同一個帳號查會員的次數上限。尖峰時段用不完,但足以擋下「一個號碼一個號碼試」把名單湊出來。
	memberLookups      = 60
	memberLookupWindow = time.Minute
)

// MemberRepository 是會員、點數紀錄與集點方案的資料存取能力。
type MemberRepository interface {
	// SearchMembers 用手機號碼或稱呼的一部分找會員,新加入的在前,最多列出 limit 位;空字串代表不限條件。
	SearchMembers(ctx context.Context, keyword string, limit int) (domain.MemberList, error)
	// MemberSummary 的 Worth 依照 rule 的折抵規則計算。
	MemberSummary(ctx context.Context, rule domain.LoyaltyRule) (domain.MemberSummary, error)
	GetMember(ctx context.Context, id int64) (domain.Member, error)
	GetMemberByPhone(ctx context.Context, phone string) (domain.Member, error)
	CreateMember(ctx context.Context, member *domain.Member) error
	UpdateMember(ctx context.Context, member domain.Member) error
	DeleteMember(ctx context.Context, id int64) error

	AddPointEntry(ctx context.Context, entry domain.PointEntry) error
	// ListPointEntries 回傳某位會員最近的點數紀錄,新的在前,最多 limit 筆。
	ListPointEntries(ctx context.Context, memberID int64, limit int) ([]domain.PointEntry, error)
	CountPointEntries(ctx context.Context, memberID int64) (int, error)

	GetLoyaltyRule(ctx context.Context) (domain.LoyaltyRule, error)
	UpdateLoyaltyRule(ctx context.Context, rule domain.LoyaltyRule) error
}

// MemberInput 是加入或修改會員的資料。
//
// 裡面沒有點數:點數只能經由消費、折抵或店長調整改變,每次都會留下紀錄。
type MemberInput struct {
	Phone string `json:"phone"`
	Name  string `json:"name"`
}

// limitLookups 限制查詢次數。actorID 是操作的帳號。
func (s *Service) limitLookups(actorID int64) error {
	if !s.lookupLimit.Take(strconv.FormatInt(actorID, 10), s.now()) {
		return domain.TooMany("查詢會員太頻繁,請一分鐘後再試")
	}
	return nil
}

// FindMember 用完整的手機號碼找一位會員,給結帳時使用。
//
// 外場只能這樣查:要先知道號碼,而且一次一位。會員名單是個資,只有店長看得到。
func (s *Service) FindMember(ctx context.Context, actorID int64, phone string) (domain.Member, error) {
	phone, err := domain.ParsePhone(phone)
	if err != nil {
		return domain.Member{}, err
	}
	if err := s.limitLookups(actorID); err != nil {
		return domain.Member{}, err
	}
	return s.store.GetMemberByPhone(ctx, phone)
}

// JoinMember 加入會員。號碼重複時會失敗,等於也能查出誰是會員,所以和查詢共用次數上限。
func (s *Service) JoinMember(ctx context.Context, actorID int64, in MemberInput) (domain.Member, error) {
	member := domain.Member{Phone: in.Phone, Name: in.Name, CreatedAt: s.now()}
	if err := member.Validate(); err != nil {
		return domain.Member{}, err
	}
	if err := s.limitLookups(actorID); err != nil {
		return domain.Member{}, err
	}
	if err := s.store.CreateMember(ctx, &member); err != nil {
		return domain.Member{}, err
	}
	s.publish(TopicMembers)
	return member, nil
}

// Members 回傳會員名單,可以用手機號碼或稱呼的一部分搜尋。
func (s *Service) Members(ctx context.Context, keyword string) (domain.MemberList, error) {
	var list domain.MemberList
	// 名單和總人數是兩次查詢,放在同一個交易才對得起來。
	err := s.store.InTx(ctx, func(repo Repository) (err error) {
		list, err = repo.SearchMembers(ctx, strings.TrimSpace(keyword), memberListLimit)
		return err
	})
	return list, err
}

// MemberSummary 回傳會員人數、還沒用掉的總點數,以及這些點數可以折抵幾元。
// rule 是用來估算的方案;nil 代表目前的方案。
func (s *Service) MemberSummary(ctx context.Context, rule *domain.LoyaltyRule) (domain.MemberSummary, error) {
	var summary domain.MemberSummary
	err := s.store.InTx(ctx, func(repo Repository) error {
		if rule == nil {
			current, err := repo.GetLoyaltyRule(ctx)
			if err != nil {
				return err
			}
			rule = &current
		}
		if err := rule.Validate(); err != nil {
			return err
		}
		var err error
		summary, err = repo.MemberSummary(ctx, *rule)
		return err
	})
	return summary, err
}

// modifyMember 是修改會員的共用骨架:交易內讀出會員 → 套用變更 → 重新讀出結果。
func (s *Service) modifyMember(ctx context.Context, id int64, change func(repo Repository, member domain.Member) error) (domain.Member, error) {
	var result domain.Member
	err := s.store.InTx(ctx, func(repo Repository) error {
		member, err := repo.GetMember(ctx, id)
		if err != nil {
			return err
		}
		if err := change(repo, member); err != nil {
			return err
		}
		result, err = repo.GetMember(ctx, id)
		return err
	})
	if err != nil {
		return domain.Member{}, err
	}
	s.publish(TopicMembers)
	return result, nil
}

// UpdateMember 修改手機號碼與稱呼,點數不變。
func (s *Service) UpdateMember(ctx context.Context, id int64, in MemberInput) (domain.Member, error) {
	return s.modifyMember(ctx, id, func(repo Repository, member domain.Member) error {
		member.Phone, member.Name = in.Phone, in.Name
		if err := member.Validate(); err != nil {
			return err
		}
		return repo.UpdateMember(ctx, member)
	})
}

// AdjustPoints 由店長手動增減點數。actorID 是執行操作的店長。
func (s *Service) AdjustPoints(ctx context.Context, actorID, id int64, adjustment domain.PointAdjustment) (domain.Member, error) {
	return s.modifyMember(ctx, id, func(repo Repository, member domain.Member) error {
		// 餘額在同一個交易內讀取與檢查,兩台裝置同時扣點也不會變成負數。
		if err := adjustment.Validate(member.Points); err != nil {
			return err
		}
		return repo.AddPointEntry(ctx, domain.PointEntry{
			MemberID:  id,
			UserID:    actorID,
			Kind:      domain.PointAdjust,
			Points:    adjustment.Points,
			Reason:    adjustment.Reason,
			CreatedAt: s.now(),
		})
	})
}

// payingMember 查出結帳要集點的會員與目前的集點方案;phone 是空字串時回傳 nil。
//
// 要在結帳的交易內呼叫:查到的點數才會是最新的,同一位會員的點數不會被兩張單重複折抵。
func payingMember(ctx context.Context, repo Repository, phone string) (*domain.PayingMember, error) {
	if phone == "" {
		return nil, nil
	}
	phone, err := domain.ParsePhone(phone)
	if err != nil {
		return nil, err
	}
	member, err := repo.GetMemberByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	rule, err := repo.GetLoyaltyRule(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.PayingMember{Member: member, Rule: rule}, nil
}

// addOrderPoints 把訂單用掉與得到的點數寫進紀錄。
func addOrderPoints(ctx context.Context, repo Repository, actorID int64, order domain.Order, now time.Time) error {
	if order.MemberID == nil {
		return nil
	}
	for _, change := range []struct {
		kind   domain.PointKind
		points int
	}{
		{domain.PointRedeem, -order.PointsUsed},
		{domain.PointEarn, order.PointsEarned},
	} {
		if change.points == 0 {
			continue
		}
		err := repo.AddPointEntry(ctx, domain.PointEntry{
			MemberID:  *order.MemberID,
			OrderID:   &order.ID,
			UserID:    actorID,
			Kind:      change.kind,
			Points:    change.points,
			CreatedAt: now,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// DeleteMember 刪除會員的手機號碼、稱呼與點數紀錄,無法復原。訂單與營業額不受影響。
func (s *Service) DeleteMember(ctx context.Context, id int64) error {
	if err := s.store.DeleteMember(ctx, id); err != nil {
		return err
	}
	s.publish(TopicMembers)
	return nil
}

// PointHistory 回傳某位會員目前的資料與最近的點數紀錄。
func (s *Service) PointHistory(ctx context.Context, id int64) (domain.PointHistory, error) {
	var history domain.PointHistory
	// 放在同一個交易,餘額和紀錄才會是同一個時間點的。
	err := s.store.InTx(ctx, func(repo Repository) (err error) {
		if history.Member, err = repo.GetMember(ctx, id); err != nil {
			return err
		}
		if history.Entries, err = repo.ListPointEntries(ctx, id, pointEntryLimit); err != nil {
			return err
		}
		history.Total, err = repo.CountPointEntries(ctx, id)
		return err
	})
	if err != nil {
		return domain.PointHistory{}, err
	}
	return history, nil
}

// LoyaltyRule 回傳目前的集點方案。
func (s *Service) LoyaltyRule(ctx context.Context) (domain.LoyaltyRule, error) {
	return s.store.GetLoyaltyRule(ctx)
}

// SaveLoyaltyRule 修改集點方案,從下一筆結帳開始生效。
func (s *Service) SaveLoyaltyRule(ctx context.Context, rule domain.LoyaltyRule) (domain.LoyaltyRule, error) {
	if err := rule.Validate(); err != nil {
		return domain.LoyaltyRule{}, err
	}
	if err := s.store.UpdateLoyaltyRule(ctx, rule); err != nil {
		return domain.LoyaltyRule{}, err
	}
	s.publish(TopicMembers)
	return rule, nil
}
