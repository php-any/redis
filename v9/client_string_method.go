package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientStringMethod struct {
	source *v9src.Client
}

func (h *ClientStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ClientStringMethod) GetName() string               { return "string" }
func (h *ClientStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientStringMethod) GetIsStatic() bool             { return true }
func (h *ClientStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
