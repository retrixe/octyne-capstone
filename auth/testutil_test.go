package auth

import "net/http"

func fakeRequest(token string) *http.Request {
	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", token)
	return req
}