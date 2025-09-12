package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringSliceInterfaceCmdNameMethod struct {
	source *v9src.MapStringSliceInterfaceCmd
}

func (h *MapStringSliceInterfaceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringSliceInterfaceCmdNameMethod) GetName() string { return "name" }
func (h *MapStringSliceInterfaceCmdNameMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *MapStringSliceInterfaceCmdNameMethod) GetIsStatic() bool          { return true }
func (h *MapStringSliceInterfaceCmdNameMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *MapStringSliceInterfaceCmdNameMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapStringSliceInterfaceCmdNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
