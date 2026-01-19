package xml

import "encoding/xml"

// XMLParser represents existing XML processing logic
type XMLParser struct {
	XMLData string
}

// Internal structs for XML parsing
type Bookstore struct {
	Books []Book `xml:"book"`
}

type Book struct {
	Title  string `xml:"title"`
	Author string `xml:"author"`
}

// GetBookInfo extracts required data from XML
func (x *XMLParser) GetBookInfo() (string, error) {
	var store Bookstore

	err := xml.Unmarshal([]byte(x.XMLData), &store)
	if err != nil {
		return "", err
	}

	if len(store.Books) == 0 {
		return "", nil
	}

	book := store.Books[0]
	return book.Title + " , " + book.Author, nil
}
