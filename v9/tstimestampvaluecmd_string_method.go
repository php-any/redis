package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueCmdStringMethod struct {
	source *v9src.TSTimestampValueCmd
}

func (h *TSTimestampValueCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueCmdStringMethod) GetName() string               { return "string" }
func (h *TSTimestampValueCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueCmdStringMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
