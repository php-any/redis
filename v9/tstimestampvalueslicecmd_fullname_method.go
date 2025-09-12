package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueSliceCmdFullNameMethod struct {
	source *v9src.TSTimestampValueSliceCmd
}

func (h *TSTimestampValueSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueSliceCmdFullNameMethod) GetName() string { return "fullName" }
func (h *TSTimestampValueSliceCmdFullNameMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *TSTimestampValueSliceCmdFullNameMethod) GetIsStatic() bool { return true }
func (h *TSTimestampValueSliceCmdFullNameMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *TSTimestampValueSliceCmdFullNameMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *TSTimestampValueSliceCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
