package models

import (
	"gorm.io/gorm"
)


// go mod init bolgAPI is important as it keeps track of your dependencies (all the imports you will be callling on )

type User struct {
	gorm.Model
	Name     string `json:"name"`	 // You can not pass information across your application you need a format
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Post struct {
	gorm.Model
	Title  string `json:"title"`
	Body   string `json:"body"`
	UserID uint   `json:"user_id"`
}
