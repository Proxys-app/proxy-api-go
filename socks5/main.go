package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

func main() {
	proxyURL, err := url.Parse("socks5h://SEU_USUARIO:SUA_SENHA@SEU_HOST:12345")
	if err != nil {
		panic(err)
	}

	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
		Timeout:   10 * time.Second,
	}

	// O IP do Proxy Móvel roda automaticamente a cada ~5 min (até 10s de
	// interrupção durante a troca) — uma nova tentativa evita erro só por
	// causa disso.
	var resp *http.Response
	for attempt := 0; attempt < 2; attempt++ {
		resp, err = client.Get("https://api.ipify.org?format=json")
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}
