package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionListCmdArgsMethod struct {
	source *v9src.FunctionListCmd
}

func (h *FunctionListCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionListCmdArgsMethod) GetName() string               { return "args" }
func (h *FunctionListCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionListCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *FunctionListCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionListCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionListCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
