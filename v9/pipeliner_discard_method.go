package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerDiscardMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerDiscardMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	h.source.Discard()
	return nil, nil
}

func (h *PipelinerDiscardMethod) GetName() string               { return "discard" }
func (h *PipelinerDiscardMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *PipelinerDiscardMethod) GetIsStatic() bool             { return true }
func (h *PipelinerDiscardMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *PipelinerDiscardMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *PipelinerDiscardMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
