package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapMapStringInterfaceCmdFullNameMethod struct {
	source *v9src.MapMapStringInterfaceCmd
}

func (h *MapMapStringInterfaceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *MapMapStringInterfaceCmdFullNameMethod) GetName() string { return "fullName" }
func (h *MapMapStringInterfaceCmdFullNameMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *MapMapStringInterfaceCmdFullNameMethod) GetIsStatic() bool { return true }
func (h *MapMapStringInterfaceCmdFullNameMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *MapMapStringInterfaceCmdFullNameMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapMapStringInterfaceCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
