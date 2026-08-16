package domain

// BatchStatus 表示色批复核流程中的状态。
type BatchStatus string

const (
	// StatusMeasuring 测量中，允许添加测量。
	StatusMeasuring BatchStatus = "MEASURING"
	// StatusReadyForReview 测量完成，可以提交复核。
	StatusReadyForReview BatchStatus = "READY_FOR_REVIEW"
	// StatusPendingReview 已提交复核，等待批准或退回。
	StatusPendingReview BatchStatus = "PENDING_REVIEW"
	// StatusApproved 已批准放行。
	StatusApproved BatchStatus = "APPROVED"
	// StatusReworked 已退回返工（内部会立即切换回测量中，此状态用于记录）。
	StatusReworked BatchStatus = "REWORKED"
)
