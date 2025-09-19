package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/net/context"
)

var ctx = context.Background()

type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func hashPassword(password string) string {
	h := sha1.New()
	h.Write([]byte(password))
	return hex.EncodeToString(h.Sum(nil))
}

func main() {
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})

	app := fiber.New()

	app.Post("/login", func(c *fiber.Ctx) error {
		var loginData struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		if err := c.BodyParser(&loginData); err != nil {
			return c.Status(400).SendString("Request tidak valid")
		}

		key := fmt.Sprintf("login_%s", loginData.Username)
		val, err := rdb.Get(ctx, key).Result()
		if err != nil {
			return c.Status(401).SendString("User tidak ditemukan")
		}

		var user User
		if err := json.Unmarshal([]byte(val), &user); err != nil {
			return c.Status(500).SendString("Gagal membaca data user")
		}

		if user.Password != hashPassword(loginData.Password) {
			return c.Status(401).SendString("Password salah")
		}

		return c.JSON(fiber.Map{
			"message":  "Login berhasil",
			"realname": user.Realname,
			"email":    user.Email,
		})
	})

	log.Fatal(app.Listen(":3000"))
}
