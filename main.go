package main

import (
	"errors"
	"fmt"
	"jakegodsall/html-link-parser/model"
	"os"

	"golang.org/x/net/html"
)

func main() {
	r, err := os.Open("examples/example2.html")
	if err != nil {
		panic(err)
	}
	doc, err := html.Parse(r)
	if err != nil {
		panic(err)
	}

	for n := range doc.Descendants() {
		link, err := nodeToLink(*n)
		if err != nil {
			continue
		}
		fmt.Println(link)
	}
}

func nodeToLink(n html.Node) (*model.Link, error) {
	if n.Type != html.ElementNode {
		return nil, errors.New("node is not an Element node")
	}

	if n.Data != "a" {
		return nil, errors.New("node is not an anchor node")
	}

	fmt.Println("got this far")

	attrs := n.Attr

	href := ""
	for _, attr := range attrs {
		if attr.Key == "href" {
			href = attr.Val
		}
	}

	text := ""
	for desc := range n.Descendants() {
		if desc.Type == html.TextNode {
			text = desc.Data
		}
	}

	return model.NewLink(href, text), nil
}
