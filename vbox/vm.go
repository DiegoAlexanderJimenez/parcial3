package vbox

import (
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
)

const (
	MariaDBDisk    = `C:\Users\DIEGO\VirtualBox VMs\MariaDB.vdi`
	PostgreSQLDisk = `C:\Users\DIEGO\VirtualBox VMs\PostgreSQL.vdi`
	SSHKey         = `C:\Users\DIEGO\.ssh\cloud_key`
	SSHUser        = "diego"
	SSHPass        = "123"
)

func CreateVM(name, engine string, sshPort int) error {
	var disk string
	if engine == "mariadb" {
		disk = filepath.FromSlash(MariaDBDisk)
	} else {
		disk = filepath.FromSlash(PostgreSQLDisk)
	}

	cmds := [][]string{
		{"VBoxManage", "createvm", "--name", name, "--ostype", "Debian_64", "--register"},
		{"VBoxManage", "storagectl", name, "--name", "SATA", "--add", "sata", "--controller", "IntelAhci"},
		{"VBoxManage", "storageattach", name,
			"--storagectl", "SATA", "--port", "0", "--device", "0",
			"--type", "hdd", "--medium", disk, "--mtype", "multiattach"},
		{"VBoxManage", "modifyvm", name,
			"--memory", "512", "--cpus", "1",
			"--nic1", "nat",
			"--nic2", "hostonly", "--hostonlyadapter2", "VirtualBox Host-Only Ethernet Adapter #2"},
		{"VBoxManage", "modifyvm", name,
			"--natpf1", fmt.Sprintf("ssh,tcp,,%d,,22", sshPort)},
		{"VBoxManage", "startvm", name, "--type", "headless"},
	}

	for _, args := range cmds {
		log.Printf("[CreateVM] Ejecutando: %v", args)
		out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("error en %v: %s", args, out)
		}
		log.Printf("[CreateVM] OK: %s", out)
	}
	return nil
}

func DeleteVM(name string) error {
	cmds := [][]string{
		{"VBoxManage", "controlvm", name, "poweroff"},
		{"VBoxManage", "unregistervm", name, "--delete"},
	}
	for _, args := range cmds {
		log.Printf("[DeleteVM] Ejecutando: %v", args)
		out, _ := exec.Command(args[0], args[1:]...).CombinedOutput()
		log.Printf("[DeleteVM] Resultado: %s", out)
	}
	return nil
}