package catalog

import (
	"errors"
	"strings"
	"unicode"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	errCategoryParentMissing = errors.New("parent category not found")
	errCategoryCycle         = errors.New("category hierarchy cycle")
	errCategoryNotFound      = errors.New("category not found")
)

func normalizeName(raw string) string {
	return strings.TrimSpace(raw)
}

func normalizeOptionalText(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// nullableStringValue returns an untyped nil for GORM map updates so the
// column is set to NULL, or the trimmed string value otherwise.
func nullableStringValue(raw *string) interface{} {
	normalized := normalizeOptionalText(raw)
	if normalized == nil {
		return nil
	}
	return *normalized
}

func normalizeSKU(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

func validateSKU(sku string) error {
	if sku == "" || len(sku) > 80 {
		return errors.New("SKU must be between 1 and 80 characters")
	}
	for _, r := range sku {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return errors.New("SKU cannot contain spaces or control characters")
		}
	}
	return nil
}

// validateCategoryParent verifies that a parent category belongs to the same
// tenant and that assigning it would not create a cycle. A nil or zero parent
// means the category is a root category.
func validateCategoryParent(tenantID uint, parentID *uint, selfID uint) (*uint, error) {
	if parentID == nil || *parentID == 0 {
		return nil, nil
	}
	if *parentID == selfID {
		return nil, errCategoryCycle
	}

	var parent models.Category
	if err := initiallizers.DB.
		Where("id = ? AND tenant_id = ?", *parentID, tenantID).
		First(&parent).Error; err != nil {
		return nil, errCategoryParentMissing
	}

	seen := map[uint]bool{selfID: true}
	current := parent
	for steps := 0; steps < 100; steps++ {
		if seen[current.ID] {
			return nil, errCategoryCycle
		}
		seen[current.ID] = true
		if current.ParentID == nil || *current.ParentID == 0 {
			break
		}
		if *current.ParentID == selfID {
			return nil, errCategoryCycle
		}
		var next models.Category
		if err := initiallizers.DB.
			Where("id = ? AND tenant_id = ?", *current.ParentID, tenantID).
			First(&next).Error; err != nil {
			return nil, errCategoryParentMissing
		}
		current = next
	}

	value := *parentID
	return &value, nil
}

func validateProductCategory(tenantID uint, categoryID *uint) (*uint, error) {
	if categoryID == nil || *categoryID == 0 {
		return nil, nil
	}
	var category models.Category
	if err := initiallizers.DB.
		Where("id = ? AND tenant_id = ?", *categoryID, tenantID).
		First(&category).Error; err != nil {
		return nil, errCategoryNotFound
	}
	value := *categoryID
	return &value, nil
}

func categoryNameExists(tenantID uint, name string, excludeID uint) (bool, error) {
	query := initiallizers.DB.Model(&models.Category{}).
		Where("tenant_id = ? AND name = ?", tenantID, name)
	if excludeID != 0 {
		query = query.Where("id <> ?", excludeID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func productSKUExists(tenantID uint, sku string, excludeID uint) (bool, error) {
	query := initiallizers.DB.Model(&models.Product{}).
		Where("tenant_id = ? AND sku = ?", tenantID, sku)
	if excludeID != 0 {
		query = query.Where("id <> ?", excludeID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func toCategoryResponse(category models.Category) modeltypes.CategoryResponse {
	return modeltypes.CategoryResponse{
		ID:          category.ID,
		TenantID:    category.TenantID,
		Name:        category.Name,
		Description: category.Description,
		ParentID:    category.ParentID,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}
}

func toProductResponse(product models.Product) modeltypes.ProductResponse {
	return modeltypes.ProductResponse{
		ID:                product.ID,
		TenantID:          product.TenantID,
		CategoryID:        product.CategoryID,
		Name:              product.Name,
		Description:       product.Description,
		SKU:               product.SKU,
		PriceMinor:        product.PriceMinor,
		CostPriceMinor:    product.CostPriceMinor,
		TrackInventory:    product.TrackInventory,
		LowStockThreshold: product.LowStockThreshold,
		Status:            modeltypes.ProductStatus(product.Status),
		CreatedAt:         product.CreatedAt,
		UpdatedAt:         product.UpdatedAt,
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "duplicate") || strings.Contains(message, "unique")
}
