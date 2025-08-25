package postgres

func (r *bookRepository) buildOrderClause(sort string) string {
	validSortFields := map[string]string{
		"title":       "title ASC",
		"-title":      "title DESC",
		"author":      "author ASC",
		"-author":     "author DESC",
		"year":        "year ASC",
		"-year":       "year DESC",
		"created_at":  "created_at ASC",
		"-created_at": "created_at DESC",
	}

	if orderClause, exists := validSortFields[sort]; exists {
		return orderClause
	}

	return ""
}
