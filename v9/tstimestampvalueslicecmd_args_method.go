package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueSliceCmdArgsMethod struct {
	source *v9src.TSTimestampValueSliceCmd
}

func (h *TSTimestampValueSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *TSTimestampValueSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueSliceCmdArgsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
