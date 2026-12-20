package content

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
)

// The icons the web app can draw, shared with web/src/components/diagram.
const iconsFile = "../web/src/components/diagram/icons.json"

var (
	diagramFence = regexp.MustCompile("(?s)```diagram\n(.*?)```")
	mediaRef     = regexp.MustCompile(`\]\(media:([^)\s"]+)`)
	nodeStates   = []string{"ok", "bad", "pending", "new", "dim"}
)

// diagram mirrors web/src/components/diagram/spec.ts. Unknown fields are
// rejected, so a typo fails here instead of being silently ignored.
type diagram struct {
	Title    string `json:"title"`
	Caption  string `json:"caption"`
	Interval int    `json:"interval"`
	Nodes    []struct {
		ID    string    `json:"id"`
		Icon  string    `json:"icon"`
		Image string    `json:"image"`
		Label string    `json:"label"`
		Note  string    `json:"note"`
		At    []float64 `json:"at"`
		State string    `json:"state"`
	} `json:"nodes"`
	Edges []struct {
		ID     string `json:"id"`
		From   string `json:"from"`
		To     string `json:"to"`
		Label  string `json:"label"`
		Flow   bool   `json:"flow"`
		Dashed bool   `json:"dashed"`
		Both   bool   `json:"both"`
	} `json:"edges"`
	Groups []struct {
		ID    string   `json:"id"`
		Label string   `json:"label"`
		Icon  string   `json:"icon"`
		Image string   `json:"image"`
		Nodes []string `json:"nodes"`
	} `json:"groups"`
	Steps []struct {
		Caption string            `json:"caption"`
		Hide    []string          `json:"hide"`
		States  map[string]string `json:"states"`
		Flows   []string          `json:"flows"`
	} `json:"steps"`
}

type concept struct {
	Kind     string `json:"kind"`
	Metadata struct {
		Name string `json:"name"`
	} `json:"metadata"`
	Spec struct {
		Body map[string]string `json:"body"`
	} `json:"spec"`
}

func icons(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(iconsFile)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string][]string
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for k := range m {
		out[k] = true
	}
	return out
}

func concepts(t *testing.T) []concept {
	t.Helper()
	var out []concept
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".yaml" || d.Name() == "kustomization.yaml" {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var c concept
		if err := yaml.Unmarshal(raw, &c); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		if c.Kind == "Concept" {
			out = append(out, c)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("no concepts found")
	}
	return out
}

// mediaImage is a media path a diagram may show as an icon, as in spec.ts.
var mediaImage = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*(/[a-z0-9][a-z0-9._-]*)*\.(svg|png|webp)$`)

// checkGlyph checks a node's or group's icon: a built-in icon or a media
// image, never both. Nodes need one; groups may have none.
func checkGlyph(icon, image string, icons map[string]bool, required bool) string {
	switch {
	case icon != "" && image != "":
		return "use icon or image, not both"
	case image != "" && (!mediaImage.MatchString(image) || strings.Contains(image, "..")):
		return fmt.Sprintf("bad image %q", image)
	case image != "":
		return ""
	case icon == "" && !required:
		return ""
	case !icons[icon]:
		return fmt.Sprintf("unknown icon %q", icon)
	}
	return ""
}

func checkDiagram(src string, icons map[string]bool) []string {
	var d diagram
	if err := yaml.UnmarshalStrict([]byte(src), &d); err != nil {
		return []string{err.Error()}
	}
	var errs []string
	nodes := map[string]bool{}
	for i, n := range d.Nodes {
		if n.ID == "" || nodes[n.ID] {
			errs = append(errs, fmt.Sprintf("nodes[%d]: missing or duplicate id %q", i, n.ID))
		}
		nodes[n.ID] = true
		if err := checkGlyph(n.Icon, n.Image, icons, true); err != "" {
			errs = append(errs, fmt.Sprintf("nodes[%d]: %s", i, err))
		}
		if n.Label == "" || len(n.At) != 2 {
			errs = append(errs, fmt.Sprintf("nodes[%d]: label and at: [column, row] are required", i))
		}
		if n.State != "" && !slices.Contains(nodeStates, n.State) {
			errs = append(errs, fmt.Sprintf("nodes[%d]: unknown state %q", i, n.State))
		}
	}
	if len(d.Nodes) == 0 {
		errs = append(errs, "at least one node is required")
	}
	known := maps.Clone(nodes)
	edges := map[string]bool{}
	for i, e := range d.Edges {
		if !nodes[e.From] || !nodes[e.To] {
			errs = append(errs, fmt.Sprintf("edges[%d]: unknown node in %s -> %s", i, e.From, e.To))
		}
		id := e.ID
		if id == "" {
			id = e.From + "->" + e.To
		}
		edges[id], known[id] = true, true
	}
	for i, g := range d.Groups {
		if g.Label == "" || len(g.Nodes) == 0 {
			errs = append(errs, fmt.Sprintf("groups[%d]: label and nodes are required", i))
		}
		if err := checkGlyph(g.Icon, g.Image, icons, false); err != "" {
			errs = append(errs, fmt.Sprintf("groups[%d]: %s", i, err))
		}
		for _, n := range g.Nodes {
			if !nodes[n] {
				errs = append(errs, fmt.Sprintf("groups[%d]: unknown node %q", i, n))
			}
		}
		if g.ID != "" {
			known[g.ID] = true
		}
	}
	for i, s := range d.Steps {
		if s.Caption == "" {
			errs = append(errs, fmt.Sprintf("steps[%d]: caption is required", i))
		}
		for _, h := range s.Hide {
			if !known[h] {
				errs = append(errs, fmt.Sprintf("steps[%d]: unknown id %q in hide", i, h))
			}
		}
		for id, st := range s.States {
			if !nodes[id] || !slices.Contains(nodeStates, st) {
				errs = append(errs, fmt.Sprintf("steps[%d]: bad state %s: %s", i, id, st))
			}
		}
		for _, f := range s.Flows {
			if !edges[f] {
				errs = append(errs, fmt.Sprintf("steps[%d]: unknown edge %q in flows", i, f))
			}
		}
	}
	return errs
}

func TestDiagramsAreValid(t *testing.T) {
	ic := icons(t)
	for _, c := range concepts(t) {
		for locale, body := range c.Spec.Body {
			for i, m := range diagramFence.FindAllStringSubmatch(body, -1) {
				for _, e := range checkDiagram(m[1], ic) {
					t.Errorf("%s (%s) diagram %d: %s", c.Metadata.Name, locale, i+1, e)
				}
			}
		}
	}
}

func TestMediaIsReferencedAndSmall(t *testing.T) {
	media := Media()
	used := map[string]bool{}
	for _, c := range concepts(t) {
		for locale, body := range c.Spec.Body {
			for _, m := range mediaRef.FindAllStringSubmatch(body, -1) {
				name := m[1]
				used[name] = true
				if _, ok := MediaTypes[strings.ToLower(path.Ext(name))]; !ok {
					t.Errorf("%s (%s): media:%s is not a supported type", c.Metadata.Name, locale, name)
					continue
				}
				if _, err := fs.Stat(media, name); err != nil {
					t.Errorf("%s (%s): media:%s does not exist in content/media", c.Metadata.Name, locale, name)
				}
			}
		}
	}

	err := fs.WalkDir(media, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ext := strings.ToLower(path.Ext(p))
		if ext == ".cast" {
			if _, err := fs.Stat(media, strings.TrimSuffix(p, ext)+".gif"); err != nil {
				t.Errorf("%s: run hack/termgif.py to render its GIF", p)
			}
			return nil
		}
		if _, ok := MediaTypes[ext]; !ok {
			t.Errorf("%s: unsupported file in content/media", p)
			return nil
		}
		if !used[p] {
			t.Errorf("%s: not used by any concept", p)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > MaxMediaBytes {
			t.Errorf("%s: %d KiB, the limit is %d KiB", p, info.Size()>>10, MaxMediaBytes>>10)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCheckDiagramCatchesMistakes(t *testing.T) {
	ic := map[string]bool{"pod": true, "service": true}
	src := `
nodes:
  - {id: a, icon: pod, label: A, at: [0, 0]}
  - {id: a, icon: rocket, label: B, at: [1, 0], colour: red}
`
	if errs := checkDiagram(src, ic); len(errs) == 0 || !strings.Contains(errs[0], "colour") {
		t.Fatalf("unknown field not reported: %v", errs)
	}
	src = `
nodes:
  - {id: a, icon: pod, label: A, at: [0, 0]}
  - {id: a, icon: rocket, label: B, at: [1, 0]}
edges:
  - {from: a, to: missing}
steps:
  - {caption: one, hide: [nope], states: {a: broken}}
`
	got := strings.Join(checkDiagram(src, ic), "\n")
	for _, want := range []string{"duplicate id", "unknown icon", "unknown node", "unknown id \"nope\"", "bad state"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
