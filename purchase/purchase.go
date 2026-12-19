package purchase

import (
	"errors"
	"math"
)

const roundingPrecision = 1e9

var ErrInvalid = errors.New("purchase: unknown category or supplier, or invalid count")

type Calculator struct {
	unitsPerPack map[int]float64
	lossPercent  map[int]float64
}

func New(unitsPerPack, lossPercent map[int]float64) *Calculator {
	return &Calculator{unitsPerPack: unitsPerPack, lossPercent: lossPercent}
}

func (c *Calculator) Packs(categoryID, supplierID, count int) (int, error) {
	pack, okPack := c.unitsPerPack[categoryID]
	loss, okLoss := c.lossPercent[supplierID]
	if !okPack || !okLoss || count <= 0 || pack <= 0 || loss < 0 {
		return 0, ErrInvalid
	}
	packs := float64(count) * (1 + loss/100) / pack
	// Rounding first keeps 100.0000000001 from becoming 101.
	return int(math.Ceil(math.Round(packs*roundingPrecision) / roundingPrecision)), nil
}
