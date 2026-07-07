package main

//=============================================================================================================================
// Реализуйте веб-сервер на Go, который защищает доступ к ресурсу с помощью базовой HTTP-авторизации.

// Хендлер должен обрабатывать запросы по пути /answer/.
// Для доступа к ресурсу клиент должен передавать заголовок Authorization с логином и паролем в формате Basic Auth.
// В рамках задачи имя пользователя и пароль могут быть любыми, но оба параметра должны быть НЕ пустыми.
// Если авторизация прошла успешно, сервер возвращает ответ:
// Welcome, <username>!
// где <username> — имя пользователя, указанное в запросе.
// Если заголовок Authorization отсутствует, или логин или пароль пустые, или формат неверный, сервер возвращает статус 401 Unauthorized и устанавливает заголовок:
// WWW-Authenticate: Basic realm="Restricted"
// Валидацию логина и пароля вынесите в middleware-функцию Authorization(http.HandlerFunc).
//=============================================================================================================================

import (
	"fmt"
	"net/http"
	"strings"
)

func Authorization(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		login, pass, ok := r.BasicAuth()
		if !ok || strings.TrimSpace(login) == "" || strings.TrimSpace(pass) == ""{
			w.Header().Set("WWW-Authenticate", "Basic realm=\"Restricted\"")
			http.Error(w,"Unauthorized", 401)
			return 
		}

		next.ServeHTTP(w, r)
	})
}

func answerHandler(w http.ResponseWriter, r *http.Request) {
	// name := r.URL.Query().Get("name")
	name,_,ok := r.BasicAuth()
	if !ok {
		return
	}

	fmt.Fprintf(w, "Welcome, %s!", name)
}

func main() {
	mux := http.NewServeMux()

	// регистрация маршрута
	mux.HandleFunc("/answer/", Authorization(answerHandler))

	http.ListenAndServe(":8000", mux)
}