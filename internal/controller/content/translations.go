package content

import (
	"fmt"
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

const ConditionTranslated = "Translated"

const fieldTitle = "title"

// field is a learner-facing text that must exist in every locale of the track.
type field struct {
	name string
	text contentv1alpha1.LocalizedText
}

func trackFields(t *contentv1alpha1.Track) []field {
	fs := []field{{fieldTitle, t.Spec.Title}}
	if len(t.Spec.Description) > 0 {
		fs = append(fs, field{"description", t.Spec.Description})
	}
	for _, u := range t.Spec.Units {
		fs = append(fs, field{"units[" + u.ID + "].title", u.Title})
		if len(u.Description) > 0 {
			fs = append(fs, field{"units[" + u.ID + "].description", u.Description})
		}
	}
	return fs
}

// lessonFields leaves out options: they are often commands that read the same in every language.
func lessonFields(l *contentv1alpha1.Lesson) []field {
	fs := []field{{fieldTitle, l.Spec.Title}}
	for _, e := range l.Spec.Exercises {
		fs = append(fs, field{"exercises[" + e.ID + "].prompt", e.Prompt})
		if len(e.Explanation) > 0 {
			fs = append(fs, field{"exercises[" + e.ID + "].explanation", e.Explanation})
		}
	}
	return fs
}

func conceptFields(c *contentv1alpha1.Concept) []field {
	return []field{{fieldTitle, c.Spec.Title}, {"summary", c.Spec.Summary}, {"body", c.Spec.Body}}
}

// translatedCondition reports which fields are missing for each required locale.
func translatedCondition(fields []field, locales []string, generation int64) metav1.Condition {
	if len(locales) == 0 {
		locales = []string{contentv1alpha1.DefaultLocale}
	}
	var missing []string
	sorted := append([]string(nil), locales...)
	slices.Sort(sorted)
	for _, loc := range sorted {
		var names []string
		for _, f := range fields {
			if !f.text.Has(loc) {
				names = append(names, f.name)
			}
		}
		if len(names) > 0 {
			missing = append(missing, fmt.Sprintf("%s: %s", loc, strings.Join(names, ", ")))
		}
	}

	cond := metav1.Condition{
		Type:               ConditionTranslated,
		Status:             metav1.ConditionTrue,
		Reason:             "Complete",
		Message:            "translated into " + strings.Join(sorted, ", "),
		ObservedGeneration: generation,
	}
	if len(missing) > 0 {
		cond.Status = metav1.ConditionFalse
		cond.Reason = "MissingTranslations"
		cond.Message = strings.Join(missing, "; ")
	}
	return cond
}
