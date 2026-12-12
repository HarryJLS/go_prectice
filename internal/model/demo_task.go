package model

import "time"

// DemoTask 演示通过 GORM 保存异步任务及执行结果。
type DemoTask struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Message   string    `gorm:"not null" json:"message"`
	Status    string    `gorm:"not null" json:"status"`
	Result    string    `json:"result"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
