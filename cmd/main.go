package main

import (
	"context"

	"github.com/charmbracelet/fang"

	"github.com/bim-z/countryard/cmd/root"
)

func main() {
	_ = fang.Execute(context.Background(), root.Command())
}
