package main

import (
	"fmt"
	"os"

	"github.com/ggh41th/npd-static-pods/cmd"
	"github.com/ggh41th/npd-static-pods/pkg/types"
)

func main() {
	cmd := cmd.NewStaticPodSyncerCommand()
	if err := cmd.Execute(); err != nil {
		fmt.Printf("Failed to check Mirror Pods")
		os.Exit(int(types.Unkown))
	}
}
