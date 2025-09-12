package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringStringCmdResultMethod struct {
	source *v9src.MapStringStringCmd
}

func (h *MapStringStringCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *MapStringStringCmdResultMethod) GetName() string               { return "result" }
func (h *MapStringStringCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringStringCmdResultMethod) GetIsStatic() bool             { return true }
func (h *MapStringStringCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringStringCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringStringCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
