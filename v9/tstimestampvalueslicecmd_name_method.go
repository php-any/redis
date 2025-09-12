package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueSliceCmdNameMethod struct {
	source *v9src.TSTimestampValueSliceCmd
}

func (h *TSTimestampValueSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueSliceCmdNameMethod) GetName() string               { return "name" }
func (h *TSTimestampValueSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueSliceCmdNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
