package dao

import (
	"BookCity2/model"
	"BookCity2/utils"
)

func CheckUsernameAndPassword(username, password string) (*model.User, error) {
	Query := "SELECT id, username, password, email FROM user WHERE username = ? AND password = ?"
	row := utils.Db.QueryRow(Query, username, password)
	user := &model.User{}
	_ = row.Scan(&user.Id, &user.Username, &user.Password, &user.Email)
	return user, nil
}

func CheckUsername(username string) (bool, error) {
	Query := "SELECT id FROM user WHERE username = ?"
	var TempId int
	err := utils.Db.QueryRow(Query, username).Scan(&TempId)
	if TempId <= 0 {
		return true, err
	}
	return false, err
}

func SaveUser(name, password, email string) error {
	Query := "INSERT INTO user (username, password, email) VALUES (?, ?, ?)"
	_, err := utils.Db.Exec(Query, name, password, email)
	if err != nil {
		return err
	}
	return nil
}
