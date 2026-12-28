// Command sdkgen rewrites the endpoint methods of every language SDK from the API's route table.
//
//	go run ./cmd/sdkgen         update the SDKs and print the files that changed
//	go run ./cmd/sdkgen -check  change nothing; fail if an SDK is out of date
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/arbeiter/auth-platform/internal/sdkgen"
)

func main() {
	root := flag.String("root", "../..", "repository root")
	check := flag.Bool("check", false, "report out-of-date SDKs without changing them")
	flag.Parse()

	stale, err := sdkgen.Stale(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sdkgen:", err)
		os.Exit(1)
	}
	for _, file := range stale {
		if !*check {
			if err := os.WriteFile(filepath.Join(*root, file.Path), file.Content, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "sdkgen:", err)
				os.Exit(1)
			}
		}
		fmt.Println(file.Path)
	}
	if *check && len(stale) > 0 {
		fmt.Fprintln(os.Stderr, "sdkgen: the files above do not match the API; run `go run ./cmd/sdkgen` in apps/backend")
		os.Exit(1)
	}
}
