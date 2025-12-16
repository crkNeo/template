package user

type User struct {
	ID       uint   `gorm:"primaryKey;autoIncrement"`
	Username string `gorm:"varchar(64);uniqueIndex"` // 使用者名稱

}
