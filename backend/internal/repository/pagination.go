package repository

const (
	defaultPage  = 1
	defaultLimit = 20
	maxLimit     = 100
)

func normalizePagination(page, limit int) (normalizedPage, normalizedLimit, offset int) {
	if page < 1 {
		page = defaultPage
	}
	if limit < 1 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	normalizedPage = page
	normalizedLimit = limit
	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/limit {
		offset = maxInt
	} else {
		offset = (page - 1) * limit
	}
	return normalizedPage, normalizedLimit, offset
}
