package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringIntCmdResultMethod struct {
	source *v9src.MapStringIntCmd
}

func (h *MapStringIntCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *MapStringIntCmdResultMethod) GetName() string               { return "result" }
func (h *MapStringIntCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringIntCmdResultMethod) GetIsStatic() bool             { return true }
func (h *MapStringIntCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringIntCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringIntCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
