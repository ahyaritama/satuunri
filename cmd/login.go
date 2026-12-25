/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// loginCmd represents the login command
var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login to SATU UNRI",
	Long: `Login to SATU UNRI using your student ID and password.
No credentials are stored or sent to the developer`,
	RunE: func(cmd *cobra.Command, args []string) error {
		username, err := cmd.Flags().GetString("username")
		if err != nil {
			return err
		}

		password, err := cmd.Flags().GetString("password")
		if err != nil {
			return err
		}

		jar, err := cookiejar.New(nil)
		if err != nil {
			return err
		}

		client := http.Client{
			Jar: jar,
		}

		if username == "" || password == "" {
			return errors.New("Username or Password must not be empty!")
		}

		form := url.Values{}
		form.Set("username", username)
		form.Set("password", password)

		req, err := http.NewRequest(
			http.MethodPost,
			"https://mahasiswa.unri.ac.id/auth/login",
			strings.NewReader(form.Encode()),
		)
		if err != nil {
			return err
		}

		fmt.Println(req.Header)

		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:162.0) Gecko/20100101 Firefox/162.0")
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
		req.Header.Set("Accept-Encoding", "gzip, deflate, br, zs")
		req.Header.Set("Referer", "https://mahasiswa.unri.ac.id/auth/login")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		_, err = client.Do(req)
		if err != nil {
			return err
		}

		err = os.Mkdir(".cache", 0700)
		if err != nil && os.IsExist(err) == false {
			return err
		}

		API_URL := map[string]string{
			"dashboard":       "https://mahasiswa.unri.ac.id/dashboard/data",
			"status_semester": "https://mahasiswa.unri.ac.id/status-semester/data",
		}

		for key, value := range API_URL {
			res, err := client.Get(value)
			if err != nil {
				return err
			}

			defer res.Body.Close()
			b, _ := io.ReadAll(res.Body)
			err = os.WriteFile(fmt.Sprintf("./.cache/%s.json", key), b, 0600)
			if err != nil {
				return err
			}
		}

		return nil
	},
}

func init() {
	loginCmd.Flags().StringP("username", "u", "", "Input your student ID")
	loginCmd.Flags().StringP("password", "p", "", "Input your SATU UNRI password")
	rootCmd.AddCommand(loginCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// loginCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// loginCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
