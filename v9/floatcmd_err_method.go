package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatCmdErrMethod struct {
	source *v9src.FloatCmd
}

func (h *FloatCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatCmdErrMethod) GetName() string               { return "err" }
func (h *FloatCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatCmdErrMethod) GetIsStatic() bool             { return true }
func (h *FloatCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
