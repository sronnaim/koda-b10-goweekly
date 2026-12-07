package inventory

type Item struct {
	ID    string
	Name  string
	Stock int
}

func NewItem(id string, name string, stock int) Item {
	return Item{
		ID:    id,
		Name:  name,
		Stock: stock,
	}
}
