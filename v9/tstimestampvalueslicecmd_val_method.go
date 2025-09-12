package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueSliceCmdValMethod struct {
	source *v9src.TSTimestampValueSliceCmd
}

func (h *TSTimestampValueSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueSliceCmdValMethod) GetName() string               { return "val" }
func (h *TSTimestampValueSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueSliceCmdValMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
