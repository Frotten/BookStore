package controller

import (
	"BookCity2/dao"
	"BookCity2/model"
	"BookCity2/utils"
	"html/template"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {
	flag, _ := dao.IsLogin(r)
	if flag {
		GetPageBooks(w, r)
		return
	}
	username := r.PostFormValue("username")
	password := r.PostFormValue("password")
	user, _ := dao.CheckUsernameAndPassword(username, password)
	if user.Id > 0 {
		uuid := utils.CreateUUID()
		sess := &model.Session{
			SessionID: uuid,
			Username:  user.Username,
			UserID:    user.Id,
		}
		_ = dao.AddSession(sess)
		cookie := http.Cookie{
			Name:     "user",
			Value:    uuid,
			HttpOnly: true,
		}
		http.SetCookie(w, &cookie)
		t := template.Must(template.ParseFiles("views/pages/user/login_success.html"))
		_ = t.Execute(w, username)
	} else {
		t := template.Must(template.ParseFiles("views/pages/user/login.html"))
		_ = t.Execute(w, "登陆失败")
	}
}

func Register(w http.ResponseWriter, r *http.Request) {
	username := r.PostFormValue("username")
	password := r.PostFormValue("password")
	email := r.PostFormValue("email")
	Check, _ := dao.CheckUsername(username)
	if Check {
		err := dao.SaveUser(username, password, email)
		if err != nil {
			t := template.Must(template.ParseFiles("views/pages/user/register.html"))
			_ = t.Execute(w, "注册失败，请稍后再试")
		} else {
			t := template.Must(template.ParseFiles("views/pages/user/register_success.html"))
			_ = t.Execute(w, "")
		}
	} else {
		t := template.Must(template.ParseFiles("views/pages/user/register.html"))
		_ = t.Execute(w, "用户名已存在，请重新输入")
	}
}

func CheckUsername(w http.ResponseWriter, r *http.Request) {
	username := r.PostFormValue("username")
	checked, _ := dao.CheckUsername(username)
	if checked {
		_, _ = w.Write([]byte("<font style='color:green'>用户名可用</font>"))
	} else {
		_, _ = w.Write([]byte("用户名已存在"))
	}
}

func Logout(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie("user")
	if cookie != nil {
		cookieValue := cookie.Value
		_ = dao.DeleteSession(cookieValue)
		cookie.MaxAge = -1
		http.SetCookie(w, cookie)
	}
	GetPageBookByPrice(w, r)
}
