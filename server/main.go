package main

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/redis/go-redis/v9"
)

func main() {
	app := fiber.New()

	app.Use(cors.New())

	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	app.Get("/notify", func(c *fiber.Ctx) error {

		fmt.Println("reading from it")

		messages, err := ReadStreamMessage(rdb, ctx)

		fmt.Println(messages, err)

		if err != nil {
			return c.JSON(fiber.Map{
				"message": "No New Notification",
			})
		}

		return c.JSON(fiber.Map{
			"data": messages,
		})
	})

	app.Get("/", func(c *fiber.Ctx) error {

		id, err := rdb.XAdd(ctx, &redis.XAddArgs{
			Stream: "notification_stream",
			Values: map[string]interface {
			}{
				"task": "hello",
			},
		}).Result()

		if err != nil {
			panic(err)
		}

		fmt.Println("Notification added on the stream", id)
		return c.JSON(fiber.Map{
			"data": "Hello world",
		})
	})

	app.Listen(":8000")
}

func ReadStreamMessage(rdb *redis.Client, ctx context.Context) ([]redis.XStream, error) {
	message, err := rdb.XRead(ctx, &redis.XReadArgs{
		Streams: []string{"notification_stream", "$"},
		Count:   1,
		Block:   5000,
	}).Result()

	if err != nil {
		return nil, err
	}

	return message, nil

}
