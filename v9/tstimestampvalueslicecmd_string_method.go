package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueSliceCmdStringMethod struct {
	source *v9src.TSTimestampValueSliceCmd
}

func (h *TSTimestampValueSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueSliceCmdStringMethod) GetName() string { return "string" }
func (h *TSTimestampValueSliceCmdStringMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *TSTimestampValueSliceCmdStringMethod) GetIsStatic() bool          { return true }
func (h *TSTimestampValueSliceCmdStringMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *TSTimestampValueSliceCmdStringMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *TSTimestampValueSliceCmdStringMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
