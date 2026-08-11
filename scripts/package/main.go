package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

func main() {
	binary := flag.String("binary", "", "compiled binary path")
	version := flag.String("version", "", "release version without a v prefix")
	output := flag.String("output", "dist", "output directory")
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	if *binary == "" || *version == "" {
		fmt.Fprintln(os.Stderr, "--binary and --version are required")
		os.Exit(64)
	}
	if err := os.MkdirAll(*output, 0o755); err != nil {
		panic(err)
	}
	base := fmt.Sprintf("contact-preflight_v%s_%s_%s", *version, runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		path := filepath.Join(*output, base+".zip")
		if err := makeZIP(path, *binary, *root); err != nil {
			panic(err)
		}
		fmt.Println(path)
		return
	}
	path := filepath.Join(*output, base+".tar.gz")
	if err := makeTarGZ(path, *binary, *root); err != nil {
		panic(err)
	}
	fmt.Println(path)
}

type asset struct {
	source string
	name   string
	mode   int64
}

func assets(binary, root string) []asset {
	name := "contact-preflight"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return []asset{
		{binary, name, 0o755},
		{filepath.Join(root, "README.md"), "README.md", 0o644},
		{filepath.Join(root, "LICENSE"), "LICENSE", 0o644},
		{filepath.Join(root, "THIRD_PARTY_NOTICES.md"), "THIRD_PARTY_NOTICES.md", 0o644},
	}
}

func makeZIP(path, binary, root string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	for _, item := range assets(binary, root) {
		data, err := os.ReadFile(item.source)
		if err != nil {
			return err
		}
		header := &zip.FileHeader{Name: item.name, Method: zip.Deflate}
		header.SetMode(os.FileMode(item.mode))
		w, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return f.Close()
}

func makeTarGZ(path, binary, root string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)
	for _, item := range assets(binary, root) {
		in, err := os.Open(item.source)
		if err != nil {
			return err
		}
		info, err := in.Stat()
		if err != nil {
			_ = in.Close()
			return err
		}
		header := &tar.Header{Name: item.name, Mode: item.mode, Size: info.Size()}
		if err := tw.WriteHeader(header); err != nil {
			_ = in.Close()
			return err
		}
		if _, err := io.Copy(tw, in); err != nil {
			_ = in.Close()
			return err
		}
		if err := in.Close(); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gw.Close(); err != nil {
		return err
	}
	return f.Close()
}
