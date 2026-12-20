package main

import (
	laravel "go.laravel.com"

	"zemperlead/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
