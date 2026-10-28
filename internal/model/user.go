package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID                      uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username                string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	Password                string    `gorm:"type:varchar(255);not null" json:"-"`
	ParentID                *uint     `gorm:"index" json:"parent_id"` // 添加入，为 nil 表示超级管理员添加
	IsBanned                bool      `gorm:"default:false" json:"is_banned"`
	IsActive                bool      `gorm:"default:false" json:"is_active"`
	RegisterTime            time.Time `gorm:"not null" json:"register_time"`
	RoleID                  uint      `gorm:"index;not null" json:"role_id"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
	MaxDevicesPerIp         int       `gorm:"default:0" json:"max_devices_per_ip"`
	MaxDevicesPlayGamePerIp int       `gorm:"default:0" json:"max_devices_play_game_per_ip"`
	SleepAfterTaskMinutes   int       `gorm:"default:0" json:"sleep_after_task_minutes"`
	APIKey                  string    `gorm:"type:varchar(255);not null" json:"apikey"`
	HuaweiPassword          string    `gorm:"type:varchar(255);default:''" json:"huawei_password"`
	ScrcpyIP                string    `gorm:"type:varchar(255);default:''" json:"scrcpy_ip"`
	NetCamSerial            string    `gorm:"type:varchar(255);default:''" json:"net_cam_serial"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}
