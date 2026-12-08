package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/sronnaim/koda-b10-weekly8/internal/fetcher"
	"github.com/sronnaim/koda-b10-weekly8/internal/inventory"
	"github.com/sronnaim/koda-b10-weekly8/internal/menu"
	numprocessor "github.com/sronnaim/koda-b10-weekly8/internal/num-processor"
	"github.com/sronnaim/koda-b10-weekly8/internal/shape"
	"github.com/sronnaim/koda-b10-weekly8/internal/utils"
)

func main() {
	s := bufio.NewScanner(os.Stdin)

	menu := menu.NewMenu([]menu.MenuItem{
		menu.NewMenuItem("1", "Run num processor", numprocessor.HandleNumProcessor),
		menu.NewMenuItem("2", "Run WebFetcher", fetcher.HandleFetch),
		menu.NewMenuItem("3", "Run inventory manager", inventory.HandleInvManager),
		menu.NewMenuItem("4", "Run shape", shape.HandleShape),
	})

	menu.PrintMenu()

	for fmt.Printf("> "); s.Scan(); fmt.Printf("> ") {
		cmd, err := utils.ParseInput(s.Text())

		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		exit, err := menu.Run(cmd)

		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		if exit {
			break
		}
	}
}
