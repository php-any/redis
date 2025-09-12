package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringSliceInterfaceCmdResultMethod struct {
	source *v9src.MapStringSliceInterfaceCmd
}

func (h *MapStringSliceInterfaceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *MapStringSliceInterfaceCmdResultMethod) GetName() string { return "result" }
func (h *MapStringSliceInterfaceCmdResultMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *MapStringSliceInterfaceCmdResultMethod) GetIsStatic() bool { return true }
func (h *MapStringSliceInterfaceCmdResultMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *MapStringSliceInterfaceCmdResultMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapStringSliceInterfaceCmdResultMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
