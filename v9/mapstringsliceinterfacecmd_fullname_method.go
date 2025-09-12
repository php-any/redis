package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringSliceInterfaceCmdFullNameMethod struct {
	source *v9src.MapStringSliceInterfaceCmd
}

func (h *MapStringSliceInterfaceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringSliceInterfaceCmdFullNameMethod) GetName() string { return "fullName" }
func (h *MapStringSliceInterfaceCmdFullNameMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *MapStringSliceInterfaceCmdFullNameMethod) GetIsStatic() bool { return true }
func (h *MapStringSliceInterfaceCmdFullNameMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *MapStringSliceInterfaceCmdFullNameMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapStringSliceInterfaceCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
