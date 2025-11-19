package storage

import (
	"encoding/json"
	"log"

	badger "github.com/dgraph-io/badger/v4"
)

// DB - глобальный экземпляр базы данных BadgerDB
var DB *badger.DB

// InitBadger - инициализирует базу данных BadgerDB по указанному пути
func InitBadger(path string) {
	var err error
	DB, err = badger.Open(badger.DefaultOptions(path))
	if err != nil {
		log.Fatal(err)
	}
	log.Println("BadgerDB initialized at", path)
}

// User - структура данных пользователя
type User struct {
	Username string `json:"username"` // Имя пользователя
	Password string `json:"password"` // Хеш пароля (bcrypt)
}

// GetUser - получает пользователя из базы данных по имени
func GetUser(username string) (*User, error) {
	var user User
	// Открываем транзакцию только для чтения
	err := DB.View(func(txn *badger.Txn) error {
		// Получаем значение по ключу "user:username"
		item, err := txn.Get([]byte("user:" + username))
		if err != nil {
			return err
		}
		// Десериализуем JSON в структуру User
		return item.Value(func(val []byte) error {
			return json.Unmarshal(val, &user)
		})
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// SaveUser - сохраняет пользователя в базу данных
func SaveUser(user User) error {
	return DB.Update(func(txn *badger.Txn) error {
		// Сериализуем структуру User в JSON
		data, _ := json.Marshal(user)
		// Сохраняем по ключу "user:username"
		return txn.Set([]byte("user:"+user.Username), data)
	})
}

// UserExists - проверяет существование пользователя в базе
func UserExists(username string) (bool, error) {
	err := DB.View(func(txn *badger.Txn) error {
		// Пытаемся получить пользователя
		_, err := txn.Get([]byte("user:" + username))
		return err
	})
	// Если ошибки нет - пользователь существует
	return err == nil, err
}
