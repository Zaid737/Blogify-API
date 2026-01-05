package repository

import (
	"git3/internal/models"
	"database/sql"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db : db}
}

func (r *UserRepository) Create(user models.User)models.User {
	
	query := `
	INSERT INTO users (name,email)
	VALUES ($1,$2)
	RETURNING id
	`
	err := r.db.QueryRow(query, user.Name, user.Email).Scan(&user.ID)
	if err != nil {
		panic(err)
	}
	return user
}

func (r* UserRepository) FindAll() []models.User {
	rows,err := r.db.Query(`SELECT id,name,email FROM users`)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		vsr user models.User
		rows.Scan(&user.ID, &user.Name, &user.Email)
		users = append(users,user)
	}
	return users
}

func (r *UserRepository) FindByID(id int) (models.User,bool){
	var user models.User

	err := r.db.QueryRow(
		`SELECT id,name,email FROM users WHERE id = $1`,
		id,
	).Scan(&user.ID,&user.Name,&user.Email)

	if err == sql.ErrNoRows {
		return user, false
	}

	if err != nil {
		panic(err)
	}
	return user, true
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

func(r *UserRepository) Update(id int, updated models.User) (models.User, bool) {
	query := `
	UPDATE users
	SET name = $1, email = $2
	WHERE id = $3
	RETURNING id, name, email
	`
	err := r.db.QueryRow(
		query,
		updated.Name,
		updated.Email,
		id,
	).Scan(&user.ID, &user.Name, &user.Email)

	if err == sql>ErrNoRows {
		return user, false
	}

	if err != nil {
		panic(err)
	}
	return user, true
	
}

func (r* UserRepository) Delete(id int) bool {
	res,err := r.db.Exec(`DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		panic(err)
	}
	
	rows,_ := res.RowsAffected()
	return rows > 0
}
