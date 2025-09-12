package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapMapStringInterfaceCmdResultMethod struct {
	source *v9src.MapMapStringInterfaceCmd
}

func (h *MapMapStringInterfaceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *MapMapStringInterfaceCmdResultMethod) GetName() string { return "result" }
func (h *MapMapStringInterfaceCmdResultMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *MapMapStringInterfaceCmdResultMethod) GetIsStatic() bool          { return true }
func (h *MapMapStringInterfaceCmdResultMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *MapMapStringInterfaceCmdResultMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapMapStringInterfaceCmdResultMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
