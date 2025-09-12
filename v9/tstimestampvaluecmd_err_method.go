package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueCmdErrMethod struct {
	source *v9src.TSTimestampValueCmd
}

func (h *TSTimestampValueCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *TSTimestampValueCmdErrMethod) GetName() string               { return "err" }
func (h *TSTimestampValueCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TSTimestampValueCmdErrMethod) GetIsStatic() bool             { return true }
func (h *TSTimestampValueCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TSTimestampValueCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TSTimestampValueCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
