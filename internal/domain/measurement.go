package domain

import "time"

// Measurement 表示一次色差测量记录。
type Measurement struct {
	ID             string    `json:"id"`
	BatchID        string    `json:"batch_id"`
	Round          int       `json:"round"`
	StandardValue  float64   `json:"standard_value"`
	MeasuredValue  float64   `json:"measured_value"`
	Tolerance      float64   `json:"tolerance"`
	CreatedAt      time.Time `json:"created_at"`
}

// IsOutOfTolerance 判断测量是否超出容差。
// 规则：|实测值 - 标准值| > 容差 视为超差。
func (m Measurement) IsOutOfTolerance() bool {
	diff := m.MeasuredValue - m.StandardValue
	if diff < 0 {
		diff = -diff
	}
	return diff > m.Tolerance
}
