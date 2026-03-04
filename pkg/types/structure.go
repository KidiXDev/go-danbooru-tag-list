package types

type Tag struct {
	Name      string
	Category  int
	PostCount int
	CreatedAt string
	Aliases   string
}

type Alias struct {
	AntecedentName string
	CreatedAt      string
}
