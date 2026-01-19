package adapters

import (
	"encoding/json"
	"xml-json-adapter/converter"
	"xml-json-adapter/xml"
)

// Compile-time check
var _ converter.Converter = (*XMLToJSONAdapter)(nil)

// XMLToJSONAdapter adapts XML data to JSON
type XMLToJSONAdapter struct {
	XMLParser *xml.XMLParser
}

// Convert adapts XML → JSON
func (a *XMLToJSONAdapter) Convert() string {
	bookInfo, err := a.XMLParser.GetBookInfo()
	if err != nil {
		return "{}"
	}

	response := map[string]map[string]string{
		"bookstore": {
			"bookname": bookInfo,
		},
	}

	jsonData, _ := json.MarshalIndent(response, "", "  ")
	return string(jsonData)
}
