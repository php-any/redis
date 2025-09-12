package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueSliceCmdErrMethod struct {
	source *v9src.TSTimestampValueSliceCmd
}

func (h *TSTimestampValueSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueSliceCmdErrMethod) GetName() string               { return "err" }
func (h *TSTimestampValueSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueSliceCmdErrMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
