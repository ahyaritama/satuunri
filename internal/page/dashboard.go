package page

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"satuunri/internal/model"
)

func Dashboard(client *http.Client) {
	var result model.ResultDashboard

	resp, err := client.Get("https://mahasiswa.unri.ac.id/dashboard/data")
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	jsonByte, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	json.Unmarshal(jsonByte, &result)

	if result.Success == false {
		fmt.Println("Username atau Password yang diberikan salah!")
		return
	}

	fmt.Printf("\n%s %s!\n", result.Data.Greeting, result.Data.Student.FirstName)
	fmt.Println("\nBerikut adalah informasi tentang perkuliahanmu:")
	fmt.Printf("Nama          : %s\n", result.Data.Student.Name)
	fmt.Printf("NIM           : %s\n", result.Data.Student.ID)
	fmt.Printf("Status        : %s\n", result.Data.Student.Status)
	fmt.Printf("Program Studi : %s\n", result.Data.Student.ProgramStudy)
	fmt.Printf("Dosen PA      : %s\n", result.Data.Student.AcademicAdvisor)
	fmt.Printf("Email         : %s\n", result.Data.Student.Email)
	fmt.Printf("IPK           : %.2f\n", result.Data.Stats.GPA)
	fmt.Printf("IP Semester   : %.2f\n", result.Data.Stats.SemesterGPA)
}
