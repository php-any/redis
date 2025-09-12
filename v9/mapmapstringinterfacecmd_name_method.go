package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapMapStringInterfaceCmdNameMethod struct {
	source *v9src.MapMapStringInterfaceCmd
}

func (h *MapMapStringInterfaceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *MapMapStringInterfaceCmdNameMethod) GetName() string               { return "name" }
func (h *MapMapStringInterfaceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapMapStringInterfaceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *MapMapStringInterfaceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapMapStringInterfaceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapMapStringInterfaceCmdNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
