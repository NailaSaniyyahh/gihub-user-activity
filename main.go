package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Event struct {
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	Payload struct {
		Size int `json:"size"` 
		Action string `json:"action"` 
	} `json:"payload"`
}

func main() {
	if len(os.Args) <2 {
		fmt.Println("Inseert a github username as argument")
		return
	}

	username := os.Args[1]
	url := "https://api.github.com/users/" + username + "/events"
	// bikin rreturrn dari  func http.Get ada 2
	resp, err := http.Get(url)
	if  err != nil {	
		fmt.Println("Error fetching data:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Println("Failed to fetch data. Status code:", resp.StatusCode)
		return
	}

	var events []Event
	err = json.NewDecoder(resp.Body).Decode(&events)
	if err != nil {
		fmt.Println("Error parsing JSON:", err)
		return
	}

	if len(events) == 0 {
		fmt.Println("No recent activity found.")
		return
	}

	for _, event := range events {
		switch event.Type {
		case "PushEvent":
			fmt.Printf("- Pushed %d commits to %s\n", event.Payload.Size, event.Repo.Name)
		case "CreateEvent":
			fmt.Printf("- Created something new in %s\n", event.Repo.Name)
		case "IssuesEvent":
			fmt.Printf("- %s an issue in %s\n", event.Payload.Action, event.Repo.Name)
		case "WatchEvent":
			fmt.Printf("- Starred %s\n", event.Repo.Name)
		case "ForkEvent":
			fmt.Printf("- Forked %s\n", event.Repo.Name)
		case "PullRequestEvent":
			fmt.Printf("- %s a pull request in %s\n", event.Payload.Action, event.Repo.Name)
		default:
			fmt.Printf("- %s in %s\n", event.Type, event.Repo.Name)
		}
	}
	// for _, event := range events {
	// 	fmt.Printf("- %s in %s\n", event.Type, event.Repo.Name)
	// }
	// body, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	fmt.Println("Error reading response:", err)
	// 	return
	// }

	// fmt.Println(string(body))
	
}