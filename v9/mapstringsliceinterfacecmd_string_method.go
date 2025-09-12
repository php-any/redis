package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringSliceInterfaceCmdStringMethod struct {
	source *v9src.MapStringSliceInterfaceCmd
}

func (h *MapStringSliceInterfaceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringSliceInterfaceCmdStringMethod) GetName() string { return "string" }
func (h *MapStringSliceInterfaceCmdStringMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *MapStringSliceInterfaceCmdStringMethod) GetIsStatic() bool { return true }
func (h *MapStringSliceInterfaceCmdStringMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *MapStringSliceInterfaceCmdStringMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapStringSliceInterfaceCmdStringMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
