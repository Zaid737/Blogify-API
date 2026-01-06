package repository

import (
	"database/sql"

	"github.com/Zaid737/Blogify-API/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}


func (r *UserRepository) Create(user models.User) (models.User, error) {
	query := `
		INSERT INTO users (name, email, password)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		user.Name,
		user.Email,
		user.Password,
	).Scan(&user.ID)

	if err != nil {
		return user, err
	}

	return user, nil
}


func (r *UserRepository) FindByID(id int) (models.User, error) {
	var user models.User

	err := r.db.QueryRow(
		`SELECT id, name, email FROM users WHERE id = $1`,
		id,
	).Scan(&user.ID, &user.Name, &user.Email)

	if err == sql.ErrNoRows {
		return user, models.ErrNotFound
	}
	if err != nil {
		return user, err
	}

	return user, nil
}


func (r *UserRepository) FindAll() ([]models.User, error) {
	rows, err := r.db.Query(`SELECT id, name, email FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.Email)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}


func (r *UserRepository) Update(id int, user models.User) (models.User, error) {
	query := `
		UPDATE users SET name = $1, email = $2 WHERE id = $3
		RETURNING id, name, email
	`

	err := r.db.QueryRow(query, user.Name, user.Email, id).Scan(&user.ID, &user.Name, &user.Email)
	if err == sql.ErrNoRows {
		return user, models.ErrNotFound
	}
	if err != nil {
		return user, err
	}

	return user, nil
}


func (r *UserRepository) FindByEmail(email string) (models.User, error) {
	var user models.User

	err := r.db.QueryRow(
		`SELECT id, name, email, password FROM users WHERE email = $1`,
		email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Password)

	if err == sql.ErrNoRows {
		return user, models.ErrNotFound
	}
	if err != nil {
		return user, err
	}

	return user, nil
}


func (r *UserRepository) Delete(id int) error {
	res, err := r.db.Exec(`DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return models.ErrNotFound
	}

	return nil
}
