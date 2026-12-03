package main

import (
	"fmt"
	"io"
	"net/http"
)

const base = "https://proxys.app/api/public"
const apiToken = "SEU_TOKEN_DE_API"        // Meu painel -> APIs
const rotateToken = "SEU_TOKEN_DE_ROTACAO" // Meu painel -> APIs

func get(url string) string {
	resp, err := http.Get(url)
	if err != nil {
		return err.Error()
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return string(body)
}

func main() {
	fmt.Println(get(base + "/proxy-status/" + apiToken))
	fmt.Println(get(base + "/rotate/" + rotateToken))
	fmt.Println(get(base + "/current-ip/" + apiToken))
}
