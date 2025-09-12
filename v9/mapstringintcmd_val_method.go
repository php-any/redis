package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringIntCmdValMethod struct {
	source *v9src.MapStringIntCmd
}

func (h *MapStringIntCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringIntCmdValMethod) GetName() string               { return "val" }
func (h *MapStringIntCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringIntCmdValMethod) GetIsStatic() bool             { return true }
func (h *MapStringIntCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringIntCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringIntCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
