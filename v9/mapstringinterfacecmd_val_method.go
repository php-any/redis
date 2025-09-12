package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringInterfaceCmdValMethod struct {
	source *v9src.MapStringInterfaceCmd
}

func (h *MapStringInterfaceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringInterfaceCmdValMethod) GetName() string               { return "val" }
func (h *MapStringInterfaceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringInterfaceCmdValMethod) GetIsStatic() bool             { return true }
func (h *MapStringInterfaceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringInterfaceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringInterfaceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
