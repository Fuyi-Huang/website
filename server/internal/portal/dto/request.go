package dto

type UpsertAppRequest struct {
	Code         string   `json:"code" binding:"required"`
	Name         string   `json:"name" binding:"required"`
	Description  string   `json:"description"`
	Icon         string   `json:"icon"`
	CoverURL     string   `json:"coverUrl"`
	EntryURL     string   `json:"entryUrl" binding:"required"`
	OpenMode     string   `json:"openMode"`
	Status       string   `json:"status"`
	VisibleRoles []string `json:"visibleRoles"`
	Badge        string   `json:"badge"`
	SortOrder    int      `json:"sortOrder"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type SortItem struct {
	ID        uint64 `json:"id" binding:"required"`
	SortOrder int    `json:"sortOrder"`
}

type UpdateSortRequest struct {
	Items []SortItem `json:"items" binding:"required,min=1,dive"`
}
