package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DurationCmdErrMethod struct {
	source *v9src.DurationCmd
}

func (h *DurationCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *DurationCmdErrMethod) GetName() string               { return "err" }
func (h *DurationCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DurationCmdErrMethod) GetIsStatic() bool             { return true }
func (h *DurationCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DurationCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DurationCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
