package postgres

import (
	"auth/internal/domain"
	"context"
	"log"
)

func (u *UserRepo) CreateUser(ctx context.Context, user *domain.User) error {
	sql := `INSERT INTO users(email,password) VALUES($1,$2)`
	_, err := u.db.Exec(ctx, sql, user.Email, user.Password)
	if err != nil {
		log.Print("email,password didn't add to DB:", err)

	}
	log.Print("succesful registration")
	return err
}

func (u *UserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	sql := `SELECT * FROM users WHERE email=$1`
	var user domain.User
	err := u.db.QueryRow(ctx, sql, email).Scan(&user.ID, &user.Email, &user.Password, &user.CreatedAt)
	log.Print("email,password succsesfuly goted from DB")
	return &user, err
}
