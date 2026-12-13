package project

import "testing"

func TestDecodeGIFProject(t *testing.T) {
	base := `{"version":1,"format":"4:5"`
	input := base + `,"gif":{"media":{"name":"pip.gif","size":50},"scale":25,"x":0,"y":0,"keyframes":[{"time":0,"scale":30,"x":-20,"y":0},{"time":1,"scale":40,"x":30,"y":5}]}}`
	p, err := Decode([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	o, err := p.ExportOptions()
	if err != nil || p.GIF.Media.Name != "pip.gif" || o.GIF.Scale != 25 || len(o.GIF.Keyframes) != 2 || o.GIF.Keyframes[1].Y != 5 {
		t.Fatalf("GIF settings not preserved: %+v %v", o, err)
	}
	p, err = Decode([]byte(base + `}`))
	if err != nil || p.GIF != nil {
		t.Fatalf("old project not preserved: %+v %v", p, err)
	}
}
