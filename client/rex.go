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
	"net/http"
)

func main() {
    if os.Args[1] == "--list" {
        ListCommands()
    } else {
        ExecuteCommand()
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
    var result map[string]interface{}
    json.NewDecoder(bytes.NewBuffer(body)).Decode(&result)
    if errdetails, ok := result["error"]; ok {
        fmt.Println(errdetails)
    } else {
        r := result["applications"].([]interface {})
        for _, v := range r {
            fmt.Println(v)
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
    var result map[string]interface{}
    json.NewDecoder(bytes.NewBuffer(body)).Decode(&result)
    if errdetails, ok := result["error"]; ok {
        if errdetails == "Not found" {
            fmt.Println(os.Args[1], ":", errdetails)
        } else {
            fmt.Println(errdetails)
        }
    } else {
        r := result["result"].(map[string]interface{})
        fmt.Println(r["stdout"])
        fmt.Fprintf(os.Stderr, r["stderr"].(string))
        if _, ok := result["outputfiles"]; ok {
            o := result["outputfiles"].(map[string]interface{})
            for k, v := range o {
                decoded, err := base64.StdEncoding.DecodeString(v.(string))
                check(err)
                dir := filepath.Dir(k)
                _, err = os.Stat(dir)
                if os.IsNotExist(err) {
                    err = os.MkdirAll(dir, 0755)
                    check(err)
                }
                err = ioutil.WriteFile(k, decoded, 0644)
                check(err)
            }
        }
    }
}
