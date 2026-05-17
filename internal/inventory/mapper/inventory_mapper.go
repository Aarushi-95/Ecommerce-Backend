package mapper

import (
	"github.com/ecommerce/backend/internal/inventory/model"
	"github.com/ecommerce/backend/internal/inventory/server"
)

func ToServerInventoryResponse(inv model.InventoryResponse) server.InventoryResponse {
	var rp *int
	if inv.ReorderPoint != 0 {
		rp = &inv.ReorderPoint
	}

	var rq *int
	if inv.ReorderQuantity != 0 {
		rq = &inv.ReorderQuantity
	}

	return server.InventoryResponse{
		Id:              int64(inv.ID),
		ProductId:       int64(inv.ProductID),
		QuantityOnHand:  inv.QuantityOnHand,
		ReservedQty:     inv.QuantityReserved,
		AvailableQty:    inv.QuantityAvailable,
		ReorderPoint:    rp,
		ReorderQuantity: rq,
		UpdatedAt:       inv.UpdatedAt,
	}
}

func ToServerInventoryResponses(invs []model.InventoryResponse) *[]server.InventoryResponse {
	out := make([]server.InventoryResponse, len(invs))
	for i, inv := range invs {
		out[i] = ToServerInventoryResponse(inv)
	}
	return &out
}
