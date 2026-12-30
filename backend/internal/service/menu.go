package service

import (
	"context"
	"slices"

	"snackpos/internal/domain"
)

// Menu 回傳完整菜單。
func (s *Service) Menu(ctx context.Context) (domain.Menu, error) {
	categories, err := s.store.ListCategories(ctx)
	if err != nil {
		return domain.Menu{}, err
	}
	items, err := s.store.ListMenuItems(ctx)
	if err != nil {
		return domain.Menu{}, err
	}
	return domain.Menu{Categories: categories, Items: items, MaxNoteLength: maxNoteRunes}, nil
}

// SaveMenuItem 新增(ID 為 0)或更新品項。
func (s *Service) SaveMenuItem(ctx context.Context, item domain.MenuItem) (domain.MenuItem, error) {
	if err := item.Validate(); err != nil {
		return domain.MenuItem{}, err
	}
	err := s.store.InTx(ctx, func(repo Repository) error {
		categories, err := repo.ListCategories(ctx)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(categories, func(c domain.Category) bool { return c.ID == item.CategoryID }) {
			return domain.Invalid("分類不存在")
		}
		if item.ID == 0 {
			return repo.CreateMenuItem(ctx, &item)
		}
		return repo.UpdateMenuItem(ctx, item)
	})
	if err != nil {
		return domain.MenuItem{}, err
	}
	s.publish(TopicMenu)
	return item, nil
}
