[![proxys.app: Proxy Móvel brasileiro dedicado](assets/banner.png)](https://proxys.app)

# API Proxy Go: Proxy Móvel brasileiro (proxys.app)

[English](README.en.md)

Exemplos em Go para usar o [Proxy Móvel brasileiro da proxys.app](https://proxys.app): conexão por HTTP e por SOCKS5, com nova tentativa durante a troca automática de IP, e chamadas da API para trocar o IP e consultar o estado da proxy.

Cada Proxy Móvel é dedicado (o IP não é dividido com outro cliente) e sai por IP de operadora móvel brasileira real.

## Planos

| Plano | Preço | Banda |
|---|---|---|
| Diário | R$ 24,99 | Ilimitada |
| Semanal | R$ 119,99 | Ilimitada |
| Mensal | R$ 349,99 | Ilimitada, com troca de IP sob demanda |
| Por GB | a partir de R$ 4,99 | Limitada ao total de GB contratado |

Pix ou cartão, liberação em minutos. Preços de dezembro de 2026; os atuais estão sempre em [proxys.app/planos](https://proxys.app/planos).

## Conectar pelo proxy

Troque `SEU_HOST`, `12345`, `SEU_USUARIO` e `SUA_SENHA` pelos dados de **Meu painel → Como usar**. Com o Proxy Móvel ativo, o painel mostra esses mesmos exemplos já preenchidos.

**HTTP** ([http/main.go](http/main.go))

```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

func main() {
	proxyURL, err := url.Parse("http://SEU_USUARIO:SUA_SENHA@SEU_HOST:12345")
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
```

**SOCKS5** ([socks5/main.go](socks5/main.go))

```go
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
```

Para rodar:

```sh
go run main.go
```

## API: trocar o IP e consultar o estado

Não precisa de login: o token na URL é a credencial (trate como senha). Os tokens ficam em **Meu painel → APIs**.

| Ação | Endpoint | Limite |
|---|---|---|
| Trocar o IP | `GET /api/public/rotate/{token_de_rotacao}` | 1 por minuto por proxy |
| IP atual | `GET /api/public/current-ip/{token_de_api}` | 1 a cada 3 s |
| Estado da proxy | `GET /api/public/proxy-status/{token_de_api}` | 10 a cada 10 s |

[api/main.go](api/main.go):

```go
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
```

Respostas e erros detalhados: [proxys.app/integracao](https://proxys.app/integracao).

## Outros repositórios

- **Linguagens:** [Python](https://github.com/Proxys-app/proxy-api-python) · [Node.js](https://github.com/Proxys-app/proxy-api-node) · [PHP](https://github.com/Proxys-app/proxy-api-php) · [Go](https://github.com/Proxys-app/proxy-api-go) · [Java](https://github.com/Proxys-app/proxy-api-java) · [C#](https://github.com/Proxys-app/proxy-api-csharp) · [cURL](https://github.com/Proxys-app/proxy-api-curl)
- **Navegadores antidetect:** [AdsPower](https://github.com/Proxys-app/proxy-adspower) · [BitBrowser](https://github.com/Proxys-app/proxy-bitbrowser) · [DICloak](https://github.com/Proxys-app/proxy-dicloak) · [Dolphin Anty](https://github.com/Proxys-app/proxy-dolphin-anty) · [GeeLark](https://github.com/Proxys-app/proxy-geelark) · [GoLogin](https://github.com/Proxys-app/proxy-gologin) · [HideMyAcc](https://github.com/Proxys-app/proxy-hidemyacc) · [Incogniton](https://github.com/Proxys-app/proxy-incogniton) · [ixBrowser](https://github.com/Proxys-app/proxy-ixbrowser) · [Kameleo](https://github.com/Proxys-app/proxy-kameleo) · [Linken Sphere](https://github.com/Proxys-app/proxy-linken-sphere) · [MoreLogin](https://github.com/Proxys-app/proxy-morelogin) · [Multilogin](https://github.com/Proxys-app/proxy-multilogin) · [Octo Browser](https://github.com/Proxys-app/proxy-octo-browser) · [Undetectable](https://github.com/Proxys-app/proxy-undetectable) · [Vision Browser](https://github.com/Proxys-app/proxy-vision-browser) · [VMLogin](https://github.com/Proxys-app/proxy-vmlogin)
- **Todos os exemplos:** [api-examples](https://github.com/Proxys-app/api-examples)

## Suporte

[suporte@proxys.app](mailto:suporte@proxys.app) · [Telegram](https://t.me/proxysapp_suporte) · [proxys.app](https://proxys.app)

Licença MIT.
