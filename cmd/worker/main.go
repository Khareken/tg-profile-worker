package main

import (
	"fmt"

	"github.com/Khareken/tg-profile-worker/pkg/config"
)

func main() {
	cfg, err := config.Load("config/config.yml")
	if err != nil {
		fmt.Println("config load err:", err)
		return
	}
	fmt.Printf("config loaded: %+v\n", cfg)
}
