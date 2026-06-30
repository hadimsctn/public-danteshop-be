package dto

// CategoryResponse DTO
type CategoryResponse struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Level         string             `json:"level"`
	ParentID      *string            `json:"parentId"`
	Subcategories []CategoryResponse `json:"subcategories"`
}


