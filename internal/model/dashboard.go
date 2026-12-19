package model

type Student struct {
	Name            string  `json:"name"`
	FirstName       string  `json:"first_name"`
	ID              string  `json:"nim"`
	Status          string  `json:"status"`
	ProgramStudy    string  `json:"program_studi"`
	Cohort          int     `json:"angkatan"`
	AcademicAdvisor string  `json:"dosen_wali"`
	Email           string  `json:"email"`
	GPA             float64 `json:"ipk"`
	PhotoUrl        *string `json:"photo_url"`
}

type Stats struct {
	GPA         float64 `json:"ipk"`
	SemesterGPA float64 `json:"ip_semester"`
	TotalCredit int     `json:"total_sks"`
}

type Charts struct {
	Labels       []string  `json:"labels"`
	Credit       []int     `json:"sks"`
	SemesterGPAs []float64 `json:"ip"`
	GPA          float64   `json:"ipk"`
}

type DashboardData struct {
	Student  Student `json:"student"`
	Greeting string  `json:"greeting"`
	Stats    Stats   `json:"stats"`
	Charts   Charts  `json:"charts"`
}

type ResultDashboard struct {
	Success bool          `json:"success"`
	Data    DashboardData `json:"data"`
}
