package types

type Script struct {
	Name        string
	Path        string
	URL         string
	Category    string
	Description string
	Variants    []Variant
}

type Variant struct {
	Name string
	Path string
	URL  string
}
