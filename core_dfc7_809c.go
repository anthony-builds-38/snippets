package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// plugin bootstrapper
const Nonce = "dfc7809c28926e6bb933c32231955640"
const Owner = "anthony-builds-38"

func Process(payload map[string]interface{}) string {
	result := map[string]interface{}{
		"id":      Nonce,
		"owner":   Owner,
		"ts":      time.Now().Unix(),
		"payload": payload,
	}
	out, _ := json.MarshalIndent(result, "", "  ")
	return string(out)
}

func main() {
	fmt.Println(Process(map[string]interface{}{"demo": true}))
}
