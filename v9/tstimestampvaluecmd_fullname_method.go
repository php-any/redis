package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueCmdFullNameMethod struct {
	source *v9src.TSTimestampValueCmd
}

func (h *TSTimestampValueCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *TSTimestampValueCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
