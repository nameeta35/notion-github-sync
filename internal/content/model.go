package content

// Document is a source-neutral representation shared by all content profiles.
type Document struct {
	ID       string
	Title    string
	Blocks   []Block
	Metadata map[string]string
}

type Block struct {
	Kind     string
	Text     string
	Language string
	Children []Block
}
