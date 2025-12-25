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

func fetchStudentIssues(in <-chan Student, out chan<- StudentWithIssues, wg *sync.WaitGroup) {
	defer wg.Done()
	for s := range in {
		issues, err := fetchIssuesForUser(s.RedmineID)
		if err != nil {
			fmt.Printf("Error for %s: %v\n", s.FullName, err)
			continue
		}
		out <- StudentWithIssues{Student: s, Issues: issues}
	}
}
