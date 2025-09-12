package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueCmdValMethod struct {
	source *v9src.TSTimestampValueCmd
}

func (h *TSTimestampValueCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueCmdValMethod) GetName() string               { return "val" }
func (h *TSTimestampValueCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueCmdValMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
