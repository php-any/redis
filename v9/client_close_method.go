package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientCloseMethod struct {
	source *v9src.Client
}

func (h *ClientCloseMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Close()
	return data.NewAnyValue(ret0), nil
}

func (h *ClientCloseMethod) GetName() string               { return "close" }
func (h *ClientCloseMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientCloseMethod) GetIsStatic() bool             { return true }
func (h *ClientCloseMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientCloseMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientCloseMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
