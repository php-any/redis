package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientOptionsMethod struct {
	source *v9src.Client
}

func (h *ClientOptionsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Options()
	return data.NewClassValue(NewOptionsClassFrom(ret0), ctx), nil
}

func (h *ClientOptionsMethod) GetName() string               { return "options" }
func (h *ClientOptionsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientOptionsMethod) GetIsStatic() bool             { return true }
func (h *ClientOptionsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientOptionsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientOptionsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
