package bench

import (
	"go.laravel.com/web"
)

type Message struct {
	Message string `json:"message"`
}

func Plaintext(*web.Request) *web.Response {
	return web.Text("Hello, World!")
}

func JSON(*web.Request) *web.Response {
	return web.JSON(Message{Message: "Hello, World!"})
}
