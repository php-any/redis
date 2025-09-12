package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerLenMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerLenMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Len()
	return data.NewAnyValue(ret0), nil
}

func (h *PipelinerLenMethod) GetName() string               { return "len" }
func (h *PipelinerLenMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *PipelinerLenMethod) GetIsStatic() bool             { return true }
func (h *PipelinerLenMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *PipelinerLenMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *PipelinerLenMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
