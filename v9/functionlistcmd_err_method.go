package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionListCmdErrMethod struct {
	source *v9src.FunctionListCmd
}

func (h *FunctionListCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionListCmdErrMethod) GetName() string               { return "err" }
func (h *FunctionListCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionListCmdErrMethod) GetIsStatic() bool             { return true }
func (h *FunctionListCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionListCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionListCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
