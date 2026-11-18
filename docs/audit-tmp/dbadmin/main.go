package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func loadEnv(path string) map[string]string {
	m := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return m
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		m[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return m
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: dbadmin list|create|drop <dbname>")
		os.Exit(2)
	}
	env := loadEnv("../../../backend/.env")
	if len(env) == 0 {
		env = loadEnv("backend/.env")
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True",
		env["DB_USER"], env["DB_PASSWORD"], env["DB_HOST"], env["DB_PORT"])
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	cmd := os.Args[1]
	switch cmd {
	case "where":
		host := strings.ToLower(env["DB_HOST"])
		local := host == "127.0.0.1" || host == "localhost" || host == "::1"
		fmt.Printf("host_is_local=%v port=%s db=%s\n", local, env["DB_PORT"], env["DB_NAME"])
		var cur string
		if err := db.QueryRow("SELECT @@hostname").Scan(&cur); err == nil {
			fmt.Println("server_hostname_reachable=true")
		}
	case "sql":
		if len(os.Args) < 4 {
			panic("usage: sql <audit-db> <query>")
		}
		name := os.Args[2]
		if !strings.HasPrefix(name, "learntrace_audit_") {
			panic("refusing: audit db names must start with learntrace_audit_")
		}
		if _, err := db.Exec("USE `" + name + "`"); err != nil {
			panic(err)
		}
		res, err := db.Exec(strings.Join(os.Args[3:], " "))
		if err != nil {
			panic(err)
		}
		n, _ := res.RowsAffected()
		fmt.Println("ok rows_affected=", n)
	case "list":
		rows, err := db.Query("SHOW DATABASES")
		if err != nil {
			panic(err)
		}
		defer rows.Close()
		for rows.Next() {
			var n string
			rows.Scan(&n)
			fmt.Println(n)
		}
	case "create":
		if len(os.Args) < 3 {
			panic("dbname required")
		}
		name := os.Args[2]
		if !strings.HasPrefix(name, "learntrace_audit_") {
			panic("refusing: audit db names must start with learntrace_audit_")
		}
		if _, err := db.Exec("CREATE DATABASE IF NOT EXISTS `" + name + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
			panic(err)
		}
		fmt.Println("created", name)
	case "drop":
		if len(os.Args) < 3 {
			panic("dbname required")
		}
		name := os.Args[2]
		if !strings.HasPrefix(name, "learntrace_audit_") {
			panic("refusing: audit db names must start with learntrace_audit_")
		}
		if _, err := db.Exec("DROP DATABASE IF EXISTS `" + name + "`"); err != nil {
			panic(err)
		}
		fmt.Println("dropped", name)
	default:
		panic("unknown command")
	}
}
