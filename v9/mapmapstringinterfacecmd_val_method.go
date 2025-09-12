package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapMapStringInterfaceCmdValMethod struct {
	source *v9src.MapMapStringInterfaceCmd
}

func (h *MapMapStringInterfaceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *MapMapStringInterfaceCmdValMethod) GetName() string               { return "val" }
func (h *MapMapStringInterfaceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapMapStringInterfaceCmdValMethod) GetIsStatic() bool             { return true }
func (h *MapMapStringInterfaceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapMapStringInterfaceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapMapStringInterfaceCmdValMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
