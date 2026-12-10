package model

type Link struct {
	Href string `json:"href"`
	Text string `json:"text"`
}

func NewLink(href, text string) *Link {
	return &Link{
		Href: href,
		Text: text,
	}
}
