package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type App struct {
	Id int `json:"id"`
	Name string `json:"name"`
	Invocations int `json:"invocations"`
	LastInvocation string `json:"last_invocation"`
}

type AppsList struct {
	Apps []App `json:"apps"`
}

type File struct {
	Name string `json:"name"`
	Content string `json:"content"`
}

type Task struct {
	Command []string `json:"command"`
	Inputfiles []File `json:"inputfiles"`
}

type TaskId struct {
	Key string `json:"key"`
}

type Status struct {
	Status string `json:"status"`
}

type ProcessResult struct {
	Returncode int `json:"return_code"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Outputfiles []File `json:"outputfiles"`
}

type TaskResult struct {
	TaskStatus string `json:"task_status"`
	ProcessResult ProcessResult `json:"task_result"` 
}

func main() {

	config := loadConfig()
	// fmt.Println("REX_SERVER:", config.RexServer)
	if len(os.Args) == 1 {
		fmt.Println("rex [--list|--info|--help]| cmd [args]`")
	} else if os.Args[1] == "--list" {
		applist := listapps(config)
		appnames := []string{}
		for _, app := range(applist) {
			appnames = append(appnames, string(app.Name))
		}
		slices.SortFunc(appnames, func(a, b string) int {
			return strings.Compare(strings.ToLower(a), strings.ToLower(b))
		})
		for _, name := range(appnames) {
			fmt.Println(name)
		}
	} else if os.Args[1] == "--info" {
		fmt.Println("REX: Remote Execution Service v0.1.0")
		fmt.Println("REX_SERVER: ", config.RexServer)
		fmt.Println("REX_API_KEY:", config.ApiKey)
	} else if os.Args[1] == "--help" {
		fmt.Println("rex [--list|--info|--help]| cmd [args]`")
		fmt.Println("  --list: list available commands")
		fmt.Println("  --info: print current configuration")
		fmt.Println("  --help: print this message")
		fmt.Println("  cmd [args]: execute the command with arguments via the server")
	} else {
		taskid := submittask(config)
		// fmt.Println("TaskId:", taskid.Key)

		status := getstatus(config, taskid)
		// fmt.Println(string(status.Status))

		ok := false
		wait_time := 500
		for !ok {
			time.Sleep(time.Duration(wait_time) * time.Millisecond)
			wait_time = wait_time * 2
			if wait_time > 10000 {
				wait_time = 10000
			}
			status = getstatus(config, taskid)
			// fmt.Fprintf(os.Stderr, "%s", ".")
			ok = status.Status != "pending"
		}

		taskresult := getresult(config, taskid)
		// fmt.Println("Task status:", taskresult.TaskStatus)
		pr := taskresult.ProcessResult
		fmt.Print(pr.Stderr)
		if taskresult.TaskStatus == "finished" {
			fmt.Print(pr.Stdout)
			for _, file := range(pr.Outputfiles) {
				decoded, err := base64.StdEncoding.DecodeString(file.Content)
				check(err)
				dir := filepath.Dir(file.Name)
				_, err = os.Stat(dir)
				if os.IsNotExist(err) {
					err = os.MkdirAll(dir, 0755)
					check(err)
				}
				err = os.WriteFile(file.Name, decoded, 0644)
				check(err)
			}
		}
	}
}

func check(e error) {
    if e != nil {
        log.Fatal(e)
    }
}

func responsecheck(resp http.Response) {
	// if we want to check for a specific status code, we can do so here
	// for example, a successful request should return a 200 OK status
	if resp.StatusCode != http.StatusOK {
		// if the status code is not 200, we should log the status code and the
		// status string, then exit with a fatal error
	    //  he := HTTPValidationError{}
		var he map[string]interface{}
		//  var he = HTTPErrMsg{}
		err := json.NewDecoder(resp.Body).Decode(&he)
		
	    check(err)
		log.Fatalf("Error: %s", he["detail"])
	}
}

func fileExists(filename string) bool {
    info, err := os.Stat(filename)
    if os.IsNotExist(err) {
        return false
    }
    return !info.IsDir()
}

type Config struct {
    ApiKey string
    RexServer string
}

func loadConfig() Config  {
    var config Config
    config.ApiKey = os.Getenv("REX_API_KEY")
    if config.ApiKey == "" {
        config.ApiKey = "SECRETKEY"
    }
    config.RexServer = os.Getenv("REX_SERVER")
    if config.RexServer == "" {
        config.RexServer = "localhost"
    }
    return config
}

func listapps(config Config) []App {
	url := "https://" + config.RexServer + "/api/v2/app"
	req, err := http.NewRequest("GET", url, nil)
	check(err)
	// add a custom header to the request
	// here we specify the header name and value as arguments
	req.Header.Add("x-api-key", config.ApiKey)

	resp, err := http.DefaultClient.Do(req)
	check(err)
	responsecheck(*resp)
	defer resp.Body.Close()
	// print the response
	responseListApps := AppsList{}
	err = json.NewDecoder(resp.Body).Decode(&responseListApps)
	check(err)
	return responseListApps.Apps
}

func submittask(config Config) TaskId {
	url := "https://" + config.RexServer + "/api/v2/task"
	// fmt.Println("url:", url)
	var inputfile = File{}
	var task = Task{}
	task.Command = os.Args[1:]
    for _, filename := range os.Args[1:] {
        if fileExists(filename) {
            filedata, err := os.ReadFile(filename)
            check(err)
            filedatastr := base64.StdEncoding.EncodeToString(filedata)
			inputfile.Name = filename
			inputfile.Content = filedatastr
            task.Inputfiles = append(task.Inputfiles, inputfile)
        }
    }	
	// convert to JSON data
	jsonData, err := json.Marshal(task)
	check(err)
	req, err := http.NewRequest("POST", url, bytes.NewReader(jsonData))
	check(err)
	// add a custom header to the request
	// here we specify the header name and value as arguments
	req.Header.Add("x-api-key", config.ApiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	check(err)
	responsecheck(*resp)
	defer resp.Body.Close()

	// parse the response

	var responseTaskId = TaskId{}
	err = json.NewDecoder(resp.Body).Decode(&responseTaskId)
	check(err)
	return responseTaskId
}

func getstatus(config Config, taskid TaskId) Status {
	url := fmt.Sprintf("https://%s/api/v2/task/%s/status", config.RexServer, taskid.Key)
	req, err := http.NewRequest("GET", url, nil)
	check(err)
	// add a custom header to the request
	// here we specify the header name and value as arguments
	req.Header.Add("x-api-key", config.ApiKey)

	resp, err := http.DefaultClient.Do(req)
	check(err)
	responsecheck(*resp)
	defer resp.Body.Close()

	// print the response
	responseStatus := Status{}
	err = json.NewDecoder(resp.Body).Decode(&responseStatus)
	check(err)
	return responseStatus
}

func getresult(config Config, taskid TaskId) TaskResult {
	url := fmt.Sprintf("https://%s/api/v2/task/%s/result", config.RexServer, taskid.Key)
	req, err := http.NewRequest("GET", url, nil)
	check(err)
	// add a custom header to the request
	// here we specify the header name and value as arguments
	req.Header.Add("x-api-key", config.ApiKey)

	resp, err := http.DefaultClient.Do(req)
	check(err)
	responsecheck(*resp)
	defer resp.Body.Close()

	// print the response
	responseResult := TaskResult{}
	err = json.NewDecoder(resp.Body).Decode(&responseResult)
	check(err)
	return responseResult
}
