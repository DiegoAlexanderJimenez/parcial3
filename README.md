# 🚀 Administrador de Bases de Datos

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go">
  <img src="https://img.shields.io/badge/PostgreSQL-15-336791?style=for-the-badge&logo=postgresql">
  <img src="https://img.shields.io/badge/MariaDB-10.11-C0765A?style=for-the-badge&logo=mariadb">
  <img src="https://img.shields.io/badge/VirtualBox-VMs-183A61?style=for-the-badge&logo=virtualbox">
</p>

---

## ✨ Descripción

**Administrador de Bases de Datos** es una plataforma tipo **DBaaS (Database as a Service)** desarrollada en **Go**, que permite crear y administrar instancias de bases de datos automáticamente utilizando máquinas virtuales en VirtualBox.

La aplicación despliega automáticamente:

- 🐬 MariaDB
- 🐘 PostgreSQL

Cada instancia:
- crea una máquina virtual
- configura red e IP
- habilita acceso remoto
- crea usuarios y bases de datos
- importa archivos `.sql`
- genera credenciales automáticamente
- y muestra logs en tiempo real desde una interfaz web moderna.

---

# 🖼 Vista General

## Funciones principales

✅ Creación automática de VMs  
✅ Soporte para PostgreSQL y MariaDB  
✅ Importación de archivos SQL  
✅ Terminal en tiempo real  
✅ Tema claro/oscuro  
✅ Eliminación automática de instancias  
✅ Acceso remoto desde cliente SQL  
✅ Interfaz moderna responsive  

---

# 🛠 Tecnologías Utilizadas

## Backend
- Go (Golang)
- net/http
- SSE (Server-Sent Events)

## Virtualización
- VirtualBox
- SSH

## Bases de Datos
- PostgreSQL
- MariaDB

## Frontend
- HTML5
- CSS3
- JavaScript

---

# 📁 Estructura del Proyecto

```txt
Administrador-Bases-Datos/
│
├── main.go
│
├── handlers/
│   ├── provision.go
│   ├── logs.go
│   └── ...
│
├── vbox/
│   ├── ssh.go
│   ├── virtualbox.go
│   └── ...
│
├── templates/
│   └── index.html
│
└── static/
