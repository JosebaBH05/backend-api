package models

// User erabiltzaile baten informazioa gordetzen duen egitura da
type User struct {
    ID      int    `json:"id"`
    Name    string `json:"name" binding:"required"`
    Surname string `json:"surname" binding:"required"`
    Email   string `json:"email" binding:"required,email"`
}
