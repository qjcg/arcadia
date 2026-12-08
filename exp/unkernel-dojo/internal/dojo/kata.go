package dojo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Check is a command run in the guest, and text its output must contain.
type Check struct {
	Run    string `json:"run"`
	Expect string `json:"expect"`
}

// Kata is one kata.json, plus its name and folder.
type Kata struct {
	Name          string   `json:"-"`
	Dir           string   `json:"-"`
	Title         string   `json:"title"`
	Tools         []string `json:"tools"`
	Terminal      string   `json:"terminal"`
	Network       bool     `json:"network"`
	GuestPackages []string `json:"guestPackages"`
	GuestPrune    []string `json:"guestPrune"`
	Checks        []Check  `json:"checks"`
	MemoryMiB     int      `json:"memoryMiB"`
	Try           []string `json:"try"`

	// Fields is the whole kata.json, in file order, behind the name and
	// the defaults, for the page's katas.json.
	Fields *Object `json:"-"`
}

// Image is the guest image a kata boots: the stock Alpine image, or one with
// the kata's extra Alpine packages baked in.
func (k *Kata) Image() string {
	if len(k.GuestPackages) > 0 {
		return "alpine-" + k.Name + ".erofs"
	}
	return "alpine.erofs"
}

// ListKatas returns the names of the folders in katas/ with a kata.json,
// sorted.
func (p Paths) ListKatas() ([]string, error) {
	entries, err := os.ReadDir(p.Katas)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(p.Katas, e.Name(), "kata.json")); err == nil {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}

// LoadKata reads katas/<name>/kata.json.
func (p Paths) LoadKata(name string) (*Kata, error) {
	dir := filepath.Join(p.Katas, name)
	data, err := os.ReadFile(filepath.Join(dir, "kata.json"))
	if name == "" || strings.ContainsAny(name, `/\`) || err != nil {
		names, _ := p.ListKatas()
		return nil, fmt.Errorf("unknown kata %q; choose one of: %s", name, strings.Join(names, ", "))
	}
	kata := &Kata{Name: name, Dir: dir}
	if err := json.Unmarshal(data, kata); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	file, err := ParseObject(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	fields := &Object{}
	fields.Set("name", name)
	fields.Set("guestPackages", []string{})
	fields.Set("checks", []Check{})
	fields.Set("network", false)
	for _, key := range file.Keys() {
		fields.SetRaw(key, file.Raw(key))
	}
	kata.Fields = fields
	for _, tool := range kata.Tools {
		if _, ok := Tools[tool]; !ok {
			return nil, fmt.Errorf("%s: unknown tool %s", name, tool)
		}
	}
	return kata, nil
}

// LoadKatas loads the named katas, or all of them when names is empty.
// Names may be short forms (see ResolveKata).
func (p Paths) LoadKatas(names []string) ([]*Kata, error) {
	if len(names) == 0 {
		var err error
		if names, err = p.ListKatas(); err != nil {
			return nil, err
		}
	}
	katas := make([]*Kata, 0, len(names))
	for _, name := range names {
		kata, err := p.LoadKata(p.ResolveKata(name))
		if err != nil {
			return nil, err
		}
		katas = append(katas, kata)
	}
	return katas, nil
}

// ResolveKata resolves a kata name given as "03-emacs", "03", or "emacs". An
// unknown name comes back unchanged.
func (p Paths) ResolveKata(arg string) string {
	names, _ := p.ListKatas()
	for _, n := range names {
		if n == arg {
			return n
		}
	}
	for _, n := range names {
		num, rest, _ := strings.Cut(n, "-")
		if num == arg || rest == arg {
			return n
		}
	}
	return arg
}

// Object is a JSON object that keeps its key order, like a JavaScript
// object does.
type Object struct {
	keys []string
	vals map[string]json.RawMessage
}

// ParseObject parses a JSON object, keeping its key order.
func ParseObject(data []byte) (*Object, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, fmt.Errorf("not a JSON object")
	}
	obj := &Object{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		obj.SetRaw(tok.(string), raw)
	}
	return obj, nil
}

// Keys returns the keys in order.
func (o *Object) Keys() []string { return slices.Clone(o.keys) }

// Raw returns the JSON for key, or nil.
func (o *Object) Raw(key string) json.RawMessage { return o.vals[key] }

// SetRaw sets key to raw JSON. A new key goes last; an existing one keeps its
// place.
func (o *Object) SetRaw(key string, raw json.RawMessage) {
	if o.vals == nil {
		o.vals = map[string]json.RawMessage{}
	}
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.vals[key] = raw
}

// Set sets key to v, marshalled.
func (o *Object) Set(key string, v any) {
	raw, err := Marshal(v)
	if err != nil {
		panic(err)
	}
	o.SetRaw(key, raw)
}

// Clone returns a copy that can change without touching o.
func (o *Object) Clone() *Object {
	c := &Object{}
	for _, k := range o.keys {
		c.SetRaw(k, o.vals[k])
	}
	return c
}

// MarshalJSON writes the object with its keys in order.
func (o *Object) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := Marshal(k)
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(o.vals[k])
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// Marshal is compact json.Marshal without HTML escaping, the way
// JavaScript's JSON.stringify writes.
func Marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	out := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	var compact bytes.Buffer
	if err := json.Compact(&compact, out); err != nil {
		return nil, err
	}
	return compact.Bytes(), nil
}

// Manifest is the page's katas.json: the default kata, and every kata's
// fields plus the image it boots.
func Manifest(fallback string, katas []*Kata, edit func(*Kata, *Object)) ([]byte, error) {
	entries := make([]*Object, 0, len(katas))
	for _, kata := range katas {
		entry := kata.Fields.Clone()
		entry.Set("image", kata.Image())
		if edit != nil {
			edit(kata, entry)
		}
		entries = append(entries, entry)
	}
	return Marshal(struct {
		Default string    `json:"default"`
		Katas   []*Object `json:"katas"`
	}{fallback, entries})
}
