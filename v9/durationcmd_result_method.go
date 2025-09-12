package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DurationCmdResultMethod struct {
	source *v9src.DurationCmd
}

func (h *DurationCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *DurationCmdResultMethod) GetName() string               { return "result" }
func (h *DurationCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DurationCmdResultMethod) GetIsStatic() bool             { return true }
func (h *DurationCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DurationCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DurationCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
