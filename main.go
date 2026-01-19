package main

import (
	"fmt"
	"xml-json-adapter/adapters"
	"xml-json-adapter/converter"
	"xml-json-adapter/xml"
)

func main() {

	xmlData := `
	<bookstore>
		<book category="fantasy">
			<title>A Song of Ice and Fire</title>
			<author>George R. R. Martin</author>
			<year>1996</year>
			<price>29.99</price>
		</book>
	</bookstore>`

	xmlParser := &xml.XMLParser{XMLData: xmlData}

	var converter converter.Converter
	converter = &adapters.XMLToJSONAdapter{
		XMLParser: xmlParser,
	}

	fmt.Println(converter.Convert())
}
