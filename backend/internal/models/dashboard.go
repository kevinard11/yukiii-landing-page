package models

import "time"

// DashboardPage memuat metadata yang diperlukan kartu dashboard.
type DashboardPage struct {
	PageID    int64     `json:"page_id"`
	Title     string    `json:"title"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DashboardSummary struct {
	Workspace []WorkspaceItem `json:"workspace"`
	Todos     []Todo          `json:"todos"`
	Pages     []DashboardPage `json:"pages"`
}
