package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapMapStringInterfaceCmdStringMethod struct {
	source *v9src.MapMapStringInterfaceCmd
}

func (h *MapMapStringInterfaceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *MapMapStringInterfaceCmdStringMethod) GetName() string { return "string" }
func (h *MapMapStringInterfaceCmdStringMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *MapMapStringInterfaceCmdStringMethod) GetIsStatic() bool          { return true }
func (h *MapMapStringInterfaceCmdStringMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *MapMapStringInterfaceCmdStringMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapMapStringInterfaceCmdStringMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
