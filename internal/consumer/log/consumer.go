package logconsumer

import (
	"errors"
	"log"
	"time"

	"example.com/gateway/internal/repository/mongo"
	"example.com/gateway/internal/repository/redis"
	"example.com/gateway/pkg/utils"
	"example.com/pkg/utils/exceptions"
)

type LogConsumer struct {
	storage *mongo.MongoService
	rdb     *redis.RedisService
}

func New() *LogConsumer {
	storage := mongo.New()
	rdb := redis.New()
	return &LogConsumer{storage, rdb}
}

func (c *LogConsumer) Consume() {

	log.Println("Starting log consumer...")

	for {
		err := c.logConsuming()
		if err != nil {
			log.Printf("Consumer error: %v, restarting in 5s...", err)
			time.Sleep(5 * time.Second)
		}
	}
}

func (c *LogConsumer) logConsuming() error {

	pubsub := c.rdb.Subscribe("user-logs")
	defer pubsub.Close()

	ch := pubsub.Channel()

	for msg := range ch {
		go c.processLogMessage(msg.Payload)
	}

	return nil
}

func (c *LogConsumer) processLogMessage(payload string) {

	dto := utils.GetaLogDtoFromString(payload)
	if dto == nil {
		exceptions.HandleAnException(errors.New("got an empty log dto from util handler"))
	}

	if err := c.storage.InsertLog(dto); err != nil {
		exceptions.HandleAnException(err)
	}

}
