package main

import (
	"fmt"

	inventory "github.com/sronnaim/koda-b10-weekly8/inventory/internal"
)

func main() {
	invMgr := inventory.NewInvManager()

	item1 := inventory.NewItem("idm-gr-aceh-90g", "Indomie Mi Goreng Aceh 90g", 100)
	item2 := inventory.NewItem("idm-tr-kr-89g", "Indomie Tori Kara Ramen 89g", 100)
	item3 := inventory.NewItem("idm-kr-grs-90g", "Indomie Mi Keriting Goreng Spesial 90g", 100)

	newItems := [4]inventory.Item{item1, item2, item3, item3}

	for _, ni := range newItems {
		if err := invMgr.AddItem(ni); err != nil {
			fmt.Printf("Error adding item %s: %s\n", ni.ID, err.Error())
		}
	}

	itemIDs := [4]string{"idm-gr-aceh-90g", "idm-tr-kr-89g", "idm-kr-grs-90g", "ff-fc-1l"}

	for _, id := range itemIDs {
		item, err := invMgr.GeItem(id)

		if err != nil {
			fmt.Printf("Error getting item %s: %s\n", id, err.Error())
			return
		}

		fmt.Printf("Name: %s\t\tStock: %d\n", item.Name, item.Stock)
	}
}
