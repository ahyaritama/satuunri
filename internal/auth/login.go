package auth

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

func Login() http.Client {
	var username string

	jar, err := cookiejar.New(nil)
	if err != nil {
		panic(err)
	}

	fmt.Print("Username : ")
	fmt.Scan(&username)

	fd := int(os.Stdin.Fd())
	fmt.Print("Password : ")
	password, err := term.ReadPassword(fd)
	if err != nil {
		panic(err)
	}

	if len(password) == 0 {
		fmt.Println("Password kosong, ulangi proses login!")
		fmt.Println("Menu Login dibuka dalam 5 detik...")
		time.Sleep(5 * time.Second)
	}

	client := http.Client{Jar: jar}
	data := url.Values{}
	data.Set("username", username)
	data.Set("password", string(password))

	resp, err := client.Post("https://mahasiswa.unri.ac.id/auth/login", "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	return client
}
