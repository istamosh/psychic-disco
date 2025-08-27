package main

import (
	"context"
	"fmt"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"github.com/redis/go-redis/v9"
)

// test user payload
type User struct {
	RealName string `json:"Alfian Ferdinan"`
	Email string `json:"t0pramen19@gmail.com"`
	Password string `json:"alfian"`
}

// pwd hasher func
func hashPassword(password string) string {
	hashed := sha1.New()
	hashed.Write([]byte(password))
	return hex.EncodeToString(hashed.Sum(nil))
}

func main() {
	fmt.Println("Go Redis Login Example")

	client := redis.NewClient(&redis.Options{
		Addr:		"localhost:6379",
		Password:	"",
		DB:			0,
	})

	// test connection
	// ping, err := client.Ping(context.Background()).Result()
    // if err != nil {
    //     fmt.Println(err.Error())
    //     return
    // }
    // fmt.Println(ping)
	
	// login payload
	username := "alfianhandsome"
	password := "alfian"

	user := User{
		RealName: 	"Alfian Ferdinan",
		Email:		"t0pramen19@gmail.com",
		Password:	hashPassword(password),
	}

	// Marshal user to JSON
    userJSON, err := json.Marshal(user)
    if err != nil {
        fmt.Println("failed to marshal user:", err)
        return
    }

	// Store in Redis
    key := "login_" + username
    err = client.Set(context.Background(), key, userJSON, 0).Err()
    if err != nil {
        fmt.Println("failed to set user in redis:", err)
        return
    }
    fmt.Println("registerd")

	// Simulate login
    inputPassword := "alfian"
    val, err := client.Get(context.Background(), key).Result()
    if err != nil {
        fmt.Println("failed to get user from redis:", err)
        return
    }

	// store value and unmarshal user
	var storedUser User
    err = json.Unmarshal([]byte(val), &storedUser)
    if err != nil {
        fmt.Println("failed to unmarshal user:", err)
        return
    }

	// check if login succeeeded
    if storedUser.Password == hashPassword(inputPassword) {
        fmt.Println("success")
    } else {
        fmt.Println("wrong password")
    }

	// store sample value
	// err = client.Set(
	// 	context.Background(),
	// 	"Alfian Ferdinan",
	// 	"t0pramen19@gmail.com",
	// 	0).Err()
	// 	if err != nil {
	// 		fmt.Printf("Failed to set value in the redis instance: %s", err.Error())
	// 		return
	// 	}

	// 	val, err := client.Get(
	// 		context.Background(),
	// 		"Alfian Ferdinan",
	// 	).Result()
	// 	if err != nil {
	// 		fmt.Printf("Failed to get value in the redis instance: %s", err.Error())
	// 		return
	// 	}
	// 	fmt.Println("value retrieved from redis: %s\n", val)

	// login example
}