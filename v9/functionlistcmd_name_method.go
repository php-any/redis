package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionListCmdNameMethod struct {
	source *v9src.FunctionListCmd
}

func (h *FunctionListCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionListCmdNameMethod) GetName() string               { return "name" }
func (h *FunctionListCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionListCmdNameMethod) GetIsStatic() bool             { return true }
func (h *FunctionListCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionListCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionListCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
