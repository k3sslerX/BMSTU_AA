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
			fmt.Printf("%s has >=4 hours on %s - creating issue\n",
				swft.Student.FullName, chosenDay)
			err := createRedmineIssueOnDate(swft.Student, chosenDay)
			if err != nil {
				fmt.Printf("Error on %s: %v\n", swft.Student.FullName, err)
			}
		} else {
			fmt.Printf("%s has no >=4 hours on a week\n", swft.Student.FullName)
		}
	}
}

func createRedmineIssueOnDate(student Student, date string) error {
	body := map[string]interface{}{
		"issue": map[string]interface{}{
			"project_id":      projectID,
			"subject":         fmt.Sprintf("Olympic - %s", student.FullName),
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
