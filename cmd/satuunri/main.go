package main

import (
	"satuunri/internal/auth"
	"satuunri/internal/page"
	"satuunri/internal/utils"
)

func main() {
	utils.PrintHeader()
	client := auth.Login()
	utils.PrintHeader()
	page.Dashboard(&client)
}
