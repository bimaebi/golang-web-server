package mhttp

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
)

type IServer interface {
	InitializeFileServer() error
	InitializedHandlerFunction() error
	ListenAndServe()
}

type ServerConfig struct {
	staticDirectory string
	url             string
	port            string
}

func NewServer(staticDir string, url string, port string) ServerConfig {
	var serverConfig = ServerConfig{
		staticDirectory: staticDir,
		url:             url,
		port:            port,
	}

	return serverConfig
}

func (fs ServerConfig) InitializeFileServer() error {
	fmt.Println("Initializing handler with File Server")

	if err := ValidateFolder(fs.staticDirectory); err != nil {
		return err
	}

	http.Handle("/", http.FileServer(http.Dir(fs.staticDirectory)))
	fmt.Println("Handler has be initialized")
	return nil
}

func (fs ServerConfig) ListenAndServe() {
	serverUrl := fs.url + ":" + fs.port
	fmt.Printf("Listening on %s...\n", serverUrl)
	log.Fatal(http.ListenAndServe(serverUrl, nil))
}

func (fs ServerConfig) InitializedHandlerFunction() error {
	staticDir = fs.staticDirectory
	fmt.Println("Initializing the handler function...")

	if err := ValidateFolder(fs.staticDirectory); err != nil {
		return errors.New("couldn't validate static folder, error: " + err.Error())
	}

	http.HandleFunc("/", serverFile)
	http.HandleFunc("/increment", incrementCounter)
	http.HandleFunc("/hi", hiString)
	fmt.Println("Handler functions have been initialized")
	return nil
}

func ValidateFolder(folderPath string) error {
	fileInfo, err := os.Stat(folderPath)
	if err != nil {
		return err
	}

	if fileInfo != nil && !fileInfo.IsDir() {
		return fmt.Errorf("%s : is not a directory", folderPath)
	}

	return nil
}
