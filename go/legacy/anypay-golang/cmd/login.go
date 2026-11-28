
package cmd

import (
  "io"
  "log"
  "encoding/json"
  "net/http"
  "fmt"
  "os"
  "github.com/spf13/cobra"
  "bufio"
  "strings"
  "golang.org/x/crypto/ssh/terminal"
  "syscall"
  "bytes"
)

var loginCmd = &cobra.Command{

  Use: "login",
  Short: "Obtain an access token for your Anypay account",
  Long: "Anypay helps developers build applications that accept digital currency as payment. Use this command to obtain an access token to our system",

  Run: func(cmd *cobra.Command, args []string) {
    home, err := os.UserHomeDir()

    path := home + "/.anypay"

    if _, err := os.Stat(path); os.IsNotExist(err) {
      os.Mkdir(path, os.ModePerm)
    }

    filename := path + "/auth.json"

    if _, err := os.Stat("/path/to/whatever"); os.IsNotExist(err) {
      // path/to/whatever does not exist
      emptyFile, err := os.OpenFile(filename, os.O_CREATE, 0666)
      defer emptyFile.Close()
      if err != nil {
        log.Fatalln(err)
      }

      _, err = io.WriteString(emptyFile, "{}")
      emptyFile.Sync()
    }

    jsonFile, err := os.OpenFile(filename, os.O_RDONLY|os.O_CREATE, 0666)
    defer jsonFile.Close()

    if err != nil {
      log.Fatalln(err)
    }

    reader := bufio.NewReader(os.Stdin)

    fmt.Println("Login With Anypay")
    fmt.Println("-----------------")
    fmt.Print("email: ")

    text, _ := reader.ReadString('\n')
    email := strings.Replace(text, "\n", "", -1)

    fmt.Print("password: ")

    bytePassword, err := terminal.ReadPassword(int(syscall.Stdin))
    password := string(bytePassword)

    postMessage := map[string]interface{} {
      "email": email,
      "password": password,
    }

    messageBytes, err := json.Marshal(postMessage)

    client := &http.Client{}

    req, err := http.NewRequest("POST", "https://api.anypayinc.com/access_tokens", bytes.NewBuffer(messageBytes))
    req.SetBasicAuth(email, password)

    //resp, err := http.Post("https://api.anypayinc.com/access_tokens", "application/json", bytes.NewBuffer(messageBytes))
    resp, err := client.Do(req)

    if err != nil {
      log.Fatalln(err)
    }

    var result map[string]interface{}

    json.NewDecoder(resp.Body).Decode(&result)

    fmt.Println(result)

  },

}

