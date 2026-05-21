package handlers

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"parcial3/vbox"
)

func logAndBroadcast(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Print(msg)
	BroadcastLog(msg)
}

func sshPortForVM(name string) int {
	storeMu.Lock()
	defer storeMu.Unlock()
	used := map[int]bool{}
	for _, inst := range store {
		used[inst.SSHPort] = true
	}
	for port := 3000; port < 4000; port++ {
		if !used[port] {
			return port
		}
	}
	return 3000 + rand.Intn(1000)
}

func nextIP() string {
	storeMu.Lock()
	defer storeMu.Unlock()

	used := map[int]bool{}

	for _, inst := range store {
		var d int
		fmt.Sscanf(inst.IP, "192.168.10.%d", &d)
		used[d] = true
	}

	for i := 20; i < 255; i++ {

		if !used[i] {

			return fmt.Sprintf("192.168.10.%d", i)
		}
	}

	return ""
}

func generatePassword(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}

func dbPort(engine string) int {
	if engine == "mariadb" {
		return 3306
	}
	return 5432
}

func Provision(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	r.ParseMultipartForm(50 << 20)
	dbName := r.FormValue("dbname")
	dbUser := r.FormValue("dbuser")
	engine := r.FormValue("engine")

	if dbName == "" || dbUser == "" || engine == "" {
		http.Error(w, "Todos los campos son obligatorios", http.StatusBadRequest)
		return
	}

	logAndBroadcast("[%s] Solicitud de creación de la base de datos %s con usuario %s en %s",
		time.Now().Format("2006-01-02 15:04:05"), dbName, dbUser, engine)

	// SQL file
	var sqlPath string
	file, _, err := r.FormFile("sqlfile")
	if err == nil {
		defer file.Close()
		sqlPath = filepath.Join(os.TempDir(), dbName+".sql")
		dst, err := os.Create(sqlPath)
		if err == nil {
			dst.ReadFrom(file)
			dst.Close()
			defer os.Remove(sqlPath)
		}
	}

	vmName := fmt.Sprintf("%s-%s", engine, dbName)
	ip := nextIP()
	sshPort := sshPortForVM(vmName)
	password := generatePassword(12)

	logAndBroadcast("[%s] Creando VM %s para la base de datos %s",
		time.Now().Format("2006-01-02 15:04:05"), vmName, dbName)

	if err := vbox.CreateVM(vmName, engine, sshPort); err != nil {
		logAndBroadcast("[Error] Creando VM: %v", err)
		http.Error(w, "Error creando VM: "+err.Error(), http.StatusInternalServerError)
		return
	}

	logAndBroadcast("[%s] VM %s creada OK", time.Now().Format("2006-01-02 15:04:05"), vmName)

	logAndBroadcast("[%s] Esperando SSH en localhost:%d...",
		time.Now().Format("2006-01-02 15:04:05"), sshPort)

	if err := vbox.WaitForSSHPort("localhost", sshPort, 24); err != nil {
		logAndBroadcast("[Error] SSH no disponible: %v", err)
		http.Error(w, "VM no respondió a SSH: "+err.Error(), http.StatusInternalServerError)
		return
	}

	logAndBroadcast("[%s] SSH disponible", time.Now().Format("2006-01-02 15:04:05"))

	// Config IP
	configCmd := fmt.Sprintf(
		`hostnamectl set-hostname %s && echo "127.0.0.1 localhost %s" > /etc/hosts && echo -e '# Loopback\nauto lo\niface lo inet loopback\n\n# Host-Only\nauto enp0s8\niface enp0s8 inet static\n  address %s\n  netmask 255.255.255.0' > /etc/network/interfaces && systemctl restart networking`,
		vmName, vmName, ip,
	)

	if err := vbox.RunSSHPort("localhost", sshPort, configCmd); err != nil {
		http.Error(w, "Error configurando VM: "+err.Error(), http.StatusInternalServerError)
		return
	}

	time.Sleep(5 * time.Second)

	// Start DB
	var startCmd string
	if engine == "mariadb" {
		startCmd = "systemctl start mariadb"
	} else {
		startCmd = "systemctl start postgresql"
	}

	if err := vbox.RunSSHPort("localhost", sshPort, startCmd); err != nil {
		http.Error(w, "Error iniciando servicio: "+err.Error(), http.StatusInternalServerError)
		return
	}

	time.Sleep(3 * time.Second)

	// CREATE USER
	var dbCmd string

	if engine == "mariadb" {
		dbCmd = fmt.Sprintf(
			`mariadb -u root -p123 -e "
			CREATE DATABASE IF NOT EXISTS %s;
			DROP USER IF EXISTS '%s'@'localhost';
			DROP USER IF EXISTS '%s'@'%%';
			CREATE USER '%s'@'%%' IDENTIFIED BY '%s';
			GRANT ALL PRIVILEGES ON %s.* TO '%s'@'%%';
			FLUSH PRIVILEGES;"`,
			dbName,
			dbUser, dbUser,
			dbUser, password,
			dbName, dbUser,
		)
		} else {
			dbCmd = fmt.Sprintf(
				`su - postgres -c "psql -c \"CREATE USER %s WITH PASSWORD '%s';\"" && `+
					`su - postgres -c "psql -c \"CREATE DATABASE %s OWNER %s;\""`,
				dbUser,
				password,
				dbName,
				dbUser,
			)
		}

	if err := vbox.RunSSHPort("localhost", sshPort, dbCmd); err != nil {
		logAndBroadcast("[Error] Creando BD: %v", err)
		http.Error(w, "Error creando BD: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// EXEC SQL
	if sqlPath != "" {
		if err := vbox.CopyFilePort("localhost", sshPort, sqlPath, "/tmp/init.sql"); err == nil {

			var execSQL string

			if engine == "mariadb" {
				execSQL = fmt.Sprintf(
					`sh -c 'mariadb -u %s -p%s -h localhost -P 3306 %s < /tmp/init.sql'`,
					dbUser,
					password,
					dbName,
				)
			} else {
				execSQL = fmt.Sprintf(
					"PGPASSWORD='%s' psql -U %s -h localhost -p 5432 -d %s -f /tmp/init.sql",
					password,
					dbUser,
					dbName,
				)
			}

			vbox.RunSSHPort("localhost", sshPort, execSQL)
		}
	}

	// 🔥 FIX CRÍTICO: CONNECTION STRING DINÁMICO
	var conn string

	if engine == "mariadb" {
		conn = fmt.Sprintf(
			"mariadb -u %s -p -h %s -P %d %s",
			dbUser,
			ip,
			3306,
			dbName,
		)
	} else {
		conn = fmt.Sprintf(
			"psql -U %s -h %s -p %d -d %s",
			dbUser,
			ip,
			5432,
			dbName,
		)
	}

	storeMu.Lock()
	store[vmName] = Instance{
		VMName:   vmName,
		DBName:   dbName,
		DBUser:   dbUser,
		Engine:   engine,
		IP:       ip,
		Port:     dbPort(engine),
		Password: password,
		SSHPort:  sshPort,
		CreatedAt: time.Now(),

		ConnectionString: conn,
	}
	storeMu.Unlock()

	logAndBroadcast("[%s] Servicio desplegado: %s en %s:%d",
		time.Now().Format("2006-01-02 15:04:05"),
		dbName, ip, dbPort(engine))

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func Delete(w http.ResponseWriter, r *http.Request) {
	vmName := r.FormValue("vmname")

	storeMu.Lock()
	delete(store, vmName)
	storeMu.Unlock()

	vbox.DeleteVM(vmName)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}