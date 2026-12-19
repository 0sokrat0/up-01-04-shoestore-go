package usecase

import (
	"context"
	"errors"
	"fmt"

	"shoestore/internal/entity"
)

// OrderUseCase manages the orders.
type OrderUseCase struct {
	repo OrderRepo
}

// NewOrders creates the order use case.
func NewOrders(repo OrderRepo) *OrderUseCase { return &OrderUseCase{repo: repo} }

// List returns all orders for the manager and the administrator.
func (uc *OrderUseCase) List(ctx context.Context, actor *entity.User) ([]entity.Order, error) {
	if !actor.CanSearch() {
		return nil, errors.New("заказы доступны менеджеру и администратору")
	}
	orders, err := uc.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	return orders, nil
}

// Save adds an order of the acting user, or updates the one with in.ID.
func (uc *OrderUseCase) Save(ctx context.Context, actor *entity.User, in entity.OrderInput) error {
	if !actor.IsAdmin() {
		return errForbidden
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

// Delete removes the order together with its items.
func (uc *OrderUseCase) Delete(ctx context.Context, actor *entity.User, id int) error {
	if !actor.IsAdmin() {
		return errForbidden
	}
	if err := uc.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete order: %w", err)
	}
	return nil
}
