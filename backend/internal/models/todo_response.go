package models

// TodoListResponse wraps a page of tasks for a board view.
type TodoListResponse struct {
	Items  []Todo `json:"items"`
	Total  int64  `json:"total" example:"42"`
	Limit  int    `json:"limit" example:"50"`
	Offset int    `json:"offset" example:"0"`
}

// TodoDetail contains the full descendant tree and completion progress.
type TodoDetail struct {
	Todo
	Subtasks                 []TodoDetail `json:"subtasks"`
	SubtaskCount             int          `json:"subtask_count" example:"4"`
	CompletedSubtaskCount    int          `json:"completed_subtask_count" example:"2"`
	DescendantCount          int          `json:"descendant_count" example:"7"`
	CompletedDescendantCount int          `json:"completed_descendant_count" example:"5"`
	ProgressPercent          int          `json:"progress_percent" example:"71"`
}

// TodoCompletionConflict describes why a task cannot yet be completed.
type TodoCompletionConflict struct {
	Error            string `json:"error" example:"Task belum dapat diselesaikan"`
	OpenSubtaskCount int64  `json:"open_subtask_count" example:"2"`
}
