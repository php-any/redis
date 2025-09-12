package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TimeCmdErrMethod struct {
	source *v9src.TimeCmd
}

func (h *TimeCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *TimeCmdErrMethod) GetName() string               { return "err" }
func (h *TimeCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TimeCmdErrMethod) GetIsStatic() bool             { return true }
func (h *TimeCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TimeCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TimeCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
