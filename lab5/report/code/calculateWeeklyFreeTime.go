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
