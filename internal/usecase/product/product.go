// Package product manages the product list.
package product

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"shoestore/internal/entity"
	"shoestore/pkg/imaging"
)

type Repo interface {
	List(ctx context.Context) ([]entity.Product, error)
	ByArticle(ctx context.Context, article string) (*entity.Product, error)
	InOrders(ctx context.Context, article string) (bool, error)
	Save(ctx context.Context, data entity.ProductData, isNew bool) error
	Delete(ctx context.Context, article string) error
}

type PhotoStorage interface {
	Save(data []byte) (string, error)
	Remove(name string) error
	Path(name string) string
}

const (
	maxPhotoWidth  = 300
	maxPhotoHeight = 200
)

type UseCase struct {
	repo   Repo
	photos PhotoStorage
}

func New(repo Repo, photos PhotoStorage) *UseCase {
	return &UseCase{repo: repo, photos: photos}
}

func (uc *UseCase) List(ctx context.Context) ([]entity.Product, error) {
	products, err := uc.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	return products, nil
}

func (uc *UseCase) Filter(actor *entity.User, products []entity.Product, query entity.Query) []entity.Product {
	if !actor.CanSearch() {
		return products
	}
	return filterProducts(products, query)
}

func filterProducts(products []entity.Product, q entity.Query) []entity.Product {
	search := strings.ToLower(strings.TrimSpace(q.Search))
	var result []entity.Product
	for _, p := range products {
		if search != "" && !strings.Contains(searchText(&p), search) {
			continue
		}
		if q.Supplier != "" && q.Supplier != entity.AllSuppliers && p.Supplier != q.Supplier {
			continue
		}
		result = append(result, p)
	}
	switch q.Sort {
	case entity.SortStockAsc:
		slices.SortStableFunc(result, func(a, b entity.Product) int { return a.Stock - b.Stock })
	case entity.SortStockDesc:
		slices.SortStableFunc(result, func(a, b entity.Product) int { return b.Stock - a.Stock })
	}
	return result
}

func searchText(p *entity.Product) string {
	parts := []string{p.Article, p.Title, p.Category, p.Description, p.Manufacturer, p.Supplier, p.Unit}
	return strings.ToLower(strings.Join(parts, " "))
}

func (uc *UseCase) Save(ctx context.Context, actor *entity.User, in entity.ProductInput, isNew bool, photo []byte) error {
	if !actor.IsAdmin() {
		return entity.ErrForbidden
	}
	data, err := checkProduct(in)
	if err != nil {
		return err
	}

	var oldPhoto string
	if !isNew {
		existing, err := uc.repo.ByArticle(ctx, data.Article)
		if err != nil {
			return uc.productError(data.Article, err)
		}
		oldPhoto = existing.Photo
	}
	if photo != nil {
		if data.Photo, err = uc.photos.Save(photo); err != nil {
			return fmt.Errorf("save product: %w", err)
		}
	}

	if err := uc.repo.Save(ctx, data, isNew); err != nil {
		uc.photos.Remove(data.Photo)
		return uc.productError(data.Article, err)
	}
	if data.Photo != "" {
		uc.photos.Remove(oldPhoto)
	}
	return nil
}

func (uc *UseCase) Delete(ctx context.Context, actor *entity.User, article string) error {
	if !actor.IsAdmin() {
		return entity.ErrForbidden
	}
	product, err := uc.repo.ByArticle(ctx, article)
	if err != nil {
		return uc.productError(article, err)
	}
	inOrders, err := uc.repo.InOrders(ctx, article)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	if inOrders {
		return entity.Inputf("Товар «%s» (%s) есть в заказах, удалить его нельзя. Сначала измените или удалите эти заказы.",
			product.Title, article)
	}
	if err := uc.repo.Delete(ctx, article); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	uc.photos.Remove(product.Photo)
	return nil
}

func (uc *UseCase) PreparePhoto(source []byte) ([]byte, error) {
	prepared, err := imaging.FitJPEG(source, maxPhotoWidth, maxPhotoHeight)
	if err != nil {
		return nil, entity.Inputf("Не удалось открыть файл как изображение: выберите файл JPG или PNG.")
	}
	return prepared, nil
}

func (uc *UseCase) PhotoPath(name string) string { return uc.photos.Path(name) }

func (uc *UseCase) productError(article string, err error) error {
	switch {
	case errors.Is(err, entity.ErrArticleTaken):
		return entity.Inputf("Товар с таким артикулом уже есть. Укажите другой артикул.")
	case errors.Is(err, entity.ErrNotFound):
		return entity.Inputf("Товара с артикулом «%s» уже нет в базе. Обновите список.", article)
	}
	return fmt.Errorf("product %s: %w", article, err)
}

func checkProduct(in entity.ProductInput) (entity.ProductData, error) {
	article := strings.TrimSpace(in.Article)
	title := strings.TrimSpace(in.Title)
	if article == "" || title == "" {
		return entity.ProductData{}, entity.Inputf("Заполните артикул и наименование товара.")
	}
	if in.CategoryID == 0 || in.ManufacturerID == 0 || in.SupplierID == 0 || in.UnitID == 0 {
		return entity.ProductData{}, entity.Inputf("Выберите категорию, производителя, поставщика и единицу измерения из выпадающих списков.")
	}
	price, err := parsePrice(in.Price)
	if err != nil {
		return entity.ProductData{}, err
	}
	discount, err := parseDiscount(in.Discount)
	if err != nil {
		return entity.ProductData{}, err
	}
	sizes, err := parseSizes(in.Sizes)
	if err != nil {
		return entity.ProductData{}, err
	}
	return entity.ProductData{
		Article: article, Title: title, Description: strings.TrimSpace(in.Description),
		CategoryID: in.CategoryID, ManufacturerID: in.ManufacturerID, SupplierID: in.SupplierID, UnitID: in.UnitID,
		PriceKopecks: price, Discount: discount, Sizes: sizes,
	}, nil
}

func parseSizes(inputs []entity.SizeInput) ([]entity.SizeStock, error) {
	sizes := make([]entity.SizeStock, 0, len(inputs))
	for _, in := range inputs {
		quantity, err := strconv.Atoi(strings.TrimSpace(in.Quantity))
		if err != nil || quantity < 0 {
			return nil, entity.Inputf("Количество для размера %d должно быть целым числом не меньше 0. Отрицательное количество недопустимо.", in.Size)
		}
		sizes = append(sizes, entity.SizeStock{Size: in.Size, Quantity: quantity})
	}
	return sizes, nil
}
