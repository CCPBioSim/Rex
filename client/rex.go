package main

import (
	"bytes"
	"encoding/json"
	"encoding/base64"
        "io/ioutil"
        "path/filepath"
	"fmt"
        "strings"
        "os"
        "time"
	"net/http"
        "log"
)

func main() {
    l := log.New(os.Stderr, "", 0)
    if os.Args[1] == "--list" {
        ListCommands()
    } else {
        jobdef := SubmitCommand()
        if _, ok := jobdef["location"]; !ok {
            l.Println("Error - job submission failed")
            os.Exit(1)
        }

        status := StatusCommand(jobdef)
        if _, ok := status["state"]; !ok {
            l.Println("Error - job submission failed")
            os.Exit(1)
        }

        fmt.Fprintf(os.Stderr, "%s", ".")
        ok := false
        wait_time := 500
        for !ok {
            time.Sleep(time.Duration(wait_time) * time.Millisecond)
            wait_time = wait_time * 2
            if wait_time > 10000 {
                wait_time = 10000
            }
            status = StatusCommand(jobdef)
            fmt.Fprintf(os.Stderr, "%s", ".")
            ok = status["state"] != "PENDING"
        }
        fmt.Fprintf(os.Stderr, "%s\n", status["state"])
        RetrieveCommand(status)
    }
}

func check(e error) {
    if e != nil {
        fmt.Println(e)
        os.Exit(1)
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
    SecretKey string
    RexServer string
}

func loadConfig() Config  {
    var config Config
    config.SecretKey = os.Getenv("REXAPIKEY")
    if config.SecretKey == "" {
        config.SecretKey = "SECRETKEY"
    }
    config.RexServer = os.Getenv("REXSERVER")
    if config.RexServer == "" {
        config.RexServer = "localhost"
    }
    return config
}

func ListCommands() {
    config := loadConfig()
    resp, err := http.Get("http://" + config.RexServer + "/api/v1/list")
    check(err)
    defer resp.Body.Close()
    body, err := ioutil.ReadAll(resp.Body)
    check(err)
    var response map[string]interface{}
    json.NewDecoder(bytes.NewBuffer(body)).Decode(&response)
    if errdetails, ok := response["error"]; ok {
        fmt.Println(errdetails)
    } else {
        applications := response["applications"].([]interface {})
        for _, application := range applications {
            fmt.Println(application)
        }
    }
}

func ExecuteCommand() {
    config := loadConfig()
    inputfiles := make(map[string]string)
    for _, filename := range os.Args[1:] {
        if fileExists(filename) {
            filedata, err := ioutil.ReadFile(filename)
            check(err)
            filedatastr := base64.StdEncoding.EncodeToString(filedata)
            inputfiles[filename] = filedatastr
        }
    }

    secretkey := config.SecretKey

    message := map[string]interface{}{
	"command": strings.Join(os.Args[1:], " "),
        "inputfiles": inputfiles,
        "secretkey": secretkey,
    }

    bytesRepresentation, err := json.Marshal(message)
    check(err)

    resp, err := http.Post("http://" + config.RexServer + "/api/v1/execute", "application/json", bytes.NewBuffer(bytesRepresentation))
    check(err)
    defer resp.Body.Close()
    body, err := ioutil.ReadAll(resp.Body)
    check(err)
    var response map[string]interface{}
    json.NewDecoder(bytes.NewBuffer(body)).Decode(&response)
    if errdetails, ok := response["error"]; ok {
        if errdetails == "Not found" {
            fmt.Println(os.Args[1], ":", errdetails)
        } else {
            fmt.Println(errdetails)
        }
    } else {
        result := response["result"].(map[string]interface{})
        fmt.Println(result["stdout"])
        fmt.Fprintf(os.Stderr, result["stderr"].(string))
        if _, ok := result["outputfiles"]; ok {
            outputfiles := result["outputfiles"].(map[string]interface{})
            for filename, content := range outputfiles {
                decoded, err := base64.StdEncoding.DecodeString(content.(string))
                check(err)
                dir := filepath.Dir(filename)
                _, err = os.Stat(dir)
                if os.IsNotExist(err) {
                    err = os.MkdirAll(dir, 0755)
                    check(err)
                }
                err = ioutil.WriteFile(filename, decoded, 0644)
                check(err)
            }
        }
    }
}

func SubmitCommand() map[string]interface{} {
    config := loadConfig()
    inputfiles := make(map[string]string)
    for _, filename := range os.Args[1:] {
        if fileExists(filename) {
            filedata, err := ioutil.ReadFile(filename)
            check(err)
            filedatastr := base64.StdEncoding.EncodeToString(filedata)
            inputfiles[filename] = filedatastr
        }
    }

    secretkey := config.SecretKey

    message := map[string]interface{}{
	"command": strings.Join(os.Args[1:], " "),
        "inputfiles": inputfiles,
        "secretkey": secretkey,
    }

    bytesRepresentation, err := json.Marshal(message)
    check(err)

    resp, err := http.Post("http://" + config.RexServer + "/api/v2/submit", "application/json", bytes.NewBuffer(bytesRepresentation))
    check(err)
    defer resp.Body.Close()
    body, err := ioutil.ReadAll(resp.Body)
    check(err)
    var response map[string]interface{}
    json.NewDecoder(bytes.NewBuffer(body)).Decode(&response)
    if errdetails, ok := response["error"]; ok {
        if errdetails == "Not found" {
            fmt.Println(os.Args[1], ":", errdetails)
        } else {
            fmt.Println(errdetails)
        }
    }
    return response
}

func StatusCommand(jobdef map[string]interface{}) map[string]interface{} {

    config := loadConfig()
    resp, err := http.Get("http://" + config.RexServer + jobdef["location"].(string))
    check(err)
    defer resp.Body.Close()
    body, err := ioutil.ReadAll(resp.Body)
    check(err)
    var response map[string]interface{}
    json.NewDecoder(bytes.NewBuffer(body)).Decode(&response)
    if errdetails, ok := response["error"]; ok {
        if errdetails == "Not found" {
            fmt.Println(os.Args[1], ":", errdetails)
        } else {
            fmt.Println(errdetails)
        }
    }
    return response
}
func RetrieveCommand(status map[string]interface{}) {
    if errdetails, ok := status["error"]; ok {
        if errdetails == "Not found" {
            fmt.Println(os.Args[1], ":", errdetails)
        } else {
            fmt.Println(errdetails)
        }
    } else {
        result := status["result"].(map[string]interface {})
        fmt.Println(result["stdout"])
        fmt.Fprintf(os.Stderr, result["stderr"].(string))
        if _, ok := result["outputfiles"]; ok {
            outputfiles := result["outputfiles"].(map[string]interface{})
            for filename, content := range outputfiles {
                decoded, err := base64.StdEncoding.DecodeString(content.(string))
                check(err)
                dir := filepath.Dir(filename)
                _, err = os.Stat(dir)
                if os.IsNotExist(err) {
                    err = os.MkdirAll(dir, 0755)
                    check(err)
                }
                err = ioutil.WriteFile(filename, decoded, 0644)
                check(err)
            }
        }
    }
}
