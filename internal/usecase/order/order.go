// Package order manages the orders.
package order

import (
	"context"
	"errors"
	"fmt"

	"shoestore/internal/entity"
)

type Repo interface {
	List(ctx context.Context) ([]entity.Order, error)
	Save(ctx context.Context, data entity.OrderData) error
	Delete(ctx context.Context, id int) error
	Articles(ctx context.Context) (map[string]bool, error)
}

type UseCase struct {
	repo Repo
}

func New(repo Repo) *UseCase { return &UseCase{repo: repo} }

func (uc *UseCase) List(ctx context.Context, actor *entity.User) ([]entity.Order, error) {
	if !actor.CanSearch() {
		return nil, errors.New("заказы доступны менеджеру и администратору")
	}
	orders, err := uc.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	return orders, nil
}

func (uc *UseCase) Save(ctx context.Context, actor *entity.User, in entity.OrderInput) error {
	if !actor.IsAdmin() {
		return entity.ErrForbidden
	}
	known, err := uc.repo.Articles(ctx)
	if err != nil {
		return fmt.Errorf("save order: %w", err)
	}
	lines, err := parseComposition(in.Composition, known)
	if err != nil {
		return err
	}
	if in.StatusID == 0 || in.PickupPointID == 0 {
		return entity.Inputf("Выберите статус заказа и адрес пункта выдачи из выпадающих списков.")
	}
	orderedOn, deliverOn, err := parseDates(in.OrderedOn, in.DeliverOn)
	if err != nil {
		return err
	}

	data := entity.OrderData{
		ID: in.ID, UserID: actor.ID, StatusID: in.StatusID, PickupPointID: in.PickupPointID,
		OrderedOn: orderedOn, DeliverOn: deliverOn, Lines: lines,
	}
	err = uc.repo.Save(ctx, data)
	if errors.Is(err, entity.ErrNotFound) {
		return entity.Inputf("Заказа № %d уже нет в базе. Обновите список.", in.ID)
	}
	if err != nil {
		return fmt.Errorf("save order: %w", err)
	}
	return nil
}

func (uc *UseCase) Delete(ctx context.Context, actor *entity.User, id int) error {
	if !actor.IsAdmin() {
		return entity.ErrForbidden
	}
	if err := uc.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete order: %w", err)
	}
	return nil
}
