package task10goroutines

type Result struct {
	TaskID int
	Value  int
}

func RunTasks(values []int) []Result {
	results := make([]Result, len(values))
	ch := make(chan Result)

	for index, value := range values {
		go func(taskID int, number int) {
			ch <- Result{
				TaskID: taskID,
				Value:  number * number,
			}
		}(index+1, value)
	}

	for range values {
		result := <-ch
		results[result.TaskID-1] = result
	}

	return results
}
