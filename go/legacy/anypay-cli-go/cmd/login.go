
package cmd

import (
  "io"
  "io/ioutil"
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

type AuthToken struct {
  Uid string `json:"uid"`
  Email string `json:"email"`
  AccountId uint `json:"account_id"`
}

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

    if _, err := os.Stat(filename); os.IsNotExist(err) {
      // path/to/whatever does not exist
      emptyFile, err := os.OpenFile(filename, os.O_CREATE, 0666)
      defer emptyFile.Close()
      if err != nil {
        log.Fatalln(err)
      }

      _, err = io.WriteString(emptyFile, "{}")
      emptyFile.Sync()
    }

    jsonFile, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE, 0666)
    defer jsonFile.Close()

    if err != nil {
      log.Fatalln(err)
    }

    var savedAccessToken AuthToken

    file, _ := ioutil.ReadFile(filename)
    json.Unmarshal(file, &savedAccessToken)

    if savedAccessToken.Uid != "" {
      fmt.Printf("already signed in to anypay account %s\n", savedAccessToken.Email)

      return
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

    encoder := json.NewEncoder(jsonFile)

    encoder.Encode(&result)

    if err != nil {
      log.Fatalln(err)
    }

    fmt.Println(result)
    fmt.Println("saved access token to local workstation")

  },

}

func readJSON(fileName string) map[string]interface{} {
	datas := map[string]interface{}{}

	file, _ := ioutil.ReadFile(fileName)
	json.Unmarshal(file, &datas)

	return datas
}


func init() {
	rootCmd.AddCommand(loginCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// logoutCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// logoutCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
