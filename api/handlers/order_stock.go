package handlers

import (
	"errors"
	"fmt"
	"strconv"

	"github/johnelipse/orderflow/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errInsufficientStock = errors.New("insufficient stock")

func reservesStock(status models.OrderStatus) bool {
	return status == models.OrderPending || status == models.OrderConfirmed || status == models.OrderProcessing
}

func consumesStock(status models.OrderStatus) bool {
	return status == models.OrderCompleted
}

// updateProductStock applies quantity/reserved deltas under a row lock so stock
// can never become negative or oversubscribed.
func updateProductStock(tx *gorm.DB, tenantID, productID uint, quantityDelta, reservedDelta int64) error {
	var product models.Product
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND tenant_id = ?", productID, tenantID).
		First(&product).Error
	if err != nil {
		return err
	}
	if !product.TrackInventory {
		return nil
	}

	nextQuantity := product.Quantity + quantityDelta
	nextReserved := product.Reserved + reservedDelta
	if nextQuantity < 0 || nextReserved < 0 || nextQuantity-nextReserved < 0 {
		return errInsufficientStock
	}

	return tx.Model(&models.Product{}).
		Where("id = ? AND tenant_id = ?", productID, tenantID).
		Updates(map[string]interface{}{
			"quantity": nextQuantity,
			"reserved": nextReserved,
		}).Error
}

func recordOrderStockMovement(tx *gorm.DB, tenantID, productID uint, orderNumber string, delta int64, reason string, userID uint) error {
	if delta == 0 {
		return nil
	}
	movementType := models.MovementStockIn
	if delta < 0 {
		movementType = models.MovementStockOut
	}
	reference := orderNumber
	createdBy := strconv.FormatUint(uint64(userID), 10)
	return tx.Create(&models.StockMovement{
		TenantID:    tenantID,
		ProductID:   &productID,
		Type:        movementType,
		Quantity:    delta,
		ReferenceID: &reference,
		Reason:      &reason,
		CreatedBy:   createdBy,
	}).Error
}

type resolvedOrderItem struct {
	ProductID uint
	Quantity  int64
}

// applyNewOrderStock reserves or consumes stock for a freshly created order.
func applyNewOrderStock(tx *gorm.DB, tenantID uint, orderNumber string, status models.OrderStatus, items []resolvedOrderItem, userID uint) error {
	for _, item := range items {
		switch {
		case reservesStock(status):
			if err := updateProductStock(tx, tenantID, item.ProductID, 0, item.Quantity); err != nil {
				return err
			}
		case consumesStock(status):
			if err := updateProductStock(tx, tenantID, item.ProductID, -item.Quantity, 0); err != nil {
				return err
			}
			if err := recordOrderStockMovement(tx, tenantID, item.ProductID, orderNumber, -item.Quantity,
				fmt.Sprintf("Order %s completed", orderNumber), userID); err != nil {
				return err
			}
		}
	}
	return nil
}

// applyOrderStatusStock moves stock between reserved, available and consumed
// states when an order changes status.
func applyOrderStatusStock(tx *gorm.DB, tenantID uint, orderNumber string, oldStatus, newStatus models.OrderStatus, items []models.OrderItem, userID uint) error {
	if oldStatus == newStatus || reservesStock(oldStatus) == reservesStock(newStatus) && consumesStock(oldStatus) == consumesStock(newStatus) {
		return nil
	}

	for _, item := range items {
		if item.ProductID == nil {
			continue
		}
		productID := *item.ProductID
		quantity := item.Quantity
		reason := fmt.Sprintf("Order %s changed from %s to %s", orderNumber, oldStatus, newStatus)

		wasReserved := reservesStock(oldStatus)
		wasConsumed := consumesStock(oldStatus)
		nowReserved := reservesStock(newStatus)
		nowConsumed := consumesStock(newStatus)

		switch {
		case wasReserved && nowReserved:
			// Status changed between pending/confirmed/processing: keep reservation.
		case wasReserved && nowConsumed:
			if err := updateProductStock(tx, tenantID, productID, -quantity, -quantity); err != nil {
				return err
			}
			if err := recordOrderStockMovement(tx, tenantID, productID, orderNumber, -quantity, reason, userID); err != nil {
				return err
			}
		case wasConsumed && nowReserved:
			if err := updateProductStock(tx, tenantID, productID, quantity, quantity); err != nil {
				return err
			}
			if err := recordOrderStockMovement(tx, tenantID, productID, orderNumber, quantity, reason, userID); err != nil {
				return err
			}
		case wasConsumed && !nowConsumed:
			if err := updateProductStock(tx, tenantID, productID, quantity, 0); err != nil {
				return err
			}
			if err := recordOrderStockMovement(tx, tenantID, productID, orderNumber, quantity, reason, userID); err != nil {
				return err
			}
		case wasReserved && !nowReserved:
			if err := updateProductStock(tx, tenantID, productID, 0, -quantity); err != nil {
				return err
			}
		case !wasReserved && !wasConsumed && nowReserved:
			if err := updateProductStock(tx, tenantID, productID, 0, quantity); err != nil {
				return err
			}
		case !wasReserved && !wasConsumed && nowConsumed:
			if err := updateProductStock(tx, tenantID, productID, -quantity, 0); err != nil {
				return err
			}
			if err := recordOrderStockMovement(tx, tenantID, productID, orderNumber, -quantity, reason, userID); err != nil {
				return err
			}
		}
	}
	return nil
}
