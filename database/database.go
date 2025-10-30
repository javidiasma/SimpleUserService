package database

import (
	"AvaAirportProject/model"
	"context"
	"errors"
)

func CreateUser(user model.User) (int64, error) {
	ctx := context.Background()
	var userID int64
	err := dbPool.QueryRow(ctx, `
            INSERT INTO users (username, phone) 
            VALUES ($1, $2) 
            RETURNING id`,
		user.Username, user.Phone).
		Scan(&userID)

	if err != nil {
		return 0, err
	}
	return userID, nil
}

func GetUserByID(id int64) (*model.User, error) {
	var user model.User
	err := dbPool.QueryRow(context.Background(),
		"SELECT id, username, phone FROM users WHERE id = $1",
		id).
		Scan(&user.ID, &user.Username, &user.Phone)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := dbPool.QueryRow(context.Background(),
		"SELECT id, username, phone FROM users WHERE username = $1",
		username).
		Scan(&user.ID, &user.Username, &user.Phone)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByPhoneNumber(phone string) (*model.User, error) {
	var user model.User
	err := dbPool.QueryRow(context.Background(),
		"SELECT id, username, phone FROM users WHERE phone = $1",
		phone).
		Scan(&user.ID, &user.Username, &user.Phone)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUsersList() (*[]model.User, error) {
	var users []model.User

	rows, err := dbPool.Query(context.Background(), `
        SELECT id, username, phone 
        FROM users
    `)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user model.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Phone); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if len(users) == 0 {
		return nil, errors.New("there are no users")
	}

	return &users, nil

}

func DeleteUserByID(id int64) error {
	res, err := dbPool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected := res.RowsAffected()

	if rowsAffected == 0 {
		return errors.New("no user found with the given ID")
	}

	return nil
}
