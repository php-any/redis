package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueCmdNameMethod struct {
	source *v9src.TSTimestampValueCmd
}

func (h *TSTimestampValueCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueCmdNameMethod) GetName() string               { return "name" }
func (h *TSTimestampValueCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueCmdNameMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
