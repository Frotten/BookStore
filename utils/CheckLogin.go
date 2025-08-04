package utils

import "net/http"

func IsLogin(r *http.Request) bool {
	cookie, _ := r.Cookie("user")
	if cookie == nil {
		return false
	}

}
