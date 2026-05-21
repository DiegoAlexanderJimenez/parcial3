package handlers

import (
	"html/template"
	"net/http"
	"sync"
	"time"
)

type Instance struct {
	VMName    string
	DBName    string
	DBUser    string
	Engine    string
	IP        string
	Port      int
	Password  string
	SSHPort   int
	CreatedAt time.Time
	ConnectionString string
}

var (
	store   = make(map[string]Instance)
	storeMu sync.Mutex
)

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func Dashboard(w http.ResponseWriter, r *http.Request) {
	storeMu.Lock()
	instances := make([]Instance, 0, len(store))
	for _, inst := range store {
		instances = append(instances, inst)
	}
	storeMu.Unlock()

	data := struct {
		Instances []Instance
	}{
		Instances: instances,
	}

	tmpl.Execute(w, data)
}