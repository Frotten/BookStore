package dao

import (
	"BookCity2/model"
	"BookCity2/utils"
)

func AddSession(sess *model.Session) error {
	Query := "INSERT INTO sessions VALUES (?, ?, ?)"
	_, err := utils.Db.Exec(Query, sess.SessionID, sess.Username, sess.UserID)
	return err
}

func DeleteSession(SessID string) error {
	Query := "DELETE FROM sessions WHERE session_id=?"
	_, err := utils.Db.Exec(Query, SessID)
	return err
}

func GetSession(SessID string) (*model.Session, error) {
	Query := "SELECT session_id, username, user_id FROM sessions WHERE session_id=?"
	Pre, err := utils.Db.Prepare(Query)
	if err != nil {
		return nil, err
	}
	sess := &model.Session{}
	_ = Pre.QueryRow(SessID).Scan(&sess.SessionID, &sess.Username, &sess.UserID)
	return sess, nil
}
