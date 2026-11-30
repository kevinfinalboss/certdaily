package httpapi

import (
	"net/http"
	"testing"

	"github.com/doublekt-corporate/certdaily/internal/catalog"
)

func getConcept(t *testing.T, h http.Handler, path string) catalog.Concept {
	t.Helper()
	r := call(t, h, http.MethodGet, path, nil)
	expect(t, r, http.StatusOK)
	var c catalog.Concept
	r.decode(t, &c)
	return c
}

func TestConceptPage(t *testing.T) {
	lab := labTemplate("run-a-container", 30)
	lab.Spec.Concepts = []string{"container"}
	e := newEnv(t, lab)
	h := e.as("ana")

	c := getConcept(t, h, "/api/v1/concepts/container?locale=pt-BR")
	if c.Title != "O container" || c.Body != "## container em pt" || c.ReadingMinutes != 3 || c.Read {
		t.Fatalf("concept: %+v", c.ConceptSummary)
	}
	if c.Track != (catalog.Link{Name: "docker", Title: "Docker"}) || c.Unit != (catalog.Link{Name: "basics", Title: "Fundamentos"}) {
		t.Fatalf("placement: track %+v unit %+v", c.Track, c.Unit)
	}
	// draft is not Ready, so it is left out of related.
	if len(c.Related) != 1 || c.Related[0].Name != "image" {
		t.Fatalf("related: %+v", c.Related)
	}
	if len(c.Lessons) != 1 || c.Lessons[0].Name != "first-commands" || len(c.Labs) != 1 || c.Labs[0].Name != "run-a-container" {
		t.Fatalf("practice: lessons %+v labs %+v", c.Lessons, c.Labs)
	}

	expect(t, call(t, h, http.MethodGet, "/api/v1/concepts/draft", nil), http.StatusNotFound)
	expect(t, call(t, h, http.MethodGet, "/api/v1/concepts/missing", nil), http.StatusNotFound)
}

func TestReadingAConcept(t *testing.T) {
	e := newEnv(t)
	ana, bia := e.as("ana"), e.as("bia")

	expect(t, call(t, ana, http.MethodPost, "/api/v1/concepts/container/read", nil), http.StatusNoContent)
	expect(t, call(t, ana, http.MethodPost, "/api/v1/concepts/container/read", nil), http.StatusNoContent)
	expect(t, call(t, ana, http.MethodPost, "/api/v1/concepts/draft/read", nil), http.StatusNotFound)
	expect(t, call(t, ana, http.MethodPost, "/api/v1/concepts/missing/read", nil), http.StatusNotFound)

	if !getConcept(t, ana, "/api/v1/concepts/container").Read {
		t.Fatal("concept not marked read")
	}
	if getConcept(t, bia, "/api/v1/concepts/container").Read {
		t.Fatal("another user's read leaked")
	}

	// Reading earns no XP.
	r := call(t, ana, http.MethodGet, "/api/v1/me", nil)
	var me meResponse
	r.decode(t, &me)
	if me.XP != 0 {
		t.Fatalf("XP after reading: %d", me.XP)
	}
}

func TestTrackUnitsHoldConceptsLessonsAndLabs(t *testing.T) {
	inUnit := labTemplate("in-unit", 30)
	inUnit.Spec.Track, inUnit.Spec.Unit = "docker", "basics"
	loose := labTemplate("loose", 30)
	loose.Spec.Track = "docker"
	unknownUnit := labTemplate("unknown-unit", 30)
	unknownUnit.Spec.Track, unknownUnit.Spec.Unit = "docker", "nope"
	otherTrack := labTemplate("other-track", 30)
	otherTrack.Spec.Track = "kubernetes"
	e := newEnv(t, inUnit, loose, unknownUnit, otherTrack)
	h := e.as("ana")
	expect(t, call(t, h, http.MethodPost, "/api/v1/concepts/image/read", nil), http.StatusNoContent)

	r := call(t, h, http.MethodGet, "/api/v1/tracks", nil)
	expect(t, r, http.StatusOK)
	var out struct {
		Tracks []catalog.Track `json:"tracks"`
	}
	r.decode(t, &out)
	unit := out.Tracks[0].Units[0]

	// Concepts come in order; the draft is not Ready and is left out.
	if len(unit.Concepts) != 2 || unit.Concepts[0].Name != "image" || !unit.Concepts[0].Read ||
		unit.Concepts[1].Name != "container" || unit.Concepts[1].Read {
		t.Fatalf("concepts: %+v", unit.Concepts)
	}
	if len(unit.Lessons) != 1 || len(unit.Labs) != 1 || unit.Labs[0].Name != "in-unit" {
		t.Fatalf("unit lessons %+v labs %+v", unit.Lessons, unit.Labs)
	}
	loose2 := make([]string, 0, len(out.Tracks[0].Labs))
	for _, l := range out.Tracks[0].Labs {
		loose2 = append(loose2, l.Name)
	}
	if len(loose2) != 2 || loose2[0] != "loose" || loose2[1] != "unknown-unit" {
		t.Fatalf("track-level labs: %v", loose2)
	}
}

func TestLessonAndLabLinkTheirConcepts(t *testing.T) {
	lab := labTemplate("scale", 50)
	lab.Spec.Concepts = []string{"image", "draft"}
	e := newEnv(t, lab)
	h := e.as("ana")

	r := call(t, h, http.MethodPost, "/api/v1/lessons/first-commands/attempts?locale=pt-BR", nil)
	expect(t, r, http.StatusCreated)
	var started struct {
		Lesson catalog.Lesson `json:"lesson"`
	}
	r.decode(t, &started)
	// missing-concept does not exist and is left out.
	if len(started.Lesson.Concepts) != 1 || started.Lesson.Concepts[0] != (catalog.Link{Name: "container", Title: "O container"}) {
		t.Fatalf("lesson concepts: %+v", started.Lesson.Concepts)
	}

	v := startLab(t, h, "scale", http.StatusCreated)
	if len(v.Concepts) != 1 || v.Concepts[0].Name != "image" {
		t.Fatalf("lab concepts: %+v", v.Concepts)
	}
}
