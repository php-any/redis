package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueCmdResultMethod struct {
	source *v9src.TSTimestampValueCmd
}

func (h *TSTimestampValueCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *TSTimestampValueCmdResultMethod) GetName() string               { return "result" }
func (h *TSTimestampValueCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueCmdResultMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
