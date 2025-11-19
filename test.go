package main

import (
	"html/template"
	"log"
	"net/http"
	"web3/p2p"
	"web3/storage"

	"golang.org/x/crypto/bcrypt"
)

// Глобальная переменная для P2P узла
var Node *p2p.Node

// Registrate - показывает форму регистрации
func Registrate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t, err := template.ParseFiles("register.html")
	if err != nil {
		http.Error(w, "Ошибка загруски шаблона", http.StatusInternalServerError)
		return
	}
	err = t.Execute(w, nil)
	if err != nil {
		http.Error(w, "Ошибка выполения шаблона", http.StatusInternalServerError)
	}
}
}

// RegisterHandler - обрабатывает POST запрос регистрации нового пользователя
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		// Получаем данные из формы
		username := r.FormValue("username")
		password := r.FormValue("password")

		log.Printf("Регистрация: username=%s, password=%s", username, password)

		// Хешируем пароль с помощью bcrypt
		hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		user := storage.User{
			Username: username,
			Password: string(hash), 
		}

		// Сохраняем пользователя в базу данных
		err := storage.SaveUser(user)
		if err != nil {
			log.Println("Ошибка сохранения пользователя:", err)
			http.Error(w, "Ошибка регистрации", http.StatusInternalServerError)
			return
		}
		log.Println("Пользователь успешно сохранён:", username)

		// Публикуем информацию о регистрации в P2P сеть
		err = Node.PublishRegister(user)
		if err != nil {
			log.Println("Ошибка публикации пользователя:", err)
		}

		// Перенаправляем на главную страницу
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// LoginHandler - обрабатывает POST запрос входа пользователя
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("LoginHandler вызван, метод:", r.Method)
	
	// Проверяем метод запроса
	if r.Method != "POST" {
		log.Println("Метод не POST, редирект на /")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Получаем данные из формы
	username := r.FormValue("username")
	password := r.FormValue("password")
	log.Printf("Попытка входа: username=%s", username)

	// Ищем пользователя в базе данных
	user, err := storage.GetUser(username)
	if err != nil {
		log.Println("Пользователь не найден:", err)
		http.Error(w, "Пользователь не найден", http.StatusUnauthorized)
		return
	}

	// Сравниваем хеш пароля с введенным паролем
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		log.Println("Неверный пароль")
		http.Error(w, "Неверный пароль", http.StatusUnauthorized)
		return
	}

	// Успешный вход - перенаправляем на страницу приветствия
	log.Println("Вход успешен, редирект на /welcome")
	http.Redirect(w, r, "/welcome", http.StatusSeeOther)
}

// Entrance - показывает главную страницу (форму входа)
func Entrance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Ошибка загруски шаблона", http.StatusInternalServerError)
		return
	}
	err = t.Execute(w, nil)
	if err != nil {
		http.Error(w, "Ошибка выполнения шаблона", http.StatusInternalServerError)
	}
}

// Welcome - показывает страницу после успешного входа
func Welcome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t, err := template.ParseFiles("login.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
		return
	}
	err = t.Execute(w, nil)
	if err != nil {
		http.Error(w, "Ошибка выполнения шаблона", http.StatusInternalServerError)
	}
}

// handleRequest - настраивает маршруты HTTP сервера
func handleRequest() {
	// Настройка для раздачи статических файлов (CSS, JS, изображения)
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	
	// Маршруты для страниц
	http.HandleFunc("/registrate", Registrate)    // GET - показать форму регистрации
	http.HandleFunc("/", Entrance)                // GET - показать форму входа
	http.HandleFunc("/register", RegisterHandler) // POST - обработать регистрацию
	http.HandleFunc("/login", LoginHandler)       // POST - обработать вход
	http.HandleFunc("/welcome", Welcome)          // GET - страница после входа
	
	// Запуск HTTP сервера на порту 8080
	http.ListenAndServe(":8080", nil)
}

func main() {
	var err error
	
	// Инициализация P2P узла
	Node, err = p2p.NewNode()
	if err != nil {
		log.Fatal(err)
	}
	
	// Запуск прослушивания P2P сообщений в фоновом режиме
	Node.ListenPubSub()
	
	// Инициализация базы данных BadgerDB
	storage.InitBadger("./data")

	// Запуск HTTP сервера
	handleRequest()
}
