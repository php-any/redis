package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueCmdArgsMethod struct {
	source *v9src.TSTimestampValueCmd
}

func (h *TSTimestampValueCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueCmdArgsMethod) GetName() string               { return "args" }
func (h *TSTimestampValueCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
