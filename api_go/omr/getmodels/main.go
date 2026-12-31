// Command getmodels downloads the neural networks for the sheet music recognition:
//
//	go run ./omr/getmodels <directory>
//
// They come from homr (https://github.com/liebharc/homr), license CC BY-SA 4.0.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	source = "https://github.com/liebharc/homr/releases/download/onnx_checkpoints/"
	reader = "pytorch_model_617-b37c78a93962ecd3b4d64c17c1e4e9452e695497"
)

var models = []struct{ name, original, checksum string }{
	{"segment", "segnet_308-3296ccd40960f90ca6ab9c035cca945675d30a0f", "6ed36640db4ef5d223098b6d5efe4eda97c66b24a2c72faab8a018c749003a8d"},
	{"encoder", "encoder_" + reader, "5d3e126bf82659119f043d02e175049fb6caee258d10722655baa2e5dbbc0101"},
	{"decoder", "decoder_" + reader, "a9ec701ded132e720807b1d0910bc6ee0677cba1c2807a4d4c82cdf5ba48c691"},
	{"numbers", "numbers_v1", "9631b7de3c1300f1388d1580d1ed455a9bf19bf4c65be68c16da93ee5b4f8f48"},
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: getmodels <directory>")
	}
	if err := os.MkdirAll(os.Args[1], 0o755); err != nil {
		log.Fatal(err)
	}
	for _, m := range models {
		path := filepath.Join(os.Args[1], m.name+".onnx")
		if file, err := os.ReadFile(path); err == nil && checksum(file) == m.checksum {
			continue // there already
		}
		log.Print("downloading ", m.name)
		file, err := download(m.original)
		if err == nil && checksum(file) != m.checksum {
			err = errors.New("wrong checksum")
		}
		if err == nil {
			err = os.WriteFile(path, file, 0o644)
		}
		if err != nil {
			log.Fatalf("%s: %v", m.name, err)
		}
	}
}

func checksum(file []byte) string {
	sum := sha256.Sum256(file)
	return hex.EncodeToString(sum[:])
}

// download returns the network from its zip file.
func download(name string) ([]byte, error) {
	response, err := http.Get(source + name + ".zip")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %s", response.Status)
	}
	packed, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	archive, err := zip.NewReader(bytes.NewReader(packed), int64(len(packed)))
	if err != nil {
		return nil, err
	}
	for _, entry := range archive.File {
		if strings.HasSuffix(entry.Name, name+".onnx") {
			file, err := entry.Open()
			if err != nil {
				return nil, err
			}
			defer file.Close()
			return io.ReadAll(file)
		}
	}
	return nil, errors.New("not in the archive")
}
