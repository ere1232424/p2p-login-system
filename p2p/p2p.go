package p2p

import (
	"context"
	"encoding/json"
	"log"
	"web3/storage"

	"github.com/libp2p/go-libp2p"
	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/peer"
)

// Node - структура P2P узла
type Node struct {
	Host   peer.ID          // ID хоста в сети
	PubSub *pubsub.PubSub   // PubSub для обмена сообщениями
	Ctx    context.Context  // Контекст для управления жизненным циклом
}

// PublishRegister - публикует событие регистрации пользователя в P2P сеть
func (n *Node) PublishRegister(user storage.User) error {
	// Создаем событие регистрации
	event := map[string]interface{}{
		"type": "register",
		"user": user,
	}
	// Сериализуем в JSON
	msg, _ := json.Marshal(event)
	// Публикуем в топик "user-events"
	return n.PubSub.Publish("user-events", msg)
}

// NewNode - создает новый P2P узел
func NewNode() (*Node, error) {
	ctx := context.Background()

	// Создаем libp2p хост
	h, err := libp2p.New()
	if err != nil {
		return nil, err
	}

	// Инициализируем GossipSub для PubSub
	ps, err := pubsub.NewGossipSub(ctx, h)
	if err != nil {
		return nil, err
	}

	// Создаем экземпляр узла
	node := &Node{
		Host:   h.ID(),
		PubSub: ps,
		Ctx:    ctx,
	}

	return node, nil
}

// ListenPubSub - запускает прослушивание сообщений из P2P сети
func (n *Node) ListenPubSub() {
	// Подписываемся на топик "user-sync"
	sub, _ := n.PubSub.Subscribe("user-sync")

	// Запускаем в отдельной горутине
	go func() {
		for {
			// Получаем следующее сообщение
			msg, err := sub.Next(n.Ctx)
			if err != nil {
				continue // ошибка получения сообщения
			}

			// Десериализуем JSON
			var event map[string]interface{}
			err = json.Unmarshal(msg.Data, &event)
			if err != nil {
				continue // ошибка парсинга
			}

			// Обрабатываем событие регистрации
			if event["type"] == "register" {
				// Извлекаем данные пользователя
				rawUser, ok := event["user"].(map[string]interface{})
				if !ok {
					continue
				}

				// Создаем структуру User
				user := storage.User{
					Username: rawUser["username"].(string),
					Password: rawUser["passhash"].(string),
				}

				// Проверяем существование пользователя в локальной базе
				exists, err := storage.UserExists(user.Username)
				if err != nil {
					log.Println("Ошибка проверки пользователя:", err)
					continue
				}

				// Если пользователя нет - сохраняем (репликация)
				if !exists {
					err := storage.SaveUser(user)
					if err != nil {
						log.Println("Ошибка сохранения пользователя:", err)
						continue
					}
					log.Println("Replicated user:", user.Username)
				}
			}
		}
	}()
}
