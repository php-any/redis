package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueSliceCmdResultMethod struct {
	source *v9src.TSTimestampValueSliceCmd
}

func (h *TSTimestampValueSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *TSTimestampValueSliceCmdResultMethod) GetName() string { return "result" }
func (h *TSTimestampValueSliceCmdResultMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *TSTimestampValueSliceCmdResultMethod) GetIsStatic() bool          { return true }
func (h *TSTimestampValueSliceCmdResultMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *TSTimestampValueSliceCmdResultMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *TSTimestampValueSliceCmdResultMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
