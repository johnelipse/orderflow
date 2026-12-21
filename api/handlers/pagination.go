package handlers

import (
	"strconv"
	"strings"

	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github.com/gin-gonic/gin"
)

func ParsePagination(c *gin.Context, defaultLimit, maxLimit int) (page, limit int, ok bool) {
	page = 1
	limit = defaultLimit
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return 0, 0, false
		}
		page = v
	}
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return 0, 0, false
		}
		if v > maxLimit {
			v = maxLimit
		}
		limit = v
	}
	return page, limit, true
}

func PaginationMeta(page, limit int, total int64) modeltypes.PaginationMeta {
	return modeltypes.PaginationMeta{Page: page, Limit: limit, Total: total}
}
