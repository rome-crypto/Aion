package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"time"

	"github.com/rome-crypto/Aion/services/ingestion/internal/application"
	"github.com/rome-crypto/Aion/services/ingestion/internal/chatgpt"
	"github.com/rome-crypto/Aion/services/ingestion/internal/httpapi"
	"github.com/rome-crypto/Aion/services/ingestion/internal/postgres"
	"github.com/rome-crypto/Aion/services/ingestion/internal/rabbitjobs"
)

func main() {
	token, pass, workspace := os.Getenv("AION_TOKEN"), os.Getenv("ARCHIVE_PASSWORD"), os.Getenv("WORKSPACE")
	hex := regexp.MustCompile(`^[0-9a-f]{64}$`)
	if !hex.MatchString(pass) || !hex.MatchString(token) || !httpapi.UUID.MatchString(workspace) {
		log.Fatal("invalid local configuration")
	}
	eraseToken := os.Getenv("AION_ERASE_TOKEN")
	if eraseToken != "" && (!hex.MatchString(eraseToken) || eraseToken == token || eraseToken == pass) {
		log.Fatal("invalid erasure credential")
	}
	ledgerDir := os.Getenv("AION_LEDGER_DIR")
	if eraseToken != "" && ledgerDir == "" {
		log.Fatal("erasure requires AION_LEDGER_DIR")
	}
	port := os.Getenv("AION_DB_PORT")
	if port == "" {
		port = "55432"
	}
	portNumber := regexp.MustCompile(`^[0-9]{1,5}$`)
	if !portNumber.MatchString(port) {
		log.Fatal("invalid database port")
	}
	db, err := sql.Open("postgres", "host=127.0.0.1 port="+port+" user=aion_ingestion dbname=aion sslmode=disable connect_timeout=3 password="+pass)
	if err != nil {
		log.Fatal("database configuration")
	}
	defer db.Close()
	db.SetMaxOpenConns(8)
	store := postgres.Store{DB: db, Workspace: workspace, LedgerDir: ledgerDir}
	if _, err = store.Read(context.Background(), "ready", "", 0); err != nil {
		log.Fatal("archive not ready; check migration and credentials")
	}
	var queue httpapi.Enqueuer
	var worker rabbitjobs.Worker
	if password := os.Getenv("AION_RABBIT_PASSWORD"); password != "" {
		rabbitPort := os.Getenv("AION_RABBIT_PORT")
		if rabbitPort == "" {
			rabbitPort = "55672"
		}
		if !hex.MatchString(password) || password == pass || password == token || password == eraseToken || !portNumber.MatchString(rabbitPort) {
			log.Fatal("invalid background import configuration")
		}
		address := url.URL{Scheme: "amqp", User: url.UserPassword("aion_jobs", password), Host: "127.0.0.1:" + rabbitPort, Path: "/"}
		worker = rabbitjobs.Worker{URL: address.String(), Workspace: workspace, Tasks: store, Decode: chatgpt.Decode}
		queue = store
	}
	handler := httpapi.Handler(token, eraseToken, application.Importer{Store: store, Decode: chatgpt.Decode}, store, queue)
	server := http.Server{Addr: "127.0.0.1:18084", Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 2 * time.Minute, WriteTimeout: 3 * time.Minute, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		log.Fatal("local port unavailable")
	}
	if store.Recover(context.Background()) != nil {
		log.Fatal("job recovery failed")
	}
	if queue != nil {
		go worker.Run(context.Background())
	}
	log.Fatal(server.Serve(listener))
}
