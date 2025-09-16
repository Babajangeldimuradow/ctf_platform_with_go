package main

import (
    "fmt"
    "net/http"
    "html/template"
)

type User struct {
    Name       string
    Age        uint16
    Money      int16
    AvgGrades  float64
    Happiness  float64
}

func (u User) GetAllInfo() string {
    return fmt.Sprintf("User name is: %s. He is %d and he has money equal: %d", u.Name, u.Age, u.Money)
}

func (u *User) SetNewName(newName string, newAge uint16) {
    u.Name = newName
    u.Age = newAge
}

func home_page(w http.ResponseWriter, r *http.Request) {
    Babajan := User{Name: "Babajan", Age: 23, Money: 15, AvgGrades: 4.2, Happiness: 0.8}
    Babajan.SetNewName("Aman", 25)

    tmpl, err := template.ParseFiles("templates/home_page.html")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    tmpl.Execute(w, Babajan)
}

func contacts_page(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Contacts page")
}

func handleRequest() {
    http.HandleFunc("/", home_page)
    http.HandleFunc("/contacts", contacts_page)
    http.ListenAndServe(":8080", nil)
}

func main() {
    handleRequest()
}
