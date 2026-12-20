package bread

import (
	"context"
	"regexp"
	"slices"
	"sort"
	"sync"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Handler is a screen's generic action: what a controller calls to keep the usual behavior.
type Handler func(r *web.Request) *web.Response

// Action replaces one action of a BREAD's screens. It runs only after the role has been
// checked against the BREAD, and calls generic to do what the screen does by default.
type Action func(r *web.Request, spec Spec, generic Handler) *web.Response

// Controller is a set of actions a BREAD can use in place of the generic ones. An action
// left nil stays the generic one.
type Controller struct {
	Name                                              string
	Index, Show, Create, Store, Edit, Update, Destroy Action
}

// Action is the controller's replacement for the action called name, or nil.
func (c Controller) Action(name string) Action {
	switch name {
	case "Index":
		return c.Index
	case "Show":
		return c.Show
	case "Create":
		return c.Create
	case "Store":
		return c.Store
	case "Edit":
		return c.Edit
	case "Update":
		return c.Update
	case "Destroy":
		return c.Destroy
	}

	return nil
}

// Model is what a BREAD can be tied to: the table it is about and, if it has any, how that
// table's rows are limited, checked and changed. A hook left nil does nothing.
type Model struct {
	Name  string
	Table string
	// Scope limits every read, change and delete of the BREAD to the rows it keeps.
	Scope func(q *db.Query) *db.Query
	// Rules checks the values a form sent, before anything is stored. id is 0 when adding.
	Rules func(ctx context.Context, id int64, values db.Values) validation.Errors
	// Saving may change the values about to be stored. An error stops the save.
	Saving func(ctx context.Context, id int64, values db.Values) error
	// Saved runs once the row is stored, in the same transaction: an error undoes the save.
	Saved func(ctx context.Context, id int64, adding bool) error
}

// registryName is what a model or a controller may be called: it is stored in the BREAD.
var registryName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,59}$`)

var (
	registry          sync.RWMutex
	modelsByName      = map[string]Model{}
	controllersByName = map[string]Controller{}
)

// RegisterModel makes a model available to the BREADs. Registering a name again replaces it.
func RegisterModel(m Model) {
	if !registryName.MatchString(m.Name) || m.Table == "" {
		panic("bread: a model needs a name of letters and digits, and a table")
	}

	registry.Lock()
	defer registry.Unlock()
	modelsByName[m.Name] = m
}

// RegisterController makes a controller available to the BREADs. Registering a name again replaces it.
func RegisterController(c Controller) {
	if !registryName.MatchString(c.Name) {
		panic("bread: a controller needs a name of letters and digits")
	}

	registry.Lock()
	defer registry.Unlock()
	controllersByName[c.Name] = c
}

func UnregisterModel(name string) {
	registry.Lock()
	defer registry.Unlock()
	delete(modelsByName, name)
}

func UnregisterController(name string) {
	registry.Lock()
	defer registry.Unlock()
	delete(controllersByName, name)
}

func modelNamed(name string) (Model, bool) {
	registry.RLock()
	defer registry.RUnlock()
	m, ok := modelsByName[name]

	return m, ok
}

func controllerNamed(name string) (Controller, bool) {
	registry.RLock()
	defer registry.RUnlock()
	c, ok := controllersByName[name]

	return c, ok
}

// ModelsOf lists the registered models of table, by name.
func ModelsOf(table string) []Model {
	registry.RLock()
	defer registry.RUnlock()

	var out []Model
	for _, m := range modelsByName {
		if m.Table == table {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })

	return out
}

// Controllers lists the registered controllers, by name.
func Controllers() []Controller {
	registry.RLock()
	defer registry.RUnlock()

	out := make([]Controller, 0, len(controllersByName))
	for _, c := range controllersByName {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Controller) int { return compareNames(a.Name, b.Name) })

	return out
}

func compareNames(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}

	return 0
}

// Model is the registered model the BREAD is tied to, if it has one.
func (s Spec) Model() (Model, bool) {
	if s.Bread.Model == nil {
		return Model{}, false
	}

	return modelNamed(*s.Bread.Model)
}

// Controller is the registered controller the BREAD is tied to, if it has one.
func (s Spec) Controller() (Controller, bool) {
	if s.Bread.Controller == nil {
		return Controller{}, false
	}

	return controllerNamed(*s.Bread.Controller)
}

// checkAssociation says what is wrong with the model and the controller a definition names.
func checkAssociation(def Definition) validation.Errors {
	var invalid validation.Errors

	if def.Model != "" {
		switch m, ok := modelNamed(def.Model); {
		case !ok:
			invalid.Add("model", "No hay un modelo registrado con ese nombre.")
		case m.Table != def.Table:
			invalid.Add("model", "Ese modelo es de la tabla «"+m.Table+"», no de «"+def.Table+"».")
		}
	}
	if def.Controller != "" {
		if _, ok := controllerNamed(def.Controller); !ok {
			invalid.Add("controller", "No hay un controlador registrado con ese nombre.")
		}
	}

	return invalid
}
