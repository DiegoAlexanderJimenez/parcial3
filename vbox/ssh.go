package vbox

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func sshClient(host string, port int) (*ssh.Client, error) {
	key, err := os.ReadFile(SSHKey)
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer la llave SSH: %w", err)
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("llave SSH inválida: %w", err)
	}
	config := &ssh.ClientConfig{
		User:            SSHUser,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}
	return ssh.Dial("tcp", fmt.Sprintf("%s:%d", host, port), config)
}

func RunSSHPort(host string, port int, cmd string) error {
	client, err := sshClient(host, port)
	if err != nil {
		return fmt.Errorf("conexión SSH a %s:%d fallida: %w", host, port, err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	wrappedCmd := fmt.Sprintf("echo '%s' | sudo -S bash -c %q", SSHPass, cmd)
	out, err := session.CombinedOutput(wrappedCmd)
	if err != nil {
		return fmt.Errorf("comando fallido en %s:%d: %s — %w", host, port, out, err)
	}
	log.Printf("[SSH %s:%d] %s", host, port, out)
	return nil
}

func RunSSHOutputPort(host string, port int, cmd string) (string, error) {
	client, err := sshClient(host, port)
	if err != nil {
		return "", fmt.Errorf("conexión SSH a %s:%d fallida: %w", host, port, err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	wrappedCmd := fmt.Sprintf("echo '%s' | sudo -S bash -c %q", SSHPass, cmd)
	out, err := session.CombinedOutput(wrappedCmd)
	return string(out), err
}

func CopyFilePort(host string, port int, localPath, remotePath string) error {
	client, err := sshClient(host, port)
	if err != nil {
		return fmt.Errorf("SFTP: conexión a %s:%d fallida: %w", host, port, err)
	}
	defer client.Close()

	sftpClient, err := sftp.NewClient(client)
	if err != nil {
		return fmt.Errorf("SFTP: no se pudo crear cliente: %w", err)
	}
	defer sftpClient.Close()

	srcFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("SFTP: no se pudo abrir archivo local: %w", err)
	}
	defer srcFile.Close()

	dstFile, err := sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("SFTP: no se pudo crear archivo remoto: %w", err)
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

func WaitForSSHPort(host string, port int, maxAttempts int) error {
	for i := 0; i < maxAttempts; i++ {
		log.Printf("[WaitSSH] Intento %d/%d en %s:%d...", i+1, maxAttempts, host, port)
		client, err := sshClient(host, port)
		if err == nil {
			client.Close()
			log.Printf("[WaitSSH] SSH disponible en %s:%d", host, port)
			return nil
		}
		time.Sleep(5 * time.Second)
	}
	return fmt.Errorf("SSH no disponible en %s:%d tras %d intentos", host, port, maxAttempts)
}