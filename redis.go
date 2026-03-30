// package main

// import(
// 	"fmt"
// 	"context"
// 	"github.com/redis/go-redis/v9"
// )

// func main(){

// rdb := redis.NewClient(&redis.Options{
// 	Addr: "localhost:6379",
// 	Password: "", // no password set
// 	DB: 0, // use default DB
// })

// ping,err  :=rdb.Ping(context.Background())
// if err != nil {
// 	fmt.Println("Error:", err)
// } else {
// 	fmt.Println("Ping result:", ping)
// }
// }

package main

import (
	"context"
	"os"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client
var ctx = context.Background()

func initRedis() {

	addr:=os.Getenv("REDIS_ADDR")
	if addr == ""{
		addr = "localhost:6379"
	}
	rdb = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "", // no password set
		DB:       0,  // use default DB
	})
}

func saveMessage(room string, message string) {
	key := "history:" + room

	_, err := rdb.LPush(ctx, key, message).Result()
	if err != nil {
		panic(err)
	}
	error := rdb.LTrim(ctx, key, 0, 19).Err() // Keep only the last 20 messages
	if error != nil {
		panic(error)
	}
}

func getHistory(room string) []string {
	key := "history:" + room

	msg, err := rdb.LRange(ctx, key, 0, 19).Result()
	if err != nil {
		panic(err)
	}

	for i, j := 0, len(msg)-1; i < j; i, j = i+1, j-1 {
		msg[i], msg[j] = msg[j], msg[i]
	}
	return msg

}

func publishMessage(room string, message string) {
	key := "room: " + room
	rdb.Publish(ctx, key, message)

}

func SubscribeToRoom(room string) chan string {
	ch := make(chan string)
	key := "room: " + room
	pubsub := rdb.Subscribe(ctx, key)

	go func() {
		defer pubsub.Close()
		for msg := range pubsub.Channel() {
			ch <- msg.Payload
		}

	}()

	return ch
}
