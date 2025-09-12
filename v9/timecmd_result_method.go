package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TimeCmdResultMethod struct {
	source *v9src.TimeCmd
}

func (h *TimeCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *TimeCmdResultMethod) GetName() string               { return "result" }
func (h *TimeCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TimeCmdResultMethod) GetIsStatic() bool             { return true }
func (h *TimeCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TimeCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TimeCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
