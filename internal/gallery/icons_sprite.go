package gallery

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

func (b iconBatch) sprite() (string, error) {
	var out strings.Builder
	enc := xml.NewEncoder(&out)
	root := xml.StartElement{Name: xml.Name{Local: "svg"}, Attr: []xml.Attr{{Name: xml.Name{Local: "xmlns"}, Value: "http://www.w3.org/2000/svg"}}}
	if err := enc.EncodeToken(root); err != nil {
		return "", err
	}
	var meta strings.Builder
	meta.WriteString(b.attribution())
	for _, set := range b {
		for _, item := range set.items {
			meta.WriteString(item.String() + " → #" + item.symbol + "\n")
		}
	}
	metadata := xml.StartElement{Name: xml.Name{Local: "metadata"}}
	for _, token := range []xml.Token{metadata, xml.CharData(meta.String()), metadata.End()} {
		if err := enc.EncodeToken(token); err != nil {
			return "", err
		}
	}
	for _, set := range b {
		for _, item := range set.items {
			if err := item.encodeSymbol(enc); err != nil {
				return "", err
			}
		}
	}
	if err := enc.EncodeToken(root.End()); err != nil {
		return "", err
	}
	if err := enc.Close(); err != nil {
		return "", err
	}
	return out.String(), nil
}

// safeDrawing has already checked target types, uniqueness and closure. Allocate
// names on first reference so forward and backward references work alike.
func (item bagItem) encodeSymbol(enc *xml.Encoder) error {
	refs := map[string]string{}
	ref := func(id string) string {
		if refs[id] == "" {
			refs[id] = item.symbol + "--ref-" + strconv.Itoa(len(refs)+1)
		}
		return refs[id]
	}
	dec := xml.NewDecoder(strings.NewReader(item.raw))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			t.Name.Space = ""
			if t.Name.Local == "svg" {
				t.Name.Local = "symbol"
				attrs := []xml.Attr{{Name: xml.Name{Local: "id"}, Value: item.symbol}}
				for _, a := range t.Attr {
					if a.Name.Space != "xmlns" && a.Name.Local != "xmlns" {
						attrs = append(attrs, a)
					}
				}
				t.Attr = attrs
			} else {
				for i := range t.Attr {
					a := &t.Attr[i]
					switch a.Name.Local {
					case "id":
						a.Value = ref(a.Value)
					case "href":
						a.Value = "#" + ref(a.Value[1:])
					case "fill", "stroke", "clip-path", "mask":
						if strings.HasPrefix(a.Value, "url(#") {
							a.Value = "url(#" + ref(a.Value[5:len(a.Value)-1]) + ")"
						}
					}
				}
			}
			tok = t
		case xml.EndElement:
			t.Name.Space = ""
			if t.Name.Local == "svg" {
				t.Name.Local = "symbol"
			}
			tok = t
		}
		if err := enc.EncodeToken(tok); err != nil {
			return err
		}
	}
}
