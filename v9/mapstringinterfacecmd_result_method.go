package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringInterfaceCmdResultMethod struct {
	source *v9src.MapStringInterfaceCmd
}

func (h *MapStringInterfaceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *MapStringInterfaceCmdResultMethod) GetName() string               { return "result" }
func (h *MapStringInterfaceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringInterfaceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *MapStringInterfaceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringInterfaceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringInterfaceCmdResultMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
