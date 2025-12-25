package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	redmineURL    = "http://localhost:3000"
	redmineAPIKey = "2fbb54ca3a8d9921da17f109fb403b19cf3ab601"
	projectID     = "test"
)

type Student struct {
	FullName  string
	Group     string
	RedmineID int
}

type Issue struct {
	StartDate      string  `json:"start_date"`
	DueDate        string  `json:"due_date"`
	EstimatedHours float64 `json:"estimated_hours"`
}

type IssuesResponse struct {
	Issues []Issue `json:"issues"`
}

type StudentWithIssues struct {
	Student Student
	Issues  []Issue
}

type StudentWeeklyFreeTime struct {
	Student   Student
	FreeHours map[string]float64
}

func produceStudents(students []Student, out chan<- Student) {
	for _, s := range students {
		out <- s
	}
	close(out)
}

func fetchStudentIssues(in <-chan Student, out chan<- StudentWithIssues, wg *sync.WaitGroup) {
	defer wg.Done()
	for s := range in {
		issues, err := fetchIssuesForUser(s.RedmineID)
		if err != nil {
			fmt.Printf("Ошибка получения задач для %s: %v\n", s.FullName, err)
			continue
		}
		out <- StudentWithIssues{Student: s, Issues: issues}
	}
}

func calculateWeeklyFreeTime(in <-chan StudentWithIssues, out chan<- StudentWeeklyFreeTime, wg *sync.WaitGroup) {
	defer wg.Done()
	for swi := range in {
		freeHours := make(map[string]float64)
		const maxDailyHours = 8.0

		today := time.Now()
		for i := 0; i < 7; i++ {
			day := today.AddDate(0, 0, i)
			dateStr := day.Format("2006-01-02")
			freeHours[dateStr] = maxDailyHours
		}

		for _, issue := range swi.Issues {
			startDate, err1 := time.Parse("2006-01-02", issue.StartDate)
			endDate, err2 := time.Parse("2006-01-02", issue.DueDate)
			if err1 != nil || err2 != nil {
				continue
			}

			for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
				dateStr := d.Format("2006-01-02")
				if _, ok := freeHours[dateStr]; ok {
					freeHours[dateStr] -= issue.EstimatedHours
					if freeHours[dateStr] < 0 {
						freeHours[dateStr] = 0
					}
				}
			}
		}

		out <- StudentWeeklyFreeTime{
			Student:   swi.Student,
			FreeHours: freeHours,
		}
	}
}

func processWeeklyFreeTime(in <-chan StudentWeeklyFreeTime, wg *sync.WaitGroup) {
	defer wg.Done()
	for swft := range in {
		var chosenDay string
		for dateStr, hours := range swft.FreeHours {
			if hours >= 4 {
				chosenDay = dateStr
				break
			}
		}
		if chosenDay != "" {
			fmt.Printf("У %s есть >=4 часов свободного времени в день %s — создаём задачу\n",
				swft.Student.FullName, chosenDay)
			err := createRedmineIssueOnDate(swft.Student, chosenDay)
			if err != nil {
				fmt.Printf("Ошибка создания задачи для %s: %v\n", swft.Student.FullName, err)
			}
		} else {
			fmt.Printf("У %s нет дня с >=4 часов свободного времени на неделю\n", swft.Student.FullName)
		}
	}
}

func fetchIssuesForUser(userID int) ([]Issue, error) {
	client := &http.Client{}
	req, _ := http.NewRequest("GET", fmt.Sprintf("%s/issues.json?assigned_to_id=%d&status_id=open", redmineURL, userID), nil)
	req.Header.Add("X-Redmine-API-Key", redmineAPIKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var issuesResp IssuesResponse
	err = json.NewDecoder(resp.Body).Decode(&issuesResp)
	if err != nil {
		return nil, err
	}
	return issuesResp.Issues, nil
}

func createRedmineIssueOnDate(student Student, date string) error {
	body := map[string]interface{}{
		"issue": map[string]interface{}{
			"project_id":      projectID,
			"subject":         fmt.Sprintf("Участие в олимпиаде — %s", student.FullName),
			"start_date":      date,
			"due_date":        date,
			"estimated_hours": 4,
			"assigned_to_id":  student.RedmineID,
		},
	}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", fmt.Sprintf("%s/issues.json", redmineURL), bytes.NewBuffer(jsonBody))
	req.Header.Add("X-Redmine-API-Key", redmineAPIKey)
	req.Header.Add("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("Redmine API error status: %d", resp.StatusCode)
	}
	return nil
}

func main() {
	students := []Student{
		{"Иванов Иван", "101", 5},
	}

	studentChan := make(chan Student)
	issuesChan := make(chan StudentWithIssues)
	freeTimeChan := make(chan StudentWeeklyFreeTime)

	go produceStudents(students, studentChan)

	var wgFetchers sync.WaitGroup
	numFetchers := 3
	wgFetchers.Add(numFetchers)
	for i := 0; i < numFetchers; i++ {
		go fetchStudentIssues(studentChan, issuesChan, &wgFetchers)
	}

	go func() {
		wgFetchers.Wait()
		close(issuesChan)
	}()

	var wgCalculators sync.WaitGroup
	numCalculators := 2
	wgCalculators.Add(numCalculators)
	for i := 0; i < numCalculators; i++ {
		go calculateWeeklyFreeTime(issuesChan, freeTimeChan, &wgCalculators)
	}

	go func() {
		wgCalculators.Wait()
		close(freeTimeChan)
	}()

	var wgProcessors sync.WaitGroup
	numProcessors := 2
	wgProcessors.Add(numProcessors)
	for i := 0; i < numProcessors; i++ {
		go processWeeklyFreeTime(freeTimeChan, &wgProcessors)
	}

	wgProcessors.Wait()
	fmt.Println("Конвейер завершен")
}
